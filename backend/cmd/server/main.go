package main

import (
	"fmt"
	"log"

	"scheduling-saas/internal/config"
	"scheduling-saas/internal/database"
	"scheduling-saas/internal/handler"
	"scheduling-saas/internal/model"
	"scheduling-saas/internal/router"
	"scheduling-saas/internal/service"
	jwtpkg "scheduling-saas/pkg/jwt"
	"scheduling-saas/pkg/logger"
	mq "scheduling-saas/pkg/mq"
	"scheduling-saas/pkg/worker"
)

func main() {
	// 0. 初始化日志
	logger.Init("debug")
	defer logger.Sync()

	// 1. 加载配置
	cfg, err := config.AutoLoad()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		log.Fatalf("配置校验失败: %v", err)
	}

	// 2. 连接数据库 + 自动建表
	if err := database.Init(&cfg.Database,
		&model.Tenant{},
		&model.Customer{},
		&model.ServiceItem{},
		&model.WorkingHours{},
		&model.Booking{},
		&model.TenantSetting{},
		&model.NotificationLog{},
	); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}

	// 2.1 连接 Redis
	if err := database.InitRedis(&cfg.Redis); err != nil {
		log.Printf("⚠️  Redis 初始化失败（时段抢占将降级为 MySQL 检查）: %v", err)
	}

	// 2.2 连接 RabbitMQ
	if err := mq.InitRabbitMQ(&cfg.RabbitMQ); err != nil {
		log.Printf("⚠️  RabbitMQ 初始化失败（异步通知暂不可用）: %v", err)
	}

	// 2.3 启动 Worker Pool（8 个 worker，队列 1024）
	worker.DefaultPool = worker.NewPool(8, 1024)
	defer worker.DefaultPool.Shutdown()

	// 3. 初始化基础设施
	jwtMgr := jwtpkg.New(cfg.JWT.Secret, cfg.JWT.ExpireHours)

	// 4. 初始化 Service 层
	authService := service.NewAuthService(jwtMgr)
	customerService := service.NewCustomerService(jwtMgr)
	serviceItemService := service.NewServiceItemService()
	workingHoursService := service.NewWorkingHoursService()
	bookingService := service.NewBookingService()
	tenantPublicService := service.NewTenantPublicService()
	dashboardService := service.NewDashboardService()
	customerMgmtService := service.NewCustomerMgmtService()
	settingsService := service.NewSettingsService()

	// 5. 初始化 Handler 层
	authHandler := handler.NewAuthHandler(authService)
	customerHandler := handler.NewCustomerHandler(customerService, bookingService)
	customerMgmtHandler := handler.NewCustomerMgmtHandler(customerMgmtService)
	serviceItemHandler := handler.NewServiceItemHandler(serviceItemService)
	workingHoursHandler := handler.NewWorkingHoursHandler(workingHoursService)
	bookingHandler := handler.NewBookingHandler(bookingService)
	bookingMgmtHandler := handler.NewBookingMgmtHandler(bookingService)
	tenantPublicHandler := handler.NewTenantPublicHandler(tenantPublicService)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)
	settingsHandler := handler.NewSettingsHandler(settingsService)

	// 6. 组装路由
	r := router.SetupWithAuth(
		authHandler,
		serviceItemHandler,
		workingHoursHandler,
		bookingHandler,
		bookingMgmtHandler,
		customerHandler,
		customerMgmtHandler,
		tenantPublicHandler,
		dashboardHandler,
		settingsHandler,
		authService,
		customerService,
	)

	// 7. 启动服务
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("服务启动: http://localhost%s", addr)
	// log.Fatalf 不支持 %w（只支持 %v），此前误用会导致 go vet 报错
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
