package model

type NotificationLog struct {
	BaseModel
	BookingID  uint   `gorm:"index;not null;comment:关联预约ID" json:"booking_id"`
	Type       string `gorm:"type:varchar(10);not null;comment:sms/email" json:"type"`
	Status     string `gorm:"type:varchar(10);default:pending;comment:pending/success/failed" json:"status"`
	RetryCount int    `gorm:"default:0;comment:重试次数" json:"retry_count"`
	ErrorMsg   string `gorm:"type:varchar(500);comment:错误信息" json:"error_msg"`
}
