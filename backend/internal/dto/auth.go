package dto

// RegisterReq 租户注册请求
type RegisterReq struct {
	Name     string `json:"name"     binding:"required,min=2,max=50"`
	Email    string `json:"email"    binding:"required,email,max=100"`
	Password string `json:"password" binding:"required,min=6,max=32"`
	Slug     string `json:"slug"     binding:"required,min=4,max=30"` // 预约链接标识
}

// LoginReq 登录请求
type LoginReq struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// LoginResp 登录响应
type LoginResp struct {
	Token string `json:"token"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Slug  string `json:"slug"`
}
