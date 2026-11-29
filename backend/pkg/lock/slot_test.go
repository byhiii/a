package lock

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"scheduling-saas/internal/database"
)

// 测试用固定租户，和业务数据隔离；每个用例结束清掉自己写过的 key。
const testTenant uint = 99001

// setupRedis 把 database.Redis 指向测试用 Redis。
//
// 本项目没有依赖注入容器，Redis 客户端是包级变量，所以测试直接替换它。
// 默认连 127.0.0.1:6379 的 db15，避免影响本地业务数据；可用 TEST_REDIS_ADDR 覆盖。
// Redis 不可达时 skip，保证没有 Redis 的环境也能跑 go test ./...。
func setupRedis(t *testing.T) *redis.Client {
	t.Helper()

	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:6379"
	}
	rdb := redis.NewClient(&redis.Options{
		Addr:        addr,
		DB:          15,
		MaxRetries:  0,
		DialTimeout: 500 * time.Millisecond,
	})

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		_ = rdb.Close()
		t.Skipf("Redis 不可用，跳过时段锁集成测试（TEST_REDIS_ADDR=%s）: %v", addr, err)
	}

	prev := database.Redis
	database.Redis = rdb
	clearTestKeys(t, rdb)
	t.Cleanup(func() {
		clearTestKeys(t, rdb)
		database.Redis = prev
		_ = rdb.Close()
	})
	return rdb
}

func clearTestKeys(t *testing.T, rdb *redis.Client) {
	t.Helper()
	ctx := context.Background()
	pattern := fmt.Sprintf("slot:%d:*", testTenant)
	keys, err := rdb.Keys(ctx, pattern).Result()
	if err != nil || len(keys) == 0 {
		return
	}
	rdb.Del(ctx, keys...)
}

// TestAcquireSlot_ConcurrentOnlyOneWins 验证并发抢占同一时段只有一人成功。
// 这是"防超卖"的最小单元证明：Lua 的 EXISTS+SET 在单线程 Redis 内原子完成。
func TestAcquireSlot_ConcurrentOnlyOneWins(t *testing.T) {
	rdb := setupRedis(t)

	const n = 100
	var wg sync.WaitGroup
	var wins int64
	start := make(chan struct{})

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start // 同时起跑，压缩竞态窗口
			ok, err := AcquireSlot(testTenant, "2026-12-01", "10:00", fmt.Sprintf("t-%d", i), 30)
			if err != nil {
				t.Errorf("AcquireSlot 出错: %v", err)
				return
			}
			if ok {
				atomic.AddInt64(&wins, 1)
			}
		}(i)
	}
	close(start)
	wg.Wait()

	if wins != 1 {
		t.Fatalf("并发 %d 次抢占应只有 1 次成功，实际 %d 次", n, wins)
	}

	// 库里应该恰好一个持有者
	ctx := context.Background()
	holder, err := rdb.Get(ctx, slotKey(testTenant, "2026-12-01", "10:00")).Result()
	if err != nil {
		t.Fatalf("读取时段锁失败: %v", err)
	}
	if holder == "" {
		t.Fatal("抢占成功后锁值不应为空")
	}
	t.Logf("唯一持有者: %s", holder)
}

// TestReleaseSlot_TokenMismatchKeepsLock 验证释放时校验持有者：
// 用别人的 token 释放不会删掉锁。原实现无条件 DEL，会把新持有者的锁删掉。
func TestReleaseSlot_TokenMismatchKeepsLock(t *testing.T) {
	rdb := setupRedis(t)
	ctx := context.Background()
	date, slot := "2026-12-02", "11:00"

	ok, err := AcquireSlot(testTenant, date, slot, "owner-token", 30)
	if err != nil || !ok {
		t.Fatalf("初始抢占失败: ok=%v err=%v", ok, err)
	}

	released, err := ReleaseSlot(testTenant, date, slot, "stranger-token")
	if err != nil {
		t.Fatalf("ReleaseSlot 出错: %v", err)
	}
	if released {
		t.Fatal("持有者不匹配时不应报告释放成功")
	}

	holder, err := rdb.Get(ctx, slotKey(testTenant, date, slot)).Result()
	if err != nil {
		t.Fatalf("锁已被误删: %v", err)
	}
	if holder != "owner-token" {
		t.Fatalf("锁值被改动: 期望 owner-token，实际 %s", holder)
	}

	// 真正的持有者释放应成功
	released, err = ReleaseSlot(testTenant, date, slot, "owner-token")
	if err != nil || !released {
		t.Fatalf("持有者释放失败: released=%v err=%v", released, err)
	}
	if _, err := rdb.Get(ctx, slotKey(testTenant, date, slot)).Result(); !errors.Is(err, redis.Nil) {
		t.Fatalf("释放后 key 应不存在，实际 err=%v", err)
	}
}

// TestConfirmSlot_RejectsStaleToken 验证确认阶段校验持有者：
// 临时 token 过期后时段被别人占走，旧流程的无条件 SET 会把别人的锁覆盖成自己，
// 导致同一时段出现两条有效预约。这里直接构造"锁已被他人持有"的状态。
func TestConfirmSlot_RejectsStaleToken(t *testing.T) {
	rdb := setupRedis(t)
	ctx := context.Background()
	date, slot := "2026-12-03", "14:00"
	key := slotKey(testTenant, date, slot)

	if _, err := AcquireSlot(testTenant, date, slot, "stale-token", 30); err != nil {
		t.Fatalf("初始抢占失败: %v", err)
	}
	// 模拟锁过期后被另一个流程占走
	if err := rdb.Set(ctx, key, "someone-else", 30*time.Second).Err(); err != nil {
		t.Fatal(err)
	}

	confirmed, err := ConfirmSlot(testTenant, date, slot, "stale-token", 42, 600)
	if err != nil {
		t.Fatalf("ConfirmSlot 出错: %v", err)
	}
	if confirmed {
		t.Fatal("锁已属于他人时不应确认成功")
	}

	holder, err := rdb.Get(ctx, key).Result()
	if err != nil {
		t.Fatalf("读取锁失败: %v", err)
	}
	if holder != "someone-else" {
		t.Fatalf("他人的锁被覆盖了: 期望 someone-else，实际 %s", holder)
	}
}

// TestConfirmSlot_Success 验证确认成功后锁值换成正式预约 ID，且 TTL 被延长。
func TestConfirmSlot_Success(t *testing.T) {
	rdb := setupRedis(t)
	ctx := context.Background()
	date, slot := "2026-12-04", "15:00"
	key := slotKey(testTenant, date, slot)

	if _, err := AcquireSlot(testTenant, date, slot, "temp-token", 30); err != nil {
		t.Fatalf("初始抢占失败: %v", err)
	}

	confirmed, err := ConfirmSlot(testTenant, date, slot, "temp-token", 777, 600)
	if err != nil || !confirmed {
		t.Fatalf("确认失败: confirmed=%v err=%v", confirmed, err)
	}

	holder, err := rdb.Get(ctx, key).Result()
	if err != nil {
		t.Fatalf("读取锁失败: %v", err)
	}
	if holder != "777" {
		t.Fatalf("锁值应为正式预约 ID 777，实际 %s", holder)
	}

	ttl, err := rdb.TTL(ctx, key).Result()
	if err != nil {
		t.Fatalf("读取 TTL 失败: %v", err)
	}
	if ttl <= 0 || ttl > 600*time.Second {
		t.Fatalf("TTL 应被延长到 600s 以内，实际 %v", ttl)
	}
}

// TestSlotHeldBy 验证取消预约前的归属判断：key 不存在不算错误。
func TestSlotHeldBy(t *testing.T) {
	setupRedis(t)
	date, slot := "2026-12-05", "16:00"

	held, err := SlotHeldBy(testTenant, date, slot, 1)
	if err != nil {
		t.Fatalf("key 不存在时不应报错: %v", err)
	}
	if held {
		t.Fatal("未占用的时段不应报告被持有")
	}

	if _, err := AcquireSlot(testTenant, date, slot, "tmp", 30); err != nil {
		t.Fatal(err)
	}
	if _, err := ConfirmSlot(testTenant, date, slot, "tmp", 123, 600); err != nil {
		t.Fatal(err)
	}

	held, err = SlotHeldBy(testTenant, date, slot, 123)
	if err != nil || !held {
		t.Fatalf("应由预约 123 持有: held=%v err=%v", held, err)
	}
	held, err = SlotHeldBy(testTenant, date, slot, 456)
	if err != nil || held {
		t.Fatalf("预约 456 不应被判定为持有者: held=%v err=%v", held, err)
	}
}

// TestAcquireSlot_RedisUnavailable 验证 Redis 挂掉时返回 ErrLockUnavailable，
// 让调用方能降级到 MySQL 唯一索引兜底，而不是把"锁服务不可用"当成"时段被占用"。
func TestAcquireSlot_RedisUnavailable(t *testing.T) {
	setupRedis(t) // 先确认环境里 Redis 正常，保证 skip 语义一致

	dead := redis.NewClient(&redis.Options{
		Addr:        "127.0.0.1:1", // 必然拒绝连接
		DialTimeout: 300 * time.Millisecond,
		MaxRetries:  -1,
	})
	prev := database.Redis
	database.Redis = dead
	t.Cleanup(func() {
		_ = dead.Close()
		database.Redis = prev
	})

	ok, err := AcquireSlot(testTenant, "2026-12-06", "17:00", "token", 30)
	if ok {
		t.Fatal("Redis 不可用时不应抢占成功")
	}
	if !errors.Is(err, ErrLockUnavailable) {
		t.Fatalf("应返回 ErrLockUnavailable，实际 %v", err)
	}
}
