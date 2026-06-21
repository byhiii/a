package model

// Tenant 租户（使用系统的商家/个人）
type Tenant struct {
	BaseModel
	Name        string `gorm:"type:varchar(100);not null;comment:租户名称" json:"name"`
	Email       string `gorm:"type:varchar(100);uniqueIndex;not null;comment:登录邮箱" json:"email"`
	Password    string `gorm:"type:varchar(255);not null;comment:bcrypt密码" json:"-"`
	Slug        string `gorm:"type:varchar(50);uniqueIndex;not null;comment:预约链接标识" json:"slug"`
	Description string `gorm:"type:varchar(500);comment:店铺描述" json:"description"`
}

