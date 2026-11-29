package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"scheduling-saas/internal/database"
	"scheduling-saas/internal/model"
	"scheduling-saas/pkg/ratelimit"

	"github.com/gin-gonic/gin"
)

// 限流配置 Redis 缓存 key 前缀
const rateConfigPrefix = "rate:config:%d"

// RateLimit 令牌桶限流中间件
// 公开接口（无 tenant_id）：按 IP 限流，固定阈值
// 管理端（有 tenant_id）：从 Redis 缓存读租户配置，缓存失效降级 MySQL
func RateLimit(defaultCapacity, defaultRate int) gin.HandlerFunc {
	return func(c *gin.Context) {
		tid := c.GetUint("tenant_id")

		// 获取限流身份标识和参数
		identity := c.ClientIP()
		cap, rate := defaultCapacity, defaultRate

		if tid > 0 {
			identity = fmt.Sprintf("t%d", tid)
			// 读租户配置（Redis 缓存 → MySQL 兜底）
			if c, r, ok := readTenantRateConfig(tid); ok {
				cap, rate = c, r
			}
		} else {
			// 公开接口限流更严格：容量3，每秒1
			cap, rate = 3, 1
		}

		allowed, _ := ratelimit.Allow("rl", identity, cap, rate)
		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code":    429,
				"message": "请求太频繁，请稍后再试",
			})
			return
		}
		c.Next()
	}
}

// readTenantRateConfig 读租户限流配置（Redis 缓存 5min → MySQL 兜底）
func readTenantRateConfig(tid uint) (cap, rate int, ok bool) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf(rateConfigPrefix, tid)

	// 1. Redis 缓存
	data, err := database.Redis.Get(ctx, cacheKey).Result()
	if err == nil {
		fmt.Sscanf(data, "%d:%d", &cap, &rate)
		if cap > 0 && rate > 0 {
			return cap, rate, true
		}
	}

	// 2. MySQL 兜底
	var s model.TenantSetting
	if err := database.DB.Where("tenant_id = ?", tid).First(&s).Error; err == nil {
		cap, rate = s.RateLimitCapacity, s.RateLimitRate
		if cap <= 0 {
			cap = 10
		}
		if rate <= 0 {
			rate = 2
		}
		// 写入 Redis 缓存，5 分钟过期
		database.Redis.Set(ctx, cacheKey, fmt.Sprintf("%d:%d", cap, rate), 5*time.Minute)
		return cap, rate, true
	}

	return 0, 0, false
}
