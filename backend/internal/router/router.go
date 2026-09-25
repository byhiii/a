package router

import (
	"scheduling-saas/internal/handler"
	"scheduling-saas/internal/health"
	"scheduling-saas/internal/middleware"
	"scheduling-saas/internal/service"

	"github.com/gin-gonic/gin"
)

func SetupWithAuth(
	authHandler *handler.AuthHandler,
	serviceItemHandler *handler.ServiceItemHandler,
	workingHoursHandler *handler.WorkingHoursHandler,
	bookingHandler *handler.BookingHandler,
	bookingMgmtHandler *handler.BookingMgmtHandler,
	customerHandler *handler.CustomerHandler,
	customerMgmtHandler *handler.CustomerMgmtHandler,
	tenantPublicHandler *handler.TenantPublicHandler,
	dashboardHandler *handler.DashboardHandler,
	settingsHandler *handler.SettingsHandler,
	authService *service.AuthService,
	customerService *service.CustomerService,
) *gin.Engine {
	r := gin.Default()

	r.Use(middleware.CORS())
	r.Use(middleware.Logger())
	r.Use(middleware.Idempotent()) // 全局幂等中间件

	// 运维端点：容器编排与负载均衡据此判断实例可用性。
	// 放在业务前缀之外，且不经过限流与幂等中间件。
	r.GET("/healthz", health.Healthz)
	r.GET("/readyz", health.Readyz)

	api := r.Group("/api/v1")
	{
		// ========== 租户（商家）公开 ==========
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// 公开预约（无需登录，但有令牌桶限流：容量10，每秒2令牌）
		book := api.Group("/book")
		{
			book.GET("/:slug", bookingHandler.PublicPage)
			book.POST("/:slug/booking", middleware.RateLimit(10, 2), bookingHandler.CreateBooking)
		}

		// ========== 客户公开 ==========
		customer := api.Group("/customer")
		{
			customer.POST("/register", customerHandler.Register)
			customer.POST("/login", customerHandler.Login)

			customerAuth := customer.Group("")
			customerAuth.Use(middleware.CustomerAuthRequired(customerService))
			{
				customerAuth.GET("/bookings", customerHandler.GetMyBookings)
				customerAuth.POST("/bookings", middleware.RateLimit(10, 2), customerHandler.CreateBooking)
			}
		}

		// ========== 租户列表（公开浏览）==========
		tenants := api.Group("/tenants")
		{
			tenants.GET("", tenantPublicHandler.List)
			tenants.GET("/:slug", tenantPublicHandler.Detail)
		}
	}

	// WebSocket（独立认证：从 query 参数取 token）
	api.GET("/ws", handler.WSAuth(authService))

	// ========== 租户管理端（需 JWT）==========
	authorized := api.Group("")
	authorized.Use(middleware.AuthRequired(authService))
	{
		// 仪表盘
		dashboard := authorized.Group("/dashboard")
		{
			dashboard.GET("/full", dashboardHandler.Full)
		}

		// 预约管理
		bookings := authorized.Group("/bookings")
		{
			bookings.GET("", bookingMgmtHandler.List)
			bookings.GET("/:id", bookingMgmtHandler.Detail)
			bookings.PUT("/:id/status", bookingMgmtHandler.UpdateStatus)
			bookings.POST("/batch-status", bookingMgmtHandler.BatchStatus)
		}

		// 客户管理
		customers := authorized.Group("/customers")
		{
			customers.GET("", customerMgmtHandler.List)
			customers.GET("/bookings", customerMgmtHandler.GetBookings)
		}

		// 服务管理
		services := authorized.Group("/services")
		{
			services.POST("", serviceItemHandler.Create)
			services.GET("", serviceItemHandler.List)
			services.GET("/stats", serviceItemHandler.Stats)
			services.PUT("/:id", serviceItemHandler.Update)
			services.DELETE("/:id", serviceItemHandler.Delete)
		}

		// 店铺设置
		settings := authorized.Group("/settings")
		{
			settings.GET("", settingsHandler.Get)
			settings.PUT("", settingsHandler.Update)
		}

		// 工作时间
		wh := authorized.Group("/working-hours")
		{
			wh.POST("", workingHoursHandler.Set)
			wh.GET("", workingHoursHandler.List)
			wh.DELETE("/:day", workingHoursHandler.Delete)
		}
	}

	return r
}
