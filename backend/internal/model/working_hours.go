package model

// WorkingHours 工作时间设置
// 租户可以为每天设置不同的工作时间段
// day_of_week: 0=周日 1=周一 ... 6=周六
type WorkingHours struct {
	BaseModel
	TenantID   uint   `gorm:"index;not null;comment:所属租户ID" json:"tenant_id"`
	DayOfWeek  int    `gorm:"not null;comment:星期几(0-6)" json:"day_of_week"`
	StartTime  string `gorm:"type:varchar(5);not null;comment:开始时间 HH:MM" json:"start_time"` // "09:00"
	EndTime    string `gorm:"type:varchar(5);not null;comment:结束时间 HH:MM" json:"end_time"`   // "17:00"
	IsActive   bool   `gorm:"default:true;comment:是否启用" json:"is_active"`
}

// WeekDayName 返回中文星期名称
func (w *WorkingHours) WeekDayName() string {
	names := []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
	if w.DayOfWeek >= 0 && w.DayOfWeek <= 6 {
		return names[w.DayOfWeek]
	}
	return "未知"
}
