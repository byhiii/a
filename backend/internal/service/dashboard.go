package service

import (
	"fmt"
	"time"

	"scheduling-saas/internal/database"
	"scheduling-saas/internal/dto"
	"scheduling-saas/internal/model"
	"scheduling-saas/pkg/errcode"
)

type DashboardService struct{}

func NewDashboardService() *DashboardService {
	return &DashboardService{}
}

// GetFull 获取仪表盘全量数据
func (s *DashboardService) GetFull(tenantID uint) (*dto.DashboardFullResp, int, error) {
	today := time.Now().Format("2006-01-02")

	// 统计卡片
	var serviceCount, todayBookings, weekBookings, pendingCount int64
	database.DB.Model(&model.ServiceItem{}).Where("tenant_id = ? AND is_active = ?", tenantID, true).Count(&serviceCount)
	database.DB.Model(&model.Booking{}).Where("tenant_id = ? AND book_date = ?", tenantID, today).Count(&todayBookings)
	database.DB.Model(&model.Booking{}).Where("tenant_id = ? AND book_date = ? AND status = ?", tenantID, today, "pending").Count(&pendingCount)

	weekStart := time.Now().AddDate(0, 0, -int(time.Now().Weekday())).Format("2006-01-02")
	database.DB.Model(&model.Booking{}).Where("tenant_id = ? AND book_date >= ?", tenantID, weekStart).Count(&weekBookings)

	// 今日排期
	todaySchedule := s.getTodaySchedule(tenantID)

	// 待处理预约（最近5条）
	upcoming := s.getUpcoming(tenantID)

	// 7日趋势
	trends := s.getTrends(tenantID)

	return &dto.DashboardFullResp{
		ServiceCount:  serviceCount,
		TodayBookings: todayBookings,
		WeekBookings:  weekBookings,
		PendingCount:  pendingCount,
		TodaySchedule: todaySchedule,
		Upcoming:      upcoming,
		Trends:        trends,
	}, errcode.Success, nil
}

func (s *DashboardService) getTodaySchedule(tenantID uint) []dto.TodayBookingItem {
	var bookings []model.Booking
	today := time.Now().Format("2006-01-02")
	database.DB.Model(&model.Booking{}).
		Preload("ServiceItem").
		Where("tenant_id = ? AND book_date = ?", tenantID, today).
		Order("book_time ASC").
		Find(&bookings)

	items := make([]dto.TodayBookingItem, 0, len(bookings))
	for _, b := range bookings {
		items = append(items, dto.TodayBookingItem{
			ID:            b.ID,
			Time:          b.BookTime,
			ServiceName:   b.ServiceItem.Name,
			CustomerName:  b.CustomerName,
			CustomerPhone: b.CustomerPhone,
			Status:        b.Status,
		})
	}
	return items
}

func (s *DashboardService) getUpcoming(tenantID uint) []dto.BookingListItem {
	var bookings []model.Booking
	database.DB.Model(&model.Booking{}).
		Preload("ServiceItem").
		Where("tenant_id = ? AND status IN ?", tenantID, []string{"pending", "confirmed"}).
		Order("book_date ASC, book_time ASC").
		Limit(5).
		Find(&bookings)

	items := make([]dto.BookingListItem, 0, len(bookings))
	for _, b := range bookings {
		items = append(items, dto.BookingListItem{
			ID:            b.ID,
			ServiceName:   b.ServiceItem.Name,
			CustomerName:  b.CustomerName,
			CustomerPhone: b.CustomerPhone,
			BookDate:      b.BookDate,
			BookTime:      b.BookTime,
			Status:        b.Status,
			CreatedAt:     b.CreatedAt.Format("01-02 15:04"),
		})
	}
	return items
}

func (s *DashboardService) getTrends(tenantID uint) []dto.TrendItem {
	trends := make([]dto.TrendItem, 7)
	for i := 6; i >= 0; i-- {
		date := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		var count int64
		database.DB.Model(&model.Booking{}).
			Where("tenant_id = ? AND book_date = ?", tenantID, date).
			Count(&count)
		trends[6-i] = dto.TrendItem{Date: date[5:], Count: count} // MM-DD
	}
	return trends
}

// 防止未使用导入
var _ = fmt.Sprintf
