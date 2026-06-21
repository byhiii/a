package dto

// CustomerRegisterReq 客户注册请求
type CustomerRegisterReq struct {
	Name     string `json:"name"  binding:"required,min=1,max=100"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6,max=50"`
	Phone    string `json:"phone" binding:"omitempty,min=5,max=20"`
}

// CustomerLoginReq 客户登录请求
type CustomerLoginReq struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required,min=6,max=50"`
}

// CustomerLoginResp 客户登录响应
type CustomerLoginResp struct {
	Token string `json:"token"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

// TenantPublicItem 租户列表项（公开）
type TenantPublicItem struct {
	ID             uint   `json:"id"`
	Name           string `json:"name"`
	Slug           string `json:"slug"`
	ServiceCount   int64  `json:"service_count"`
	BookingCount   int64  `json:"booking_count"`
	FirstService   string `json:"first_service"` // 代表服务名
}

// TenantPublicListResp 租户列表响应
type TenantPublicListResp struct {
	List  []TenantPublicItem `json:"list"`
	Total int64              `json:"total"`
}

// TenantDetailResp 租户详情（公开，含完整服务列表）
type TenantDetailResp struct {
	ID          uint                      `json:"id"`
	Name        string                    `json:"name"`
	Slug        string                    `json:"slug"`
	Description string                    `json:"description"`
	Services    []PublicServiceItem       `json:"services"`
	Hours       []WorkingHoursResp        `json:"working_hours"`
}
