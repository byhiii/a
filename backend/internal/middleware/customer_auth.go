package middleware

import (
	"net/http"
	"strings"

	"scheduling-saas/internal/service"
	"scheduling-saas/pkg/response"

	"github.com/gin-gonic/gin"
)

// CustomerAuthRequired 客户 JWT 认证中间件
// 从 Authorization header 提取 Bearer token，解析出 customer_id 注入 context
func CustomerAuthRequired(customerSvc *service.CustomerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			response.Fail(c, http.StatusUnauthorized, 1002)
			c.Abort()
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		customerID, email, err := customerSvc.ParseCustomerToken(token)
		if err != nil {
			response.FailWithMsg(c, http.StatusUnauthorized, 1002, "登录已过期，请重新登录")
			c.Abort()
			return
		}

		c.Set("customer_id", customerID)
		c.Set("customer_email", email)
		c.Next()
	}
}
