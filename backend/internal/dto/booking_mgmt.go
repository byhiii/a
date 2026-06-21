package dto

// BookingListReq 预约列表查询参数
type BookingListReq struct {
	Page       int    `form:"page" json:"page"`
	Size       int    `form:"size" json:"size"`
	Status     string `form:"status" json:"status"`
	ServiceID  uint   `form:"service_id" json:"service_id"`
	DateFrom   string `form:"date_from" json:"date_from"`
	DateTo     string `form:"date_to" json:"date_to"`
	Search     string `form:"search" json:"search"` // 按客户名/手机号搜索
	SortBy     string `form:"sort_by" json:"sort_by"`
}

// BookingListItem 预约列表项
type BookingListItem struct {
	ID             uint   `json:"id"`
	ServiceName    string `json:"service_name"`
	CustomerName   string `json:"customer_name"`
	CustomerPhone  string `json:"customer_phone"`
	BookDate       string `json:"book_date"`
	BookTime       string `json:"book_time"`
	Status         string `json:"status"`
	CreatedAt      string `json:"created_at"`
}

// BookingListResp 预约列表响应
type BookingListResp struct {
	List  []BookingListItem `json:"list"`
	Total int64             `json:"total"`
}

// BookingDetailResp 预约详情
type BookingDetailResp struct {
	ID             uint   `json:"id"`
	TenantID       uint   `json:"tenant_id"`
	ServiceName    string `json:"service_name"`
	ServiceDuration int   `json:"service_duration"`
	ServicePrice   int    `json:"service_price"`
	CustomerName   string `json:"customer_name"`
	CustomerPhone  string `json:"customer_phone"`
	CustomerEmail  string `json:"customer_email"`
	BookDate       string `json:"book_date"`
	BookTime       string `json:"book_time"`
	EndTime        string `json:"end_time"`
	Status         string `json:"status"`
	Remark         string `json:"remark"`
	CancelReason   string `json:"cancel_reason"`
	CreatedAt      string `json:"created_at"`
}

// UpdateBookingStatusReq 更新预约状态
type UpdateBookingStatusReq struct {
	Status       string `json:"status" binding:"required,oneof=confirmed completed cancelled no_show"`
	CancelReason string `json:"cancel_reason"`
}

// BatchStatusReq 批量更新状态
type BatchStatusReq struct {
	IDs    []uint `json:"ids" binding:"required,min=1"`
	Status string `json:"status" binding:"required,oneof=confirmed completed cancelled no_show"`
}
