package lock

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"scheduling-saas/internal/database"
)

// ErrLockUnavailable 表示 Redis 不可用。
//
// 调用方必须能区分"时段被抢占了"和"锁服务挂了"：
// 原实现把两者都归到 err != nil，而调用方在 err != nil 时仍然继续写库，
// 等于 Redis 一抖动防超卖就完全失效。
var ErrLockUnavailable = errors.New("Redis 时段锁不可用")

// slotKey 时段在 Redis 中的 key 格式：slot:{tenant_id}:{date}:{time}
func slotKey(tenantID uint, date, timeSlot string) string {
	return fmt.Sprintf("slot:%d:%s:%s", tenantID, date, timeSlot)
}

// SlotToken 生成时段持有者标识。
//
// 占槽时还不知道预约 ID（MySQL 主键要写入后才有），因此先用"前缀 + 纳秒时间戳"
// 作为临时持有者标识，确认阶段再换成正式预约 ID。
// 释放时必须携带同一个 token，否则会误删他人的时段锁。
func SlotToken(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

// luaAcquireSlot 原子占槽
// KEYS[1] = slot key, ARGV[1] = token, ARGV[2] = TTL 秒
// 返回: 1=抢占成功, 0=已被占用
const luaAcquireSlot = `
local key = KEYS[1]
if redis.call('EXISTS', key) == 1 then
  return 0
end
redis.call('SET', key, ARGV[1], 'EX', ARGV[2])
return 1
`

// luaReleaseSlot 原子释放：仅当持有者匹配时才删除。
//
// 原实现直接 DEL：任何一次取消都会无条件删掉该时段的锁。
// 若此刻锁已属于另一个预约（前一个预约取消后时段被重新占用），
// 就会把别人的锁删掉，防超卖随之失效。
// KEYS[1] = slot key, ARGV[1] = token
// 返回: 1=已释放, 0=持有者不匹配
const luaReleaseSlot = `
local key = KEYS[1]
local token = ARGV[1]
local current = redis.call('GET', key)
if not current then
  return 0
end
if current == token then
  return redis.call('DEL', key)
end
return 0
`

// luaConfirmSlot 原子确认：仅当持有者仍是自己时，才把 token 换成正式预约 ID 并延长 TTL
// KEYS[1] = slot key, ARGV[1] = 临时 token, ARGV[2] = 预约 ID, ARGV[3] = TTL 秒
// 返回: 1=确认成功, 0=持有者不匹配
const luaConfirmSlot = `
local key = KEYS[1]
local token = ARGV[1]
local current = redis.call('GET', key)
if not current then
  return 0
end
if current ~= token then
  return 0
end
redis.call('SET', key, ARGV[2], 'EX', ARGV[3])
return 1
`

// AcquireSlot 原子抢占时段。
// 返回 (true, nil) 抢占成功；(false, nil) 时段已被占用；
// (false, ErrLockUnavailable) Redis 不可用，由调用方决定是否降级。
func AcquireSlot(tenantID uint, date, timeSlot, token string, ttlSeconds int) (bool, error) {
	key := slotKey(tenantID, date, timeSlot)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	result, err := database.Redis.Eval(ctx, luaAcquireSlot, []string{key}, token, ttlSeconds).Int()
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrLockUnavailable, err)
	}
	return result == 1, nil
}

// ReleaseSlot 释放时段锁，仅当 token 匹配时才删除。
// 返回 true 表示确实释放了自己持有的锁；false 表示锁已不属于该 token
// （已过期或被他人占用），此时不做任何事，避免误删他人锁。
func ReleaseSlot(tenantID uint, date, timeSlot, token string) (bool, error) {
	key := slotKey(tenantID, date, timeSlot)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	result, err := database.Redis.Eval(ctx, luaReleaseSlot, []string{key}, token).Int()
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrLockUnavailable, err)
	}
	return result == 1, nil
}

// ConfirmSlot 确认时段：把临时 token 换成正式预约 ID，并延长 TTL。
//
// 用 Lua 而非无条件 SET：若临时锁已过期且时段被他人抢占，
// 无条件 SET 会覆盖别人的锁，导致同一时段出现两条有效预约。
// 返回 true 表示确认成功；false 表示锁已不属于自己（已被抢占或过期）。
func ConfirmSlot(tenantID uint, date, timeSlot, token string, bookingID uint, ttlSeconds int) (bool, error) {
	key := slotKey(tenantID, date, timeSlot)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	result, err := database.Redis.Eval(ctx, luaConfirmSlot,
		[]string{key}, token, bookingID, ttlSeconds).Int()
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrLockUnavailable, err)
	}
	return result == 1, nil
}

// SlotHeldBy 判断该时段的锁是否由指定预约 ID 持有（取消时用于安全释放）
func SlotHeldBy(tenantID uint, date, timeSlot string, bookingID uint) (bool, error) {
	key := slotKey(tenantID, date, timeSlot)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	current, err := database.Redis.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return false, nil // key 不存在 = 未被占用，不是错误
		}
		return false, fmt.Errorf("%w: %v", ErrLockUnavailable, err)
	}
	return current == fmt.Sprintf("%d", bookingID), nil
}
