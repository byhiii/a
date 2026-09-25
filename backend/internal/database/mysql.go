package database

import (
	"fmt"
	"log"
	"time"

	"scheduling-saas/internal/config"
	"scheduling-saas/internal/model"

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
		Logger: logger.Default.LogMode(logger.Warn), // 只打印慢查询与错误，避免开发时被 SQL 刷屏
	})
	if err != nil {
		return fmt.Errorf("连接数据库失败: %w", err)
	}

	// 自动建表（只增不减列，不会删除已有列）
	if err := db.AutoMigrate(models...); err != nil {
		return fmt.Errorf("自动建表失败: %w", err)
	}

	// 时段唯一约束迁移：把 (tenant_id, book_date, book_time) 上的唯一索引
	// 换成可空的 active_slot_key。不改的话取消预约会永久占死该时段。
	if err := migrateSlotConstraint(db); err != nil {
		return fmt.Errorf("时段约束迁移失败: %w", err)
	}

	// 连接池配置。
	// MaxOpen 从 500 下调到 100：单个服务实例占 500 条连接很容易打满
	// MySQL 默认 max_connections(151)，多实例部署时必然连接耗尽。
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("获取底层连接池失败: %w", err)
	}
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetMaxIdleConns(20)
	sqlDB.SetConnMaxLifetime(time.Hour)
	sqlDB.SetConnMaxIdleTime(10 * time.Minute)

	DB = db
	log.Printf("数据库连接成功 (MaxOpen=100, MaxIdle=20)")
	return nil
}

// migrateSlotConstraint 把时段唯一约束迁移为基于 active_slot_key 的可空唯一索引。
//
// 背景：原实现唯一索引直接建在 (tenant_id, book_date, book_time) 上，
// 而取消预约只改 status、行仍在表里，唯一约束一直被占用，
// 任何新预约插入都会冲突 —— 取消功能等于把时段永久封死。
//
// 迁移步骤（幂等，可重复执行）：
//  1. 确保 active_slot_key 列存在（AutoMigrate 通常会加，这里兜底）
//  2. 为存量活跃预约回填占位键
//  3. 删除旧的 uk_slot 索引
//  4. 建立 uk_active_slot 唯一索引
func migrateSlotConstraint(db *gorm.DB) error {
	m := db.Migrator()

	if !m.HasColumn(&model.Booking{}, "active_slot_key") {
		if err := m.AddColumn(&model.Booking{}, "ActiveSlotKey"); err != nil {
			return fmt.Errorf("添加 active_slot_key 列失败: %w", err)
		}
		log.Println("[MIGRATE] 已添加 active_slot_key 列")
	}

	// 回填存量活跃预约的占位键（仅回填仍为空的，避免覆盖已有值）
	res := db.Exec(`
		UPDATE bookings
		SET active_slot_key = CONCAT(tenant_id, ':', book_date, ':', book_time)
		WHERE active_slot_key IS NULL
		  AND status IN ('pending', 'confirmed')
		  AND deleted_at IS NULL`)
	if res.Error != nil {
		return fmt.Errorf("回填 active_slot_key 失败: %w", res.Error)
	}
	if res.RowsAffected > 0 {
		log.Printf("[MIGRATE] 已回填 %d 条活跃预约的时段占位键", res.RowsAffected)
	}

	if m.HasIndex(&model.Booking{}, "uk_slot") {
		if err := m.DropIndex(&model.Booking{}, "uk_slot"); err != nil {
			return fmt.Errorf("删除旧索引 uk_slot 失败: %w", err)
		}
		log.Println("[MIGRATE] 已删除旧唯一索引 uk_slot")
	}

	if !m.HasIndex(&model.Booking{}, "uk_active_slot") {
		if err := m.CreateIndex(&model.Booking{}, "uk_active_slot"); err != nil {
			return fmt.Errorf("创建 uk_active_slot 唯一索引失败: %w", err)
		}
		log.Println("[MIGRATE] 已创建唯一索引 uk_active_slot（允许 NULL，取消后释放时段）")
	}

	return nil
}

// Health 探测数据库连通性，供 /healthz 使用
func Health() error {
	if DB == nil {
		return fmt.Errorf("数据库未初始化")
	}
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}
