package model

// Customer 客户（预约服务的终端用户）
// 客户注册后可以浏览租户并预约，可查看自己的预约历史
type Customer struct {
	BaseModel
	Name     string `gorm:"type:varchar(100);not null;comment:客户姓名" json:"name"`
	Email    string `gorm:"type:varchar(100);uniqueIndex;not null;comment:登录邮箱" json:"email"`
	Password string `gorm:"type:varchar(255);not null;comment:bcrypt密码" json:"-"`
	Phone    string `gorm:"type:varchar(20);comment:手机号" json:"phone"`
	Avatar   string `gorm:"type:varchar(255);comment:头像URL" json:"avatar"`
}
