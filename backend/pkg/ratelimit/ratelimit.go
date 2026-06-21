package ratelimit

import (
	"context"
	"fmt"
	"time"

	"scheduling-saas/internal/database"
)

// 令牌桶 Lua 脚本
// KEYS[1] = 令牌桶 key
// ARGV[1] = 容量, ARGV[2] = 填充速率(每秒), ARGV[3] = 当前时间戳(秒)
// 返回: 剩余令牌数 (>=0 表示通过)
const luaTokenBucket = `
local key      = KEYS[1]
local capacity = tonumber(ARGV[1])
local rate     = tonumber(ARGV[2])
local now      = tonumber(ARGV[3])

-- 读取当前状态
local lastRefill = tonumber(redis.call('HGET', key, 'last_refill')) or now
local tokens     = tonumber(redis.call('HGET', key, 'tokens')) or capacity

-- 计算应补充的令牌
local elapsed = math.max(0, now - lastRefill)
local refill  = math.floor(elapsed * rate)
tokens = math.min(capacity, tokens + refill)

if tokens < 1 then
  redis.call('HSET', key, 'last_refill', now, 'tokens', tokens)
  redis.call('EXPIRE', key, 60)
  return -1  -- 拒绝
end

tokens = tokens - 1
redis.call('HSET', key, 'last_refill', now, 'tokens', tokens)
redis.call('EXPIRE', key, 60)
return tokens
`

// Allow 令牌桶限流：返回 true=放行, false=拒绝
// keyPrefix: 限流标识前缀, identity: 限流身份（如 "t1"=租户ID, "192.168.1.1"=IP）
// capacity: 桶容量（突发峰值）, rate: 每秒填充令牌数
func Allow(keyPrefix, identity string, capacity, rate int) (bool, error) {
	key := fmt.Sprintf("%s:%s", keyPrefix, identity)
	now := time.Now().Unix()

	result, err := database.Redis.Eval(context.Background(), luaTokenBucket,
		[]string{key}, capacity, rate, now).Int()
	if err != nil {
		return false, fmt.Errorf("限流检查失败: %w", err)
	}
	return result >= 0, nil
}
