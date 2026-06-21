package database

import (
	"fmt"
	"log"
	"time"

	"scheduling-saas/internal/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// Init 初始化数据库连接并自动建表
// models 为所有需要自动迁移的 GORM 模型，外部调用时传入
func Init(cfg *config.DatabaseConfig, models ...any) error {
	dsn := cfg.DSN()

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // 开发环境打印所有 SQL，上线改为 logger.Error
	})
	if err != nil {
		return fmt.Errorf("连接数据库失败: %w", err)
	}

	// 自动建表（只增不减列，不会删除已有列）
	if err := db.AutoMigrate(models...); err != nil {
		return fmt.Errorf("自动建表失败: %w", err)
	}

	// 连接池配置（高并发场景关键参数）
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(500)           // 最大打开连接数（压测场景）
	sqlDB.SetMaxIdleConns(50)            // 最大空闲连接数
	sqlDB.SetConnMaxLifetime(time.Hour)  // 连接最大存活时间
	sqlDB.SetConnMaxIdleTime(10 * time.Minute) // 空闲连接最大存活时间

	DB = db
	log.Println("数据库连接成功 (MaxOpen=50, MaxIdle=10)")
	return nil
}
