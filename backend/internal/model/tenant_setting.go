package model

// TenantSetting 租户个性化设置（每个租户仅一条记录）
type TenantSetting struct {
	BaseModel
	TenantID            uint   `gorm:"uniqueIndex;not null;comment:租户ID" json:"tenant_id"`
	AutoConfirm         bool   `gorm:"default:false;comment:是否自动确认预约" json:"auto_confirm"`
	CancelBeforeHours   int    `gorm:"default:24;comment:允许取消提前小时数" json:"cancel_before_hours"`
	BookingPageTitle    string `gorm:"type:varchar(200);comment:预约页自定义标题" json:"booking_page_title"`
	ThankYouMessage     string `gorm:"type:varchar(500);comment:预约成功提示" json:"thank_you_message"`
	RateLimitCapacity   int    `gorm:"default:10;comment:令牌桶容量" json:"rate_limit_capacity"`
	RateLimitRate       int    `gorm:"default:2;comment:令牌填充速率/秒" json:"rate_limit_rate"`
}
