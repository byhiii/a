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

// Submit 提交任务（非阻塞，队列满则丢弃并记日志）
func (p *Pool) Submit(task Task) {
	select {
	case p.queue <- task:
	default:
		log.Printf("[WorkerPool] 队列已满，丢弃任务")
	}
}

// Shutdown 优雅关闭：等待队列中所有任务完成
func (p *Pool) Shutdown() {
	close(p.queue)
	p.wg.Wait()
	log.Println("[WorkerPool] 所有 worker 已停止")
}
