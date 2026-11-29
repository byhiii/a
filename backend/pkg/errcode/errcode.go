package errcode

// 业务错误码定义
// 前端根据 code 直接映射提示文案，无需硬编码字符串
const (
	// 通用 1000-1999
	Success         = 0
	ErrInternal     = 1000
	ErrBadRequest   = 1001
	ErrUnauthorized = 1002
	ErrForbidden    = 1003
	ErrNotFound     = 1004
	ErrValidation   = 1005

	// 租户 2000-2099
	ErrTenantEmailExists   = 2000 // 邮箱已被注册
	ErrTenantNotFound      = 2001 // 租户不存在
	ErrTenantWrongPassword = 2002 // 密码错误

	// 服务项目 2100-2199
	ErrServiceNotFound = 2100 // 服务项目不存在

	// 预约 2150-2199
	ErrSlotTaken = 2150 // 时段已被占用

	// 工作时间 2200-2299
	ErrWorkingHoursConflict = 2200 // 工作时间冲突

	// 客户 2300-2399
	ErrCustomerEmailExists   = 2300 // 客户邮箱已注册
	ErrCustomerNotFound      = 2301 // 客户不存在
	ErrCustomerWrongPassword = 2302 // 客户密码错误
)

// 错误码对应的中文提示
var messages = map[int]string{
	Success:                  "成功",
	ErrInternal:              "服务器内部错误",
	ErrBadRequest:            "请求参数错误",
	ErrUnauthorized:          "请先登录",
	ErrForbidden:             "无权限访问",
	ErrNotFound:              "资源不存在",
	ErrValidation:            "参数校验失败",
	ErrTenantEmailExists:     "该邮箱已被注册",
	ErrTenantNotFound:        "账号不存在",
	ErrTenantWrongPassword:   "密码错误",
	ErrServiceNotFound:       "服务项目不存在",
	ErrSlotTaken:             "该时段已被预约，请选择其他时间",
	ErrWorkingHoursConflict:  "工作时间与已有设置冲突",
	ErrCustomerEmailExists:   "该邮箱已被注册，请直接登录",
	ErrCustomerNotFound:      "账号不存在，请先注册",
	ErrCustomerWrongPassword: "密码错误",
}

// Message 根据错误码获取中文提示
func Message(code int) string {
	if msg, ok := messages[code]; ok {
		return msg
	}
	return "未知错误"
}
