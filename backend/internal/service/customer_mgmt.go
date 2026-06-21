package service

import (
	"fmt"

	"scheduling-saas/internal/database"
	"scheduling-saas/internal/dto"
	"scheduling-saas/internal/model"
	"scheduling-saas/pkg/errcode"
)

type CustomerMgmtService struct{}

func NewCustomerMgmtService() *CustomerMgmtService {
	return &CustomerMgmtService{}
}

// ListAggregated 从预约记录聚合客户列表（按手机号分组）
func (s *CustomerMgmtService) ListAggregated(tenantID uint, search string, page, size int) ([]dto.CustomerListItem, int64, int, error) {
	// 用原生 SQL 聚合：按 customer_phone 分组
	baseQuery := database.DB.Model(&model.Booking{}).
		Select("customer_name, customer_phone, MAX(customer_email) as customer_email, COUNT(*) as booking_count, MAX(book_date) as last_booking_at").
		Where("tenant_id = ?", tenantID)

	if search != "" {
		baseQuery = baseQuery.Where("(customer_name LIKE ? OR customer_phone LIKE ?)",
			"%"+search+"%", "%"+search+"%")
	}

	baseQuery = baseQuery.Group("customer_phone, customer_name")

	var total int64
	database.DB.Table("(?) as sub", baseQuery).Count(&total)

	if page < 1 {
		page = 1
	}
	if size < 1 || size > 50 {
		size = 15
	}
	offset := (page - 1) * size

	type row struct {
		CustomerName  string `gorm:"column:customer_name"`
		CustomerPhone string `gorm:"column:customer_phone"`
		CustomerEmail string `gorm:"column:customer_email"`
		BookingCount  int64  `gorm:"column:booking_count"`
		LastBookingAt string `gorm:"column:last_booking_at"`
	}

	var rows []row
	if err := baseQuery.
		Order("last_booking_at DESC").
		Offset(offset).Limit(size).
		Scan(&rows).Error; err != nil {
		return nil, 0, errcode.ErrInternal, fmt.Errorf("查询客户列表失败: %w", err)
	}

	list := make([]dto.CustomerListItem, len(rows))
	for i, r := range rows {
		list[i] = dto.CustomerListItem{
			CustomerName:  r.CustomerName,
			CustomerPhone: r.CustomerPhone,
			CustomerEmail: r.CustomerEmail,
			BookingCount:  r.BookingCount,
			LastBookingAt: r.LastBookingAt,
		}
	}

	return list, total, errcode.Success, nil
}

// GetCustomerBookings 获取某个客户的预约历史
func (s *CustomerMgmtService) GetCustomerBookings(tenantID uint, phone string) ([]dto.CustomerBookingResp, int, error) {
	var rows []dto.CustomerBookingResp
	err := database.DB.Model(&model.Booking{}).
		Select("bookings.id, tenants.name as tenant_name, tenants.slug as tenant_slug, service_items.name as service_name, bookings.book_date, bookings.book_time, bookings.status, bookings.created_at").
		Joins("JOIN tenants ON tenants.id = bookings.tenant_id").
		Joins("JOIN service_items ON service_items.id = bookings.service_item_id").
		Where("bookings.tenant_id = ? AND bookings.customer_phone = ?", tenantID, phone).
		Order("bookings.book_date DESC, bookings.book_time DESC").
		Scan(&rows).Error
	if err != nil {
		return nil, errcode.ErrInternal, fmt.Errorf("查询客户预约历史失败: %w", err)
	}
	return rows, errcode.Success, nil
}
