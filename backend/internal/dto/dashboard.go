package dto

// TodayBookingItem 今日排期项
type TodayBookingItem struct {
	ID            uint   `json:"id"`
	Time          string `json:"time"`
	ServiceName   string `json:"service_name"`
	CustomerName  string `json:"customer_name"`
	CustomerPhone string `json:"customer_phone"`
	Status        string `json:"status"`
}

// TodayScheduleResp 今日排期响应
type TodayScheduleResp struct {
	Bookings []TodayBookingItem `json:"bookings"`
	Total    int64              `json:"total"`
}

// TrendItem 趋势数据点
type TrendItem struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

// DashboardFullResp 仪表盘全量数据
type DashboardFullResp struct {
	ServiceCount  int64              `json:"service_count"`
	TodayBookings int64              `json:"today_bookings"`
	WeekBookings  int64              `json:"week_bookings"`
	PendingCount  int64              `json:"pending_count"`
	TodaySchedule []TodayBookingItem `json:"today_schedule"`
	Upcoming      []BookingListItem  `json:"upcoming"`
	Trends        []TrendItem        `json:"trends"`
}
