package dto

// TenantSettingResp 租户设置响应
type TenantSettingResp struct {
	TenantName        string `json:"tenant_name"`
	Slug              string `json:"slug"`
	Description       string `json:"description"`
	AutoConfirm       bool   `json:"auto_confirm"`
	CancelBeforeHours int    `json:"cancel_before_hours"`
	BookingPageTitle  string `json:"booking_page_title"`
	ThankYouMessage   string `json:"thank_you_message"`
}

// UpdateSettingsReq 更新设置请求
type UpdateSettingsReq struct {
	TenantName        string `json:"tenant_name"        binding:"required,min=1,max=100"`
	Slug              string `json:"slug"               binding:"required,min=4,max=50"`
	Description       string `json:"description"        binding:"max=500"`
	AutoConfirm       bool   `json:"auto_confirm"`
	CancelBeforeHours int    `json:"cancel_before_hours" binding:"min=0,max=168"`
	BookingPageTitle  string `json:"booking_page_title" binding:"max=200"`
	ThankYouMessage   string `json:"thank_you_message"  binding:"max=500"`
}
