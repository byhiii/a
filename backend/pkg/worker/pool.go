package worker

import (
	"log"
	"sync"
)

// Task 异步任务
type Task func()

// Pool goroutine 工作池（限制并发数，避免 goroutine 爆炸）
type Pool struct {
	queue chan Task
	wg    sync.WaitGroup
}

var DefaultPool *Pool

// NewPool size: worker 数量, queueSize: 队列缓冲
func NewPool(size, queueSize int) *Pool {
	p := &Pool{queue: make(chan Task, queueSize)}
	for i := 0; i < size; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
	log.Printf("[WorkerPool] 启动 %d 个 worker，队列容量 %d", size, queueSize)
	return p
}

func (p *Pool) worker(id int) {
	defer p.wg.Done()
	for task := range p.queue {
		func() {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("[WorkerPool] worker %d panic: %v", id, r)
				}
			}()
			task()
		}()
	}
}

// Submit 提交任务。
//
// 返回 false 表示队列已满、任务未被接收。原实现无返回值且只是打日志，
// 于是"提交失败"对调用方完全不可见 —— 预约下单成功但通知事件丢失这类问题
// 会静默发生。调用方现在必须显式处理 false（例如降级为同步执行）。
func (p *Pool) Submit(task Task) bool {
	select {
	case p.queue <- task:
		return true
	default:
		log.Printf("[WorkerPool] 队列已满，任务未入队")
		return false
	}
}

// QueueLen 当前排队中的任务数，供监控与压测观测背压
func (p *Pool) QueueLen() int {
	return len(p.queue)
}

// Shutdown 优雅关闭：等待队列中所有任务完成
func (p *Pool) Shutdown() {
	close(p.queue)
	p.wg.Wait()
	log.Println("[WorkerPool] 所有 worker 已停止")
}
