// Package health 提供健康检查与就绪探针。
//
// 原项目没有任何健康检查端点，容器编排无法判断实例是否真的可用：
// Redis 或 RabbitMQ 挂掉时服务只是打了条警告日志继续运行，
// 而防超卖、异步通知这些关键能力其实已经失效，外部却完全看不出来。
package health

import (
	"context"
	"net/http"
	"time"

	"scheduling-saas/internal/database"

	"github.com/gin-gonic/gin"
)

type componentStatus struct {
	OK      bool   `json:"ok"`
	Latency string `json:"latency"`
	Error   string `json:"error,omitempty"`
}

// Healthz 存活探针：只反映进程是否还在响应，不检查下游依赖。
// 依赖故障不应导致容器被重启（重启解决不了下游问题），因此这里始终返回 200。
func Healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "alive",
		"time":   time.Now().Format(time.RFC3339),
	})
}

// Readyz 就绪探针：真实检查下游依赖，任一不可用即返回 503。
//
// 之所以要区分"存活"与"就绪"：Redis 不可用时服务进程还活着，
// 但时段占槽会退化为 MySQL 查询、限流会失效，此时不应把流量导进来。
func Readyz(c *gin.Context) {
	components := map[string]componentStatus{
		"mysql": checkMySQL(),
		"redis": checkRedis(),
	}

	ready := true
	for _, comp := range components {
		if !comp.OK {
			ready = false
			break
		}
	}

	status := http.StatusOK
	state := "ready"
	if !ready {
		status = http.StatusServiceUnavailable
		state = "not_ready"
	}

	c.JSON(status, gin.H{
		"status":     state,
		"components": components,
	})
}

func checkMySQL() componentStatus {
	start := time.Now()
	if err := database.Health(); err != nil {
		return componentStatus{OK: false, Latency: time.Since(start).String(), Error: err.Error()}
	}
	return componentStatus{OK: true, Latency: time.Since(start).String()}
}

func checkRedis() componentStatus {
	if database.Redis == nil {
		return componentStatus{OK: false, Error: "未初始化"}
	}

	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := database.Redis.Ping(ctx).Err(); err != nil {
		return componentStatus{OK: false, Latency: time.Since(start).String(), Error: err.Error()}
	}
	return componentStatus{OK: true, Latency: time.Since(start).String()}
}
