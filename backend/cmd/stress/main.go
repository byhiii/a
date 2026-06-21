package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"

	"scheduling-saas/pkg/metrics"
)

const serverURL = "http://localhost:8080"

var httpClient = &http.Client{
	Timeout: 60 * time.Second,
	Transport: &http.Transport{
		DialContext: (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		MaxIdleConns: 500, MaxIdleConnsPerHost: 500, MaxConnsPerHost: 500,
	},
}

// mode 定义
const (
	modeSame   = "same"   // 全部抢同一时段（测超卖）
	modeRandom = "random" // 每人随机时段（测吞吐）
	modeClean  = "clean"  // 清理测试数据
	modeStep   = "step"   // 阶梯压测
)

func main() {
	slug, concurrency, parallel, mode := parseArgs()

	switch mode {
	case modeClean:
		cleanTestData()
		return
	case modeStep:
		runStepStress(slug)
		return
	}

	runOnce(slug, mode, concurrency, parallel, 0, nil)
}

// ==================== 单次压测 ====================

func runOnce(slug, mode string, concurrency, parallel, stepIdx int, report *[]metrics.Stats) {
	col := metrics.NewCollector()

	// 获取服务 ID
	svc := getService(slug)
	if svc == nil {
		return
	}

	bookDate := time.Now().AddDate(0, 0, 7).Format("2006-01-02")
	fixedTime := fmt.Sprintf("%02d:%02d", 8+rand.Intn(12), 0)

	if mode == modeSame {
		fmt.Printf("\n─── [阶段%d] %d 并发 | 全部抢同一时段 %s %s ───\n", stepIdx+1, concurrency, bookDate, fixedTime)
	} else {
		fmt.Printf("\n─── %d 并发 | 每人随机时段 ───\n", concurrency)
	}

	sem := make(chan struct{}, parallel)
	var wg sync.WaitGroup
	start := time.Now()

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		sem <- struct{}{}
		go func(id int) {
			defer func() { <-sem }()
			defer wg.Done()
			bt, tt := bookDate, fixedTime
			if mode == modeRandom {
				bt = time.Now().AddDate(0, 0, rand.Intn(14)).Format("2006-01-02")
				tt = fmt.Sprintf("%02d:%02d", 8+rand.Intn(12), rand.Intn(60))
			}
			bookSlot(col, slug, bt, tt, id, svc.ID)
		}(i)
	}
	wg.Wait()
	elapsed := time.Since(start)

	col.TotalTime.Store(int64(elapsed))
	s := col.Snapshot(concurrency)
	s.TotalTime = elapsed

	// 计算 QPS 和内存
	s.QPS = float64(concurrency) / elapsed.Seconds()
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	s.MemMB = float64(mem.Alloc) / 1024 / 1024

	// 输出报告
	printReport(s, mode)

	// 保存报告
	if report != nil {
		*report = append(*report, s)
	}

	// 清理本次测试数据
	if s.Success > 0 {
		fmt.Printf("   🧹 清理 %d 条测试数据\n", s.Success)
		cleanOnce()
	}
}

func bookSlot(col *metrics.Collector, slug, bookDate, bookTime string, id, serviceID int) {
	t0 := time.Now()
	defer func() {
		col.AddLatency(time.Since(t0))
	}()

	payload := map[string]any{
		"service_item_id": serviceID,
		"customer_name":   fmt.Sprintf("压测%d", id),
		"customer_phone":  fmt.Sprintf("138%08d", id),
		"customer_email":  fmt.Sprintf("stress%d@test.com", id),
		"book_date":       bookDate,
		"book_time":       bookTime,
	}
	body, _ := json.Marshal(payload)

	resp, err := httpClient.Post(
		fmt.Sprintf("%s/api/v1/book/%s/booking", serverURL, slug),
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		col.Errors.Add(1)
		return
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case 201:
		col.Success.Add(1)
	case 429:
		col.RateLimited.Add(1)
	default:
		col.Rejected.Add(1)
	}
}

// ==================== 阶梯压测 ====================

var stepLevels = []int{1000, 3000, 5000, 8000}

func runStepStress(slug string) {
	fmt.Println("\n══════════ 阶梯压测 ══════════")
	fmt.Printf("目标: %s\n", slug)
	fmt.Printf("阶梯: %v\n", stepLevels)
	fmt.Println("每阶段结束后自动清理数据，继续下一阶段")

	allReports := make([]metrics.Stats, 0, len(stepLevels))

	for i, c := range stepLevels {
		// 每阶段前清 Redis 锁（前一轮留下的）
		cleanRedisLocks()
		runOnce(slug, modeSame, c, 500, i, &allReports)
	}

	// 输出汇总
	fmt.Println("\n\n══════════ 阶梯压测汇总 ══════════")
	fmt.Printf("%-12s %-10s %-12s %-12s %-12s %-12s %-12s\n",
		"并发数", "QPS", "成功", "Redis拒", "限流", "P50(ms)", "P99(ms)")
	for _, r := range allReports {
		fmt.Printf("%-12d %-10.0f %-12d %-12d %-12d %-12d %-12d\n",
			r.Concurrency, r.QPS, r.Success, r.Rejected, r.RateLimited,
			r.P50RT.Milliseconds(), r.P99RT.Milliseconds())
	}

	// 保存 JSON 报告到文件
	saveReport(slug, allReports)
}

// ==================== 报告输出 ====================

func printReport(s metrics.Stats, mode string) {
	fmt.Println("─────── 结果 ───────")
	fmt.Printf("请求:           %d\n", s.Concurrency)
	fmt.Printf("耗时:           %v\n", s.TotalTime)
	fmt.Printf("QPS:            %.0f req/s\n", s.QPS)
	fmt.Printf("✅ 成功:         %d\n", s.Success)
	fmt.Printf("❌ Redis 拦截:   %d\n", s.Rejected)
	fmt.Printf("🚫 限流:         %d\n", s.RateLimited)
	fmt.Printf("⚠️  错误:        %d\n", s.Errors)
	fmt.Printf("平均 RT:        %v\n", s.AvgRT)
	fmt.Printf("P50 RT:         %v\n", s.P50RT)
	fmt.Printf("P99 RT:         %v\n", s.P99RT)
	fmt.Printf("堆内存:         %.1f MB\n", s.MemMB)

	if mode == modeSame {
		if s.Success == 1 {
			fmt.Println("\n✅ 零超卖！")
		} else if s.Success > 1 {
			fmt.Printf("\n❌ 超卖！%d 人成功\n", s.Success)
		} else {
			fmt.Println("\n⚠️  无成功请求（可能是 Redis 有旧锁）")
		}
	}
}

func saveReport(slug string, reports []metrics.Stats) {
	report := struct {
		Time   string           `json:"time"`
		Slug   string           `json:"slug"`
		Steps  []metrics.Stats  `json:"steps"`
	}{
		Time:  time.Now().Format("2006-01-02 15:04:05"),
		Slug:  slug,
		Steps: reports,
	}

	data, _ := json.MarshalIndent(report, "", "  ")
	filename := fmt.Sprintf("stress-report-%s-%s.json", slug, time.Now().Format("2006-01-02_150405"))
	path := filepath.Join(".", filename)
	os.WriteFile(path, data, 0644)
	fmt.Printf("\n📄 报告已保存: %s\n", path)
}

// ==================== 清理 ====================

func cleanTestData() {
	fmt.Println("🧹 清理所有压测数据...")
	cleanMySQL()
	cleanRedisLocks()
}

func cleanOnce() {
	cleanMySQL()
}

func cleanMySQL() {
	sql := "DELETE FROM scheduling_saas.bookings WHERE customer_name LIKE '压测%'"
	out, err := exec.Command("mysql", "-h", "127.0.0.1", "-u", "root", "-p123456", "-e", sql).CombinedOutput()
	if err != nil {
		fmt.Printf("   ⚠️  MySQL 清理失败: %v\n", err)
	} else {
		_ = out
	}
}

func cleanRedisLocks() {
	out, err := exec.Command("redis-cli", "-h", "127.0.0.1", "-p", "6379", "EVAL",
		"local k=redis.call('keys','slot:*'); for i=1,#k do redis.call('del',k[i]) end", "0").CombinedOutput()
	if err != nil {
		_ = out
	}
}

// ==================== 工具 ====================

type testService struct{ ID int }

func getService(slug string) *testService {
	resp, err := httpClient.Get(fmt.Sprintf("%s/api/v1/book/%s", serverURL, slug))
	if err != nil {
		fmt.Printf("❌ 无法连接服务器: %v\n", err)
		return nil
	}
	defer resp.Body.Close()
	var data struct {
		Data struct {
			Services []struct{ ID int `json:"id"` } `json:"services"`
		} `json:"data"`
	}
	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &data)
	if len(data.Data.Services) == 0 {
		fmt.Println("❌ 未找到服务")
		return nil
	}
	return &testService{ID: data.Data.Services[0].ID}
}

func parseArgs() (slug string, concurrency, parallel int, mode string) {
	slug = "dentist"
	concurrency = 500
	parallel = 500
	mode = modeSame

	for _, arg := range os.Args[1:] {
		switch arg {
		case modeSame, modeRandom, modeClean, modeStep:
			mode = arg
		default:
			if n, err := strconv.Atoi(arg); err == nil {
				if concurrency == 500 {
					concurrency = n
				} else {
					parallel = n
				}
			} else if slug == "dentist" {
				slug = arg
			}
		}
	}
	if parallel > 500 { parallel = 500 }
	return
}
