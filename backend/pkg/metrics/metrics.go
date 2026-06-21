package metrics

import (
	"sync"
	"sync/atomic"
	"time"
)

// Stats 压测阶段统计
type Stats struct {
	Concurrency   int           `json:"concurrency"`
	Success       int64         `json:"success"`
	Rejected      int64         `json:"rejected"`
	RateLimited   int64         `json:"rate_limited"`
	Errors        int64         `json:"errors"`
	TotalTime     time.Duration `json:"total_time"`
	QPS           float64       `json:"qps"`
	AvgRT         time.Duration `json:"avg_rt"`
	P50RT         time.Duration `json:"p50_rt"`
	P99RT         time.Duration `json:"p99_rt"`
	MemMB         float64       `json:"mem_mb"`
}

// Collector 线程安全的指标收集器
type Collector struct {
	Success     atomic.Int64
	Rejected    atomic.Int64
	RateLimited atomic.Int64
	Errors      atomic.Int64
	TotalTime   atomic.Int64 // nanoseconds
	latencies   []time.Duration
	mu          sync.Mutex
}

func NewCollector() *Collector {
	return &Collector{latencies: make([]time.Duration, 0, 10000)}
}

func (c *Collector) AddLatency(d time.Duration) {
	c.mu.Lock()
	c.latencies = append(c.latencies, d)
	c.mu.Unlock()
}

func (c *Collector) Latencies() []time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	r := make([]time.Duration, len(c.latencies))
	copy(r, c.latencies)
	return r
}

func (c *Collector) Reset() {
	c.Success.Store(0)
	c.Rejected.Store(0)
	c.RateLimited.Store(0)
	c.Errors.Store(0)
	c.mu.Lock()
	c.latencies = c.latencies[:0]
	c.mu.Unlock()
}

func (c *Collector) Snapshot(concurrency int) Stats {
	latencies := c.Latencies()
	n := len(latencies)
	var avgRT time.Duration
	var p50, p99 time.Duration

	if n > 0 {
		// 排序
		sorted := make([]time.Duration, n)
		copy(sorted, latencies)
		// 偷懒用插入排序，反正 n 不大
		for i := 0; i < n; i++ {
			for j := i; j > 0 && sorted[j] < sorted[j-1]; j-- {
				sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
			}
		}
		p50 = sorted[n*50/100]
		p99 = sorted[n*99/100]
		var sum time.Duration
		for _, l := range sorted {
			sum += l
		}
		avgRT = sum / time.Duration(n)
	}

	return Stats{
		Concurrency: concurrency,
		Success:     c.Success.Load(),
		Rejected:    c.Rejected.Load(),
		RateLimited: c.RateLimited.Load(),
		Errors:      c.Errors.Load(),
		AvgRT:       avgRT,
		P50RT:       p50,
		P99RT:       p99,
		TotalTime:   time.Duration(c.TotalTime.Load()),
	}
}
