package model

// ServiceItem 服务项目（如"洗牙30分钟 ¥200"）
// 属于某个租户
type ServiceItem struct {
	BaseModel
	TenantID        uint   `gorm:"index;not null;comment:所属租户ID" json:"tenant_id"`
	Name            string `gorm:"type:varchar(100);not null;comment:服务名称" json:"name"`
	Description     string `gorm:"type:varchar(500);comment:服务描述" json:"description"`
	DurationMinutes int    `gorm:"not null;comment:服务时长(分钟)" json:"duration_minutes"`
	Price           int    `gorm:"default:0;comment:价格(分)" json:"price"` // 价格用分存储，避免浮点精度问题
	IsActive        bool   `gorm:"default:true;comment:是否启用" json:"is_active"`
}
