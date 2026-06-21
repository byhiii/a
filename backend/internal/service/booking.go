package service

import (
	"fmt"
	"log"
	"time"

	"scheduling-saas/internal/database"
	"scheduling-saas/internal/dto"
	"scheduling-saas/internal/model"
	"scheduling-saas/pkg/errcode"
	"scheduling-saas/pkg/lock"
	mq "scheduling-saas/pkg/mq"
	"scheduling-saas/pkg/worker"
)

type BookingService struct{}

func NewBookingService() *BookingService {
	return &BookingService{}
}

// GetPublicPage 根据 slug 获取公开预约页信息
func (s *BookingService) GetPublicPage(slug string) (*model.Tenant, []model.ServiceItem, int, error) {
	var tenant model.Tenant
	if err := database.DB.Where("slug = ?", slug).First(&tenant).Error; err != nil {
		return nil, nil, errcode.ErrNotFound, fmt.Errorf("预约页面不存在")
	}

	var services []model.ServiceItem
	if err := database.DB.Model(&model.ServiceItem{}).
		Where("tenant_id = ? AND is_active = ?", tenant.ID, true).
		Find(&services).Error; err != nil {
		return nil, nil, errcode.ErrInternal, fmt.Errorf("查询服务失败")
	}

	return &tenant, services, errcode.Success, nil
}

// CreateBooking 创建预约（公开，非登录客户）
func (s *BookingService) CreateBooking(tenantID uint, reqName, reqPhone, reqEmail, bookDate, bookTime string, serviceItemID uint) (int, error) {
	return s.createBookingInternal(tenantID, serviceItemID, nil, reqName, reqPhone, reqEmail, bookDate, bookTime, "")
}

// CreateBookingForCustomer 登录客户创建预约
func (s *BookingService) CreateBookingForCustomer(tenantID, customerID uint, customerName, customerPhone, customerEmail, bookDate, bookTime string, serviceItemID uint, remark string) (int, error) {
	cid := customerID
	return s.createBookingInternal(tenantID, serviceItemID, &cid, customerName, customerPhone, customerEmail, bookDate, bookTime, remark)
}

func (s *BookingService) createBookingInternal(tenantID, serviceItemID uint, customerID *uint, name, phone, email, bookDate, bookTime, remark string) (int, error) {
	var service model.ServiceItem
	if err := database.DB.Where("id = ? AND tenant_id = ?", serviceItemID, tenantID).First(&service).Error; err != nil {
		return errcode.ErrServiceNotFound, fmt.Errorf("服务不存在")
	}

	// ===== 高并发核心：Redis Lua 原子占槽 =====
	// 先用临时 ID=0 占位，MySQL 写入成功后再更新
	acquired, err := lock.AcquireSlot(tenantID, bookDate, bookTime, 0, 30)
	if err != nil {
		// Redis 挂了降级：依赖 MySQL 唯一索引 uk_slot 防超卖
		var count int64
		database.DB.Model(&model.Booking{}).
			Where("tenant_id = ? AND book_date = ? AND book_time = ? AND status != ?",
				tenantID, bookDate, bookTime, "cancelled").
			Count(&count)
		if count > 0 {
			return errcode.ErrBadRequest, fmt.Errorf("该时段已被预约")
		}
	} else if !acquired {
		return errcode.ErrBadRequest, fmt.Errorf("该时段已被抢占，请选择其他时间")
	}

	booking := model.Booking{
		TenantID:      tenantID,
		ServiceItemID: serviceItemID,
		CustomerID:    customerID,
		CustomerName:  name,
		CustomerPhone: phone,
		CustomerEmail: email,
		BookDate:      bookDate,
		BookTime:      bookTime,
		Status:        "pending",
		Remark:        remark,
	}
	if err := database.DB.Create(&booking).Error; err != nil {
		// MySQL 写入失败，释放 Redis 中的时段锁
		lock.ReleaseSlot(tenantID, bookDate, bookTime)
		return errcode.ErrInternal, fmt.Errorf("创建预约失败: %w", err)
	}

	// MySQL 写入成功，确认 Redis 时段（延长 TTL 到 24h）
	if err := lock.ConfirmSlot(tenantID, bookDate, bookTime, booking.ID); err != nil {
		log.Printf("[SLOT] 确认时段失败: %v", err)
	}

	// ===== Worker Pool 异步发布 RabbitMQ 事件 =====
	worker.DefaultPool.Submit(func() {
		msg := mq.BookingMessage{
			Type:         "created",
			BookingID:    booking.ID,
			TenantID:     tenantID,
			CustomerName: name,
			ServiceName:  service.Name,
			BookDate:     bookDate,
			BookTime:     bookTime,
			Status:       "pending",
			MsgID:        fmt.Sprintf("bk-%d-%d", booking.ID, time.Now().UnixNano()),
		}
		if err := mq.Publish("booking.created", msg); err != nil {
			log.Printf("[MQ] 发布 booking.created 失败: %v", err)
		}
	})

	return errcode.Success, nil
}

// GetCustomerBookings 查询客户的预约列表
func (s *BookingService) GetCustomerBookings(customerID uint) ([]dto.CustomerBookingResp, int, error) {
	var rows []dto.CustomerBookingResp
	err := database.DB.Model(&model.Booking{}).
		Select("bookings.id, tenants.name as tenant_name, tenants.slug as tenant_slug, service_items.name as service_name, bookings.book_date, bookings.book_time, bookings.status, bookings.created_at").
		Joins("JOIN tenants ON tenants.id = bookings.tenant_id").
		Joins("JOIN service_items ON service_items.id = bookings.service_item_id").
		Where("bookings.customer_id = ?", customerID).
		Order("bookings.created_at DESC").
		Scan(&rows).Error
	if err != nil {
		return nil, errcode.ErrInternal, fmt.Errorf("查询预约记录失败: %w", err)
	}
	return rows, errcode.Success, nil
}

// ========== 管理端方法 ==========

// ListForTenant 租户查询自己的预约列表（支持筛选+分页）
func (s *BookingService) ListForTenant(tenantID uint, req dto.BookingListReq) ([]dto.BookingListItem, int64, int, error) {
	var total int64
	q := database.DB.Model(&model.Booking{}).
		Joins("JOIN service_items ON service_items.id = bookings.service_item_id").
		Where("bookings.tenant_id = ?", tenantID)

	if req.Status != "" {
		q = q.Where("bookings.status = ?", req.Status)
	}
	if req.ServiceID > 0 {
		q = q.Where("bookings.service_item_id = ?", req.ServiceID)
	}
	if req.DateFrom != "" {
		q = q.Where("bookings.book_date >= ?", req.DateFrom)
	}
	if req.DateTo != "" {
		q = q.Where("bookings.book_date <= ?", req.DateTo)
	}
	if req.Search != "" {
		q = q.Where("(bookings.customer_name LIKE ? OR bookings.customer_phone LIKE ?)",
			"%"+req.Search+"%", "%"+req.Search+"%")
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, errcode.ErrInternal, fmt.Errorf("查询预约数量失败: %w", err)
	}

	if req.Page < 1 {
		req.Page = 1
	}
	if req.Size < 1 || req.Size > 50 {
		req.Size = 15
	}
	offset := (req.Page - 1) * req.Size

	var rows []dto.BookingListItem
	err := q.
		Select("bookings.id, service_items.name as service_name, bookings.customer_name, bookings.customer_phone, bookings.book_date, bookings.book_time, bookings.status, bookings.created_at").
		Order("bookings.book_date DESC, bookings.book_time DESC").
		Offset(offset).Limit(req.Size).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, errcode.ErrInternal, fmt.Errorf("查询预约列表失败: %w", err)
	}

	return rows, total, errcode.Success, nil
}

// GetDetail 获取预约详情（租户查看）
func (s *BookingService) GetDetail(tenantID, bookingID uint) (*dto.BookingDetailResp, int, error) {
	var b model.Booking
	if err := database.DB.Preload("ServiceItem").
		Where("id = ? AND tenant_id = ?", bookingID, tenantID).
		First(&b).Error; err != nil {
		return nil, errcode.ErrNotFound, fmt.Errorf("预约不存在")
	}

	return &dto.BookingDetailResp{
		ID:              b.ID,
		TenantID:        b.TenantID,
		ServiceName:     b.ServiceItem.Name,
		ServiceDuration: b.ServiceItem.DurationMinutes,
		ServicePrice:    b.ServiceItem.Price,
		CustomerName:    b.CustomerName,
		CustomerPhone:   b.CustomerPhone,
		CustomerEmail:   b.CustomerEmail,
		BookDate:        b.BookDate,
		BookTime:        b.BookTime,
		EndTime:         b.EndTime,
		Status:          b.Status,
		Remark:          b.Remark,
		CancelReason:    b.CancelReason,
		CreatedAt:       b.CreatedAt.Format("2006-01-02 15:04"),
	}, errcode.Success, nil
}

// UpdateStatus 更新预约状态
func (s *BookingService) UpdateStatus(tenantID, bookingID uint, status, cancelReason string) (int, error) {
	var b model.Booking
	if err := database.DB.Where("id = ? AND tenant_id = ?", bookingID, tenantID).First(&b).Error; err != nil {
		return errcode.ErrNotFound, fmt.Errorf("预约不存在")
	}

	updates := map[string]any{"status": status}
	if status == "cancelled" && cancelReason != "" {
		updates["cancel_reason"] = cancelReason
	}

	if err := database.DB.Model(&b).Updates(updates).Error; err != nil {
		return errcode.ErrInternal, fmt.Errorf("更新状态失败: %w", err)
	}

	// 取消/未到 → 释放 Redis 时段锁，允许别人预约
	if status == "cancelled" || status == "no_show" {
		if err := lock.ReleaseSlot(tenantID, b.BookDate, b.BookTime); err != nil {
			log.Printf("[SLOT] 释放时段锁失败: %v", err)
		} else {
			log.Printf("[SLOT] 时段 %s %s 已释放", b.BookDate, b.BookTime)
		}
	}
	return errcode.Success, nil
}

// BatchUpdateStatus 批量更新预约状态
func (s *BookingService) BatchUpdateStatus(tenantID uint, ids []uint, status string) (int, error) {
	if err := database.DB.Model(&model.Booking{}).
		Where("id IN ? AND tenant_id = ?", ids, tenantID).
		Update("status", status).Error; err != nil {
		return errcode.ErrInternal, fmt.Errorf("批量更新失败: %w", err)
	}
	return errcode.Success, nil
}
