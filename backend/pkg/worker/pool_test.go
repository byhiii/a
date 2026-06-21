package worker

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestPoolSubmit(t *testing.T) {
	pool := NewPool(2, 50)

	var counter atomic.Int64
	for i := 0; i < 20; i++ {
		pool.Submit(func() {
			counter.Add(1)
		})
	}

	pool.Shutdown()

	if counter.Load() != 20 {
		t.Errorf("期望 20 个任务全部完成，实际完成 %d", counter.Load())
	}
}

func TestPoolQueueFull(t *testing.T) {
	pool := NewPool(1, 5)

	done := make(chan struct{})
	// worker 阻塞等待
	pool.Submit(func() {
		<-done
	})

	// 填满队列
	for i := 0; i < 5; i++ {
		pool.Submit(func() {})
	}

	// 队列满时 Submit 不应阻塞（select default 分支）
	pool.Submit(func() {})
	close(done)
	pool.Shutdown()
}

func TestPoolPanicRecover(t *testing.T) {
	pool := NewPool(1, 10)

	pool.Submit(func() {
		panic("模拟 panic")
	})

	// panic 后 worker 应该恢复，还能继续工作
	var counter atomic.Int64
	pool.Submit(func() {
		counter.Add(1)
	})

	pool.Shutdown()
	if counter.Load() != 1 {
		t.Errorf("panic 恢复后 worker 未能正常工作")
	}
}

func TestPoolConcurrent(t *testing.T) {
	pool := NewPool(4, 100)

	total := 100
	var counter atomic.Int64
	for i := 0; i < total; i++ {
		pool.Submit(func() {
			time.Sleep(time.Millisecond)
			counter.Add(1)
		})
	}

	pool.Shutdown()
	if counter.Load() != int64(total) {
		t.Errorf("期望 %d, 实际 %d", total, counter.Load())
	}
}
