package errcode

import (
	"testing"
)

func TestMessageExists(t *testing.T) {
	tests := []struct {
		code    int
		expect  string
	}{
		{Success, "成功"},
		{ErrInternal, "服务器内部错误"},
		{ErrUnauthorized, "请先登录"},
		{ErrTenantEmailExists, "该邮箱已被注册"},
		{ErrCustomerEmailExists, "该邮箱已被注册，请直接登录"},
		{ErrCustomerNotFound, "账号不存在，请先注册"},
	}

	for _, tt := range tests {
		got := Message(tt.code)
		if got != tt.expect {
			t.Errorf("Message(%d) = %q, 期望 %q", tt.code, got, tt.expect)
		}
	}
}

func TestMessageUnknown(t *testing.T) {
	got := Message(99999)
	if got != "未知错误" {
		t.Errorf("未知错误码应该返回 %q, 实际 %q", "未知错误", got)
	}
}

func TestAllCodesUnique(t *testing.T) {
	// 所有错误码必须不同
	codes := []int{
		Success, ErrInternal, ErrBadRequest, ErrUnauthorized, ErrForbidden,
		ErrNotFound, ErrValidation,
		ErrTenantEmailExists, ErrTenantNotFound, ErrTenantWrongPassword,
		ErrServiceNotFound,
		ErrWorkingHoursConflict,
		ErrCustomerEmailExists, ErrCustomerNotFound, ErrCustomerWrongPassword,
	}

	seen := make(map[int]bool)
	for _, c := range codes {
		if seen[c] {
			t.Errorf("重复错误码: %d", c)
		}
		seen[c] = true
	}

	// 所有错误码必须有对应的消息
	for _, c := range codes {
		msg := Message(c)
		if msg == "未知错误" {
			t.Errorf("错误码 %d 缺少对应的消息定义", c)
		}
	}
}
