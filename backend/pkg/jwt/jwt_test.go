package jwt

import (
	"testing"
)

func TestGenerateAndParse(t *testing.T) {
	mgr := New("test-secret-key-12345", 24)

	claims := map[string]any{
		"tenant_id": uint(1),
		"email":     "test@test.com",
		"role":      "tenant",
	}

	token, err := mgr.Generate(claims)
	if err != nil {
		t.Fatalf("Generate() 失败: %v", err)
	}
	if token == "" {
		t.Fatal("Generate() 返回空 token")
	}

	parsed, err := mgr.Parse(token)
	if err != nil {
		t.Fatalf("Parse() 失败: %v", err)
	}

	if parsed["tenant_id"] != float64(1) {
		t.Errorf("tenant_id = %v, 期望 1", parsed["tenant_id"])
	}
	if parsed["email"] != "test@test.com" {
		t.Errorf("email = %v, 期望 test@test.com", parsed["email"])
	}
	if parsed["role"] != "tenant" {
		t.Errorf("role = %v, 期望 tenant", parsed["role"])
	}
}

func TestParseInvalidToken(t *testing.T) {
	mgr := New("secret", 24)

	_, err := mgr.Parse("invalid.token.here")
	if err == nil {
		t.Fatal("Parse() 期望错误，但返回 nil")
	}
}

func TestParseExpiredToken(t *testing.T) {
	mgr := New("secret", 0) // 0 小时 = 过期

	token, err := mgr.Generate(map[string]any{"tenant_id": uint(1)})
	if err != nil {
		t.Fatalf("Generate() 失败: %v", err)
	}

	_, err = mgr.Parse(token)
	if err == nil {
		t.Fatal("Parse() 期望过期错误，但返回 nil")
	}
}

func TestGenerateWithCustomFields(t *testing.T) {
	mgr := New("secret", 24)

	token, err := mgr.Generate(map[string]any{
		"customer_id": uint(42),
		"email":       "customer@test.com",
		"role":        "customer",
	})
	if err != nil {
		t.Fatalf("Generate() 失败: %v", err)
	}

	parsed, err := mgr.Parse(token)
	if err != nil {
		t.Fatalf("Parse() 失败: %v", err)
	}

	if parsed["customer_id"] != float64(42) {
		t.Errorf("customer_id = %v, 期望 42", parsed["customer_id"])
	}
	if parsed["role"] != "customer" {
		t.Errorf("role = %v, 期望 customer", parsed["role"])
	}
}
