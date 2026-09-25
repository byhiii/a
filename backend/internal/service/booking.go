package service

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"scheduling-saas/internal/database"
	"scheduling-saas/internal/dto"
	"scheduling-saas/internal/model"
	"scheduling-saas/pkg/errcode"
	"scheduling-saas/pkg/lock"
	mq "scheduling-saas/pkg/mq"
	"scheduling-saas/pkg/worker"
)

// slotHoldTTL 占槽后的临时锁时长。
// 从占槽到 MySQL 写入完成通常在毫秒级，30 秒足以覆盖抖动；
// 若在此期间进程崩溃，锁会自动过期，不会永久占用时段。
const slotHoldTTL = 30

// slotConfirmedTTL 确认后的锁时长。
// 确认后锁的持有者是正式预约 ID，取消时据此校验归属；
// TTL 需要覆盖"预约日期 + 预约时段"这一窗口，24 小时偏短。
const slotConfirmedTTL = 7 * 24 * 3600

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
	//
	// 占槽必须携带 token，后续"确认"与"释放"都要校验它：
	// 原实现确认用无条件 SET、释放用无条件 DEL，会在锁已过期并被他人抢占时
	// 误删或覆盖他人的锁，导致同一时段出现两条有效预约。
	token := lock.SlotToken(fmt.Sprintf("reserve-%d", tenantID))

	acquired, lockErr := lock.AcquireSlot(tenantID, bookDate, bookTime, token, slotHoldTTL)
	switch {
	case lockErr != nil:
		// Redis 不可用：降级为 MySQL 检查。
		// 必须区分"锁被占用"与"锁服务故障"：原实现把两者都当作 err != nil，
		// 且调用方在 err != nil 时仍继续写库，等于 Redis 一抖动防超卖完全失效。
		// 降级路径的安全性由 uk_active_slot 唯一索引兜底（见下方插入失败处理）。
		log.Printf("[SLOT] Redis 不可用，降级为 MySQL 检查: %v", lockErr)

		var count int64
		if err := database.DB.Model(&model.Booking{}).
			Where("tenant_id = ? AND book_date = ? AND book_time = ? AND status IN ?",
				tenantID, bookDate, bookTime,
				[]string{model.BookingPending, model.BookingConfirmed}).
			Count(&count).Error; err != nil {
			return errcode.ErrInternal, fmt.Errorf("时段检查失败: %w", err)
		}
		if count > 0 {
			return errcode.ErrSlotTaken, fmt.Errorf("该时段已被预约")
		}

	case !acquired:
		return errcode.ErrSlotTaken, fmt.Errorf("该时段已被抢占，请选择其他时间")
	}

	slotKey := model.BuildSlotKey(tenantID, bookDate, bookTime)
	booking := model.Booking{
		TenantID:      tenantID,
		ServiceItemID: serviceItemID,
		CustomerID:    customerID,
		CustomerName:  name,
		CustomerPhone: phone,
		CustomerEmail: email,
		BookDate:      bookDate,
		BookTime:      bookTime,
		Status:        model.BookingPending,
		Remark:        remark,
		ActiveSlotKey: &slotKey,
	}

	if err := database.DB.Create(&booking).Error; err != nil {
		// MySQL 写入失败，释放自己持有的时段锁（仅当 token 仍匹配才真正删除）
		if _, relErr := lock.ReleaseSlot(tenantID, bookDate, bookTime, token); relErr != nil {
			log.Printf("[SLOT] 回滚时段锁失败: %v", relErr)
		}

		// 唯一索引冲突说明时段已被活跃预约占用：这是并发下的正常竞争结果，
		// 应返回"时段已被占用"而不是 500，否则前端无法给出正确提示。
		if isDuplicateKey(err) {
			return errcode.ErrSlotTaken, fmt.Errorf("该时段已被抢占，请选择其他时间")
		}
		return errcode.ErrInternal, fmt.Errorf("创建预约失败: %w", err)
	}

	// MySQL 写入成功，把临时 token 换成正式预约 ID 并延长 TTL。
	// 若确认后锁的持有者不是本预约，说明并发窗口内锁已过期并被他人抢占，
	// 必须回滚刚写入的记录，否则会留下一条"没有锁保护的活跃预约"。
	confirmed, cfErr := lock.ConfirmSlot(tenantID, bookDate, bookTime, token, booking.ID, slotConfirmedTTL)
	if cfErr != nil {
		log.Printf("[SLOT] 确认时段失败（Redis 异常，依赖唯一索引兜底）: %v", cfErr)
	} else if !confirmed {
		log.Printf("[SLOT] 锁已被他人持有，回滚预约 booking_id=%d", booking.ID)
		if rbErr := s.rollbackBooking(booking.ID); rbErr != nil {
			log.Printf("[SLOT] 回滚预约失败: %v", rbErr)
		}
		return errcode.ErrSlotTaken, fmt.Errorf("该时段已被抢占，请选择其他时间")
	}

	// ===== Worker Pool 异步发布 RabbitMQ 事件 =====
	// Submit 在队列满时返回 false（原实现无返回值、静默丢弃），
	// 这里降级为同步发布，保证"下单成功"不会伴随"事件丢失"。
	msg := mq.BookingMessage{
		Type:         "created",
		BookingID:    booking.ID,
		TenantID:     tenantID,
		CustomerName: name,
		ServiceName:  service.Name,
		BookDate:     bookDate,
		BookTime:     bookTime,
		Status:       model.BookingPending,
		MsgID:        fmt.Sprintf("bk-%d-%d", booking.ID, time.Now().UnixNano()),
	}
	if !worker.DefaultPool.Submit(func() {
		if err := mq.Publish("booking.created", msg); err != nil {
			log.Printf("[MQ] 发布 booking.created 失败: %v", err)
		}
	}) {
		log.Printf("[MQ] WorkerPool 队列已满，同步发布 booking.created booking_id=%d", booking.ID)
		if err := mq.Publish("booking.created", msg); err != nil {
			log.Printf("[MQ] 同步发布 booking.created 失败: %v", err)
		}
	}

	return errcode.Success, nil
}

// rollbackBooking 硬删除刚创建但未成功占住时段的预约，避免残留唯一键占位
func (s *BookingService) rollbackBooking(bookingID uint) error {
	return database.DB.Unscoped().Delete(&model.Booking{}, bookingID).Error
}

// isDuplicateKey 判断是否为 MySQL 唯一键冲突（1062）
func isDuplicateKey(err error) bool {
	if err == nil {
		return false
	}
	var e interface{ Error() string }
	if errors.As(err, &e) {
		msg := e.Error()
		return strings.Contains(msg, "Error 1062") || strings.Contains(msg, "Duplicate entry")
	}
	return false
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

// UpdateStatus 更新预约状态，并同步维护时段占用。
//
// 状态变化必须同时反映到两处，否则会产生不一致：
// - MySQL：active_slot_key 置 NULL 才真正释放唯一约束（否则取消后时段永久封死）
// - Redis：仅当锁确实由该预约持有时才删除（否则会误删他人的锁）
func (s *BookingService) UpdateStatus(tenantID, bookingID uint, status, cancelReason string) (int, error) {
	var b model.Booking
	if err := database.DB.Where("id = ? AND tenant_id = ?", bookingID, tenantID).First(&b).Error; err != nil {
		return errcode.ErrNotFound, fmt.Errorf("预约不存在")
	}

	updates := map[string]any{"status": status}
	if status == model.BookingCancelled && cancelReason != "" {
		updates["cancel_reason"] = cancelReason
	}

	// 离开活跃态（取消/爽约/完成）必须清空占位键以释放唯一约束
	releasingSlot := !model.IsActiveSlotStatus(status) && model.IsActiveSlotStatus(b.Status)
	if releasingSlot {
		updates["active_slot_key"] = nil
	}

	if err := database.DB.Model(&model.Booking{}).Where("id = ?", b.ID).Updates(updates).Error; err != nil {
		return errcode.ErrInternal, fmt.Errorf("更新状态失败: %w", err)
	}

	if releasingSlot {
		s.releaseRedisSlot(tenantID, b.BookDate, b.BookTime, b.ID)
	}
	return errcode.Success, nil
}

// releaseRedisSlot 释放 Redis 时段锁，仅当锁确实由该预约持有时才删除。
//
// 原实现直接 DEL：若该时段在取消前已被另一个预约重新占用，
// 就会把新预约的锁删掉，防超卖随之失效。
func (s *BookingService) releaseRedisSlot(tenantID uint, bookDate, bookTime string, bookingID uint) {
	held, err := lock.SlotHeldBy(tenantID, bookDate, bookTime, bookingID)
	if err != nil {
		log.Printf("[SLOT] 检查时段锁归属失败（Redis 异常）: %v", err)
		return
	}
	if !held {
		log.Printf("[SLOT] 时段 %s %s 的锁不属于预约 %d，跳过释放", bookDate, bookTime, bookingID)
		return
	}

	released, err := lock.ReleaseSlot(tenantID, bookDate, bookTime, fmt.Sprintf("%d", bookingID))
	if err != nil {
		log.Printf("[SLOT] 释放时段锁失败: %v", err)
		return
	}
	if released {
		log.Printf("[SLOT] 时段 %s %s 已释放（预约 %d）", bookDate, bookTime, bookingID)
	}
}

// BatchUpdateStatus 批量更新预约状态。
//
// 原实现只执行一条 UPDATE：既不释放 Redis 时段锁、也不清空 active_slot_key，
// 于是批量取消后这些时段在 Redis 与 MySQL 两侧都仍被占用，无法再被预约。
func (s *BookingService) BatchUpdateStatus(tenantID uint, ids []uint, status string) (int, error) {
	if len(ids) == 0 {
		return errcode.ErrValidation, fmt.Errorf("请至少选择一条预约")
	}

	// 先取出需要释放时段的记录（仅限当前活跃、且目标状态为非活跃）
	var toRelease []model.Booking
	if !model.IsActiveSlotStatus(status) {
		if err := database.DB.
			Where("id IN ? AND tenant_id = ? AND status IN ?", ids, tenantID,
				[]string{model.BookingPending, model.BookingConfirmed}).
			Find(&toRelease).Error; err != nil {
			return errcode.ErrInternal, fmt.Errorf("查询待更新预约失败: %w", err)
		}
	}

	updates := map[string]any{"status": status}
	if !model.IsActiveSlotStatus(status) {
		updates["active_slot_key"] = nil
	}

	if err := database.DB.Model(&model.Booking{}).
		Where("id IN ? AND tenant_id = ?", ids, tenantID).
		Updates(updates).Error; err != nil {
		return errcode.ErrInternal, fmt.Errorf("批量更新失败: %w", err)
	}

	for i := range toRelease {
		b := toRelease[i]
		s.releaseRedisSlot(tenantID, b.BookDate, b.BookTime, b.ID)
	}
	return errcode.Success, nil
}
