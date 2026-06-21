package lock

import (
	"context"
	"fmt"
	"time"

	"scheduling-saas/internal/database"
)

// slotKey 时段在 Redis 中的 key 格式：slot:{tenant_id}:{date}:{time}
func slotKey(tenantID uint, date, timeSlot string) string {
	return fmt.Sprintf("slot:%d:%s:%s", tenantID, date, timeSlot)
}

// 原子占槽 Lua 脚本
// KEYS[1] = slot key
// ARGV[1] = booking_id, ARGV[2] = TTL seconds
// 返回 1=抢占成功, 0=已被占用
const luaAcquireSlot = `
local key = KEYS[1]
local current = redis.call('GET', key)
if current then
  return 0
end
redis.call('SET', key, ARGV[1], 'EX', ARGV[2])
return 1
`

// AcquireSlot 原子抢占时段（Redis Lua）
// tenantID: 租户ID, date: "2026-06-20", timeSlot: "09:00", bookingID: 预约ID, ttlSeconds: 锁定时长
func AcquireSlot(tenantID uint, date, timeSlot string, bookingID uint, ttlSeconds int) (bool, error) {
	key := slotKey(tenantID, date, timeSlot)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	result, err := database.Redis.Eval(ctx, luaAcquireSlot, []string{key}, bookingID, ttlSeconds).Int()
	if err != nil {
		return false, fmt.Errorf("Redis Lua 执行失败: %w", err)
	}
	return result == 1, nil
}

// ReleaseSlot 释放时段（预约取消或 MySQL 写入完成后改为永久）
func ReleaseSlot(tenantID uint, date, timeSlot string) error {
	key := slotKey(tenantID, date, timeSlot)
	ctx := context.Background()
	return database.Redis.Del(ctx, key).Err()
}

// ConfirmSlot 确认时段（MySQL 写入成功后，延长 TTL 到 24h 防止被清理）
func ConfirmSlot(tenantID uint, date, timeSlot string, bookingID uint) error {
	key := slotKey(tenantID, date, timeSlot)
	ctx := context.Background()
	return database.Redis.Set(ctx, key, bookingID, 24*time.Hour).Err()
}
