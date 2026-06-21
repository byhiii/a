package middleware

import (
	"strings"

	"scheduling-saas/internal/service"
	"scheduling-saas/pkg/errcode"
	"scheduling-saas/pkg/response"

	"github.com/gin-gonic/gin"
)

// AuthRequired JWT 鉴权中间件
// 从 Authorization: Bearer xxx 中提取 token，解析出 tenant_id 放入 context
// 未登录或 token 无效直接拦截返回 401
func AuthRequired(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从 Header 获取 token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Fail(c, 401, errcode.ErrUnauthorized)
			return
		}

		// 解析 Bearer token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			response.Fail(c, 401, errcode.ErrUnauthorized)
			return
		}

		tokenString := parts[1]
		tenantID, email, err := authService.ParseToken(tokenString)
		if err != nil {
			response.Fail(c, 401, errcode.ErrUnauthorized)
			return
		}

		// 把 tenant_id 和 email 写入 context，后续 handler 直接取用
		c.Set("tenant_id", tenantID)
		c.Set("email", email)
		c.Next()
	}
}
