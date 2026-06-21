package dto

// CustomerListItem 客户列表项（从预约记录聚合）
type CustomerListItem struct {
	CustomerName  string `json:"customer_name"`
	CustomerPhone string `json:"customer_phone"`
	CustomerEmail string `json:"customer_email"`
	BookingCount  int64  `json:"booking_count"`
	LastBookingAt string `json:"last_booking_at"`
}

// CustomerListResp 客户列表响应
type CustomerListResp struct {
	List  []CustomerListItem `json:"list"`
	Total int64              `json:"total"`
}
