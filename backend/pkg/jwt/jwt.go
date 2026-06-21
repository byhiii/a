package jwt

import (
	"fmt"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

// Manager 统一的 JWT 管理器，支持租户、客户、员工等不同角色的 token
type Manager struct {
	secret      string
	expireHours int
}

// New 创建 JWT 管理器
func New(secret string, expireHours int) *Manager {
	return &Manager{secret: secret, expireHours: expireHours}
}

// Generate 生成 JWT token，claims 由调用方传入（如 tenant_id、customer_id、role 等）
func (m *Manager) Generate(customClaims map[string]any) (string, error) {
	claims := jwtlib.MapClaims{
		"exp": time.Now().Add(time.Duration(m.expireHours) * time.Hour).Unix(),
		"iat": time.Now().Unix(),
	}
	for k, v := range customClaims {
		claims[k] = v
	}

	token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.secret))
}

// Parse 解析并验证 JWT token，返回所有 claims
func (m *Manager) Parse(tokenString string) (jwtlib.MapClaims, error) {
	token, err := jwtlib.Parse(tokenString, func(token *jwtlib.Token) (any, error) {
		if _, ok := token.Method.(*jwtlib.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("不支持的签名方法: %v", token.Header["alg"])
		}
		return []byte(m.secret), nil
	})
	if err != nil {
		return nil, fmt.Errorf("解析token失败: %w", err)
	}

	claims, ok := token.Claims.(jwtlib.MapClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("token无效")
	}

	return claims, nil
}
