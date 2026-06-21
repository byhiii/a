package dto

// PublicTenantResp 公开预约页的租户信息
type PublicTenantResp struct {
	Name     string              `json:"name"`
	Slug     string              `json:"slug"`
	Services []PublicServiceItem `json:"services"`
}

// PublicServiceItem 公开预约页的服务项目
type PublicServiceItem struct {
	ID              uint   `json:"id"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	DurationMinutes int    `json:"duration_minutes"`
	Price           int    `json:"price"` // 分为单位
}

// BookingReq 预约请求（公开预约，客户信息必填）
type BookingReq struct {
	ServiceItemID uint   `json:"service_item_id" binding:"required"`
	CustomerName  string `json:"customer_name"  binding:"required,min=1,max=50"`
	CustomerPhone string `json:"customer_phone" binding:"required,min=5,max=20"`
	CustomerEmail string `json:"customer_email" binding:"required,email"`
	BookDate      string `json:"book_date"      binding:"required,len=10"` // 2026-06-25
	BookTime      string `json:"book_time"      binding:"required,len=5"`  // 14:00
}

// CustomerBookingReq 登录客户预约请求（客户信息从JWT获取）
type CustomerBookingReq struct {
	TenantID      uint   `json:"tenant_id"       binding:"required"`
	ServiceItemID uint   `json:"service_item_id" binding:"required"`
	BookDate      string `json:"book_date"       binding:"required,len=10"`
	BookTime      string `json:"book_time"       binding:"required,len=5"`
	Remark        string `json:"remark"` // 可选备注
}

// CustomerBookingResp 客户查看自己的预约（同时作为 GORM 扫描目标）
type CustomerBookingResp struct {
	ID          uint   `json:"id"          gorm:"column:id"`
	TenantName  string `json:"tenant_name"  gorm:"column:tenant_name"`
	TenantSlug  string `json:"tenant_slug"  gorm:"column:tenant_slug"`
	ServiceName string `json:"service_name" gorm:"column:service_name"`
	BookDate    string `json:"book_date"    gorm:"column:book_date"`
	BookTime    string `json:"book_time"    gorm:"column:book_time"`
	Status      string `json:"status"       gorm:"column:status"`
	CreatedAt   string `json:"created_at"   gorm:"column:created_at"`
}

// NewCustomerBookingRespList 从 service 层查询结果转换为响应列表
func NewCustomerBookingRespList(rows []CustomerBookingResp) []CustomerBookingResp {
	if rows == nil {
		return []CustomerBookingResp{}
	}
	return rows
}
