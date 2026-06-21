package middleware

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"scheduling-saas/internal/database"

	"github.com/gin-gonic/gin"
)

// Idempotent 全局幂等中间件（基于 Redis + 请求体哈希）
// 客户端需在 Header 带 X-Idempotency-Key
func Idempotent() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == "GET" || c.Request.Method == "HEAD" {
			c.Next()
			return
		}

		key := c.GetHeader("X-Idempotency-Key")
		if key == "" {
			c.Next()
			return
		}

		// 读 body 并还原（GetRawData 会消耗 body）
		bodyBytes, _ := io.ReadAll(c.Request.Body)
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		redisKey := fmt.Sprintf("idempotent:%s:%d", key, len(bodyBytes))
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		// SET NX（不存在才写，5 分钟过期）
		ok, err := database.Redis.SetNX(ctx, redisKey, "1", 5*time.Minute).Result()
		if err != nil {
			// Redis 挂了降级放行
			c.Next()
			return
		}
		if !ok {
			c.AbortWithStatusJSON(http.StatusConflict, gin.H{
				"code":    409,
				"message": "请勿重复提交",
				"data":    nil,
			})
			return
		}
		c.Next()
	}
}
