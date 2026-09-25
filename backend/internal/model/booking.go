package model

import "fmt"

// 预约状态
const (
	BookingPending   = "pending"
	BookingConfirmed = "confirmed"
	BookingCancelled = "cancelled"
	BookingCompleted = "completed"
	BookingNoShow    = "no_show"
)

// IsActiveSlotStatus 判断该状态是否仍占用时段。
//
// 只有 pending / confirmed 占用时段；cancelled 与 no_show 必须释放，
// 否则被取消的时段将永久无法再被预约。
func IsActiveSlotStatus(status string) bool {
	return status == BookingPending || status == BookingConfirmed
}

// Booking 预约记录
type Booking struct {
	BaseModel
	TenantID      uint        `gorm:"index;not null;comment:所属租户ID" json:"tenant_id"`
	ServiceItemID uint        `gorm:"index;not null;comment:服务项目ID" json:"service_item_id"`
	ServiceItem   ServiceItem `gorm:"foreignKey:ServiceItemID" json:"service_item,omitempty"`
	CustomerID    *uint       `gorm:"index;comment:客户ID(登录用户)" json:"customer_id"`
	CustomerName  string      `gorm:"type:varchar(50);not null" json:"customer_name"`
	CustomerPhone string      `gorm:"type:varchar(20);not null" json:"customer_phone"`
	CustomerEmail string      `gorm:"type:varchar(100);not null" json:"customer_email"`
	BookDate      string      `gorm:"index;type:varchar(10);not null;comment:预约日期" json:"book_date"`
	BookTime      string      `gorm:"index;type:varchar(5);not null;comment:预约时间" json:"book_time"`
	EndTime       string      `gorm:"type:varchar(5);comment:结束时间" json:"end_time"`
	Status        string      `gorm:"type:varchar(20);default:pending;index;comment:pending/confirmed/cancelled/completed/no_show" json:"status"`
	Remark        string      `gorm:"type:varchar(500);comment:备注" json:"remark"`
	CancelReason  string      `gorm:"type:varchar(500);comment:取消原因" json:"cancel_reason"`
	Version       int         `gorm:"default:0;comment:乐观锁版本号" json:"version"`

	// ActiveSlotKey 活跃时段占位键，取值 "租户ID:日期:时间"，仅在 pending/confirmed 时非空。
	//
	// 为什么需要它：原实现把唯一索引直接建在 (tenant_id, book_date, book_time) 上，
	// 而取消预约只改 status、行仍在表里，于是该时段的唯一约束一直被占用，
	// 任何新预约插入都会冲突 —— 取消功能等于把时段永久封死。
	//
	// 用可空列做唯一约束可以解决：MySQL 的唯一索引允许多个 NULL，
	// 因此取消/爽约时把该列置 NULL 即释放时段；同时活跃预约之间仍由数据库层面
	// 保证互斥，Redis 不可用时的降级路径也依然安全。
	ActiveSlotKey *string `gorm:"uniqueIndex:uk_active_slot;type:varchar(64);default:null;comment:活跃时段占位键,取消时置NULL" json:"-"`
}

// BuildSlotKey 生成活跃时段占位键
func BuildSlotKey(tenantID uint, bookDate, bookTime string) string {
	return fmt.Sprintf("%d:%s:%s", tenantID, bookDate, bookTime)
}

// TableName 显式指定表名，避免 GORM 命名策略变化导致迁移到错误的表
func (Booking) TableName() string {
	return "bookings"
}
