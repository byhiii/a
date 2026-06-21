package model

// Booking 预约记录
type Booking struct {
	BaseModel
	TenantID      uint        `gorm:"uniqueIndex:uk_slot;index;not null;comment:所属租户ID" json:"tenant_id"`
	ServiceItemID uint        `gorm:"index;not null;comment:服务项目ID" json:"service_item_id"`
	ServiceItem   ServiceItem `gorm:"foreignKey:ServiceItemID" json:"service_item,omitempty"`
	CustomerID    *uint       `gorm:"index;comment:客户ID(登录用户)" json:"customer_id"`
	CustomerName  string      `gorm:"type:varchar(50);not null" json:"customer_name"`
	CustomerPhone string      `gorm:"type:varchar(20);not null" json:"customer_phone"`
	CustomerEmail string      `gorm:"type:varchar(100);not null" json:"customer_email"`
	BookDate      string      `gorm:"uniqueIndex:uk_slot;type:varchar(10);not null;comment:预约日期" json:"book_date"`
	BookTime      string      `gorm:"uniqueIndex:uk_slot;type:varchar(5);not null;comment:预约时间" json:"book_time"`
	EndTime       string      `gorm:"type:varchar(5);comment:结束时间" json:"end_time"`
	Status        string      `gorm:"type:varchar(20);default:pending;comment:pending/confirmed/cancelled/completed/no_show" json:"status"`
	Remark        string      `gorm:"type:varchar(500);comment:备注" json:"remark"`
	CancelReason  string      `gorm:"type:varchar(500);comment:取消原因" json:"cancel_reason"`
	Version       int         `gorm:"default:0;comment:乐观锁版本号" json:"version"`
}
