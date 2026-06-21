package handler

import (
	"net/http"

	"scheduling-saas/internal/service"
	ws "scheduling-saas/pkg/ws"

	"github.com/gin-gonic/gin"
)

// WSAuth WebSocket 认证包装器（从 query 参数取 token）
func WSAuth(authSvc *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.Query("token")
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "缺少 token"})
			return
		}

		tenantID, _, err := authSvc.ParseToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "token 无效"})
			return
		}

		c.Set("tenant_id", tenantID)
		ws.DefaultHub.HandleWS(c.Writer, c.Request, tenantID)
	}
}
