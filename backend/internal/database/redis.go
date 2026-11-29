package database

import (
	"context"
	"fmt"
	"log"

	"scheduling-saas/internal/config"

	"github.com/redis/go-redis/v9"
)

var Redis *redis.Client

func InitRedis(cfg *config.RedisConfig) error {
	rdb := redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     100, // 连接池大小（Lua 脚本极快，多连接减少排队）
		MinIdleConns: 10,  // 最小空闲连接
		MaxRetries:   2,   // 失败重试次数
	})

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return fmt.Errorf("Redis 连接失败: %w", err)
	}

	Redis = rdb
	log.Println("Redis 连接成功:", cfg.Addr, "(PoolSize=20, MinIdle=5)")
	return nil
}
