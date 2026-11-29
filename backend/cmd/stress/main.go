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
	"strings"
	"sync"
	"time"

	"scheduling-saas/internal/config"
	"scheduling-saas/pkg/metrics"
)

// serverURL 压测目标地址。
// 默认 localhost:8080；可通过环境变量 STRESS_URL 覆盖，例如从 WSL 访问
// Windows 上运行的服务时需要填宿主 IP（WSL2 的 localhost 转发对仅监听
// IPv6 的服务不生效）：STRESS_URL=http://172.31.64.1:8080
var serverURL = envOr("STRESS_URL", "http://localhost:8080")

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

var httpClient = &http.Client{
	Timeout: 60 * time.Second,
	Transport: &http.Transport{
		DialContext:  (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		MaxIdleConns: 500, MaxIdleConnsPerHost: 500, MaxConnsPerHost: 500,
	},
}

// mode 定义
const (
	modeSame   = "same"   // 全部抢同一时段（测超卖）
	modeRandom = "random" // 每人随机时段（测吞吐）
	modeClean  = "clean"  // 清理测试数据
	modeStep   = "step"   // 阶梯压测
	modeRate   = "rate"   // 稳态压测：固定时长持续发压，测持续 QPS
)

// 稳态压测默认参数，可由命令行覆盖
var (
	rateWorkers = 20
	rateSeconds = 20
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
	case modeRate:
		runRateStress(slug)
		return
	}

	runOnce(slug, mode, concurrency, parallel, 0, nil)
}

// ==================== 稳态压测（测持续 QPS）====================
//
// 与 runOnce 的区别：runOnce 是"发 N 个请求就结束"，测到的是瞬时爆发能力；
// 本模式在固定时长内由多个 worker 持续发压，测到的是**稳态吞吐**。
//
// 两个关键设计：
//  1. 每个请求使用互不相同的时段，避免撞上时段唯一约束而失败，
//     这样测到的是"写入路径本身"的持续处理能力，而不是冲突率。
//  2. 单独给出**成功写入 QPS**（成功数 ÷ 时长）。原报告的 QPS 是
//     "总请求数 ÷ 耗时"，把限流与失败也计入了吞吐，不能反映真实处理能力。
func runRateStress(slug string) {
	svc := getService(slug)
	if svc == nil {
		return
	}

	// 清掉残留时段锁，避免旧锁把请求全挡掉
	cleanRedisLocks()

	fmt.Printf("\n══════════ 稳态压测 ══════════\n")
	fmt.Printf("商户: %s   worker: %d   持续: %ds\n", slug, rateWorkers, rateSeconds)
	fmt.Println("每个请求使用不同时段，避免相互冲突")

	col := metrics.NewCollector()
	deadline := time.Now().Add(time.Duration(rateSeconds) * time.Second)
	start := time.Now()

	var seq int64
	var mu sync.Mutex

	var wg sync.WaitGroup
	for w := 0; w < rateWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for time.Now().Before(deadline) {
				mu.Lock()
				n := seq
				seq++
				mu.Unlock()

				// 构造唯一时段：基准日 +7 天起，按 n 展开日期与时刻
				dayOffset := 7 + int(n/(12*24))%60 // 最多展开 60 天
				hour := 8 + int(n/12)%12           // 8:00 - 19:00
				minute := int(n%12) * 5            // 0,5,...,55

				date := time.Now().AddDate(0, 0, dayOffset).Format("2006-01-02")
				slot := fmt.Sprintf("%02d:%02d", hour, minute)

				bookSlot(col, slug, date, slot, workerID*100000+int(n), svc.ID)
			}
		}(w)
	}
	wg.Wait()

	elapsed := time.Since(start)
	col.TotalTime.Store(int64(elapsed))
	s := col.Snapshot(0)
	s.TotalTime = elapsed
	s.QPS = float64(s.Success) / elapsed.Seconds() // 成功写入 QPS

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	s.MemMB = float64(mem.Alloc) / 1024 / 1024

	total := s.Success + s.Rejected + s.RateLimited + s.Errors
	fmt.Println("─────── 结果 ───────")
	fmt.Printf("总请求:          %d\n", total)
	fmt.Printf("实际时长:        %v\n", elapsed)
	fmt.Printf("[OK]   成功写入: %d\n", s.Success)
	fmt.Printf("[FAIL] 时段冲突: %d\n", s.Rejected)
	fmt.Printf("[429]  限流拒绝: %d\n", s.RateLimited)
	fmt.Printf("[WARN] 连接错误: %d\n", s.Errors)
	fmt.Println("─────── 吞吐 ───────")
	fmt.Printf("成功写入 QPS:    %.2f 次/秒   ← 真实预订创建速率\n", s.QPS)
	fmt.Printf("总请求吞吐:      %.0f 次/秒   ← 含限流与失败，参考值\n", float64(total)/elapsed.Seconds())
	if s.Success > 0 {
		fmt.Printf("P50 RT:          %v\n", s.P50RT)
		fmt.Printf("P99 RT:          %v\n", s.P99RT)
	}
	fmt.Println("\n注: 公开预约接口固定限流 容量3/每秒1（按 IP），")
	fmt.Println("    成功写入 QPS 上限约为 1.x 次/秒；要测无限流下的写入能力，")
	fmt.Println("    需先调高该接口的限流参数。")

	if s.Success > 0 {
		fmt.Printf("清理 %d 条测试数据\n", s.Success)
		cleanMySQL()
		cleanRedisLocks()
	}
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
		fmt.Printf("   清理 %d 条测试数据\n", s.Success)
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
	fmt.Printf("请求:            %d\n", s.Concurrency)
	fmt.Printf("耗时:            %v\n", s.TotalTime)
	fmt.Printf("QPS:             %.0f req/s\n", s.QPS)
	fmt.Printf("[OK]   成功:     %d\n", s.Success)
	fmt.Printf("[FAIL] 拦截:     %d\n", s.Rejected)
	fmt.Printf("[429]  限流:     %d\n", s.RateLimited)
	fmt.Printf("[WARN] 错误:     %d\n", s.Errors)
	fmt.Printf("平均 RT:         %v\n", s.AvgRT)
	fmt.Printf("P50 RT:          %v\n", s.P50RT)
	fmt.Printf("P99 RT:          %v\n", s.P99RT)
	fmt.Printf("堆内存:          %.1f MB\n", s.MemMB)

	if mode == modeSame {
		if s.Success == 1 {
			fmt.Println("\n[PASS] 零超卖")
		} else if s.Success > 1 {
			fmt.Printf("\n[FAIL] 超卖：%d 人成功\n", s.Success)
		} else {
			fmt.Println("\n[WARN] 无成功请求（可能是 Redis 有旧锁）")
		}
	}
}

func saveReport(slug string, reports []metrics.Stats) {
	report := struct {
		Time  string          `json:"time"`
		Slug  string          `json:"slug"`
		Steps []metrics.Stats `json:"steps"`
	}{
		Time:  time.Now().Format("2006-01-02 15:04:05"),
		Slug:  slug,
		Steps: reports,
	}

	data, _ := json.MarshalIndent(report, "", "  ")
	filename := fmt.Sprintf("stress-report-%s-%s.json", slug, time.Now().Format("2006-01-02_150405"))
	path := filepath.Join(".", filename)
	os.WriteFile(path, data, 0644)
	fmt.Printf("\n报告已保存: %s\n", path)
}

// ==================== 清理 ====================

func cleanTestData() {
	fmt.Println("清理所有压测数据...")
	cleanMySQL()
	cleanRedisLocks()
}

func cleanOnce() {
	cleanMySQL()
}

// cleanMySQL 删除压测写入的数据。
//
// 连接信息来自与后端同一份配置（config.AutoLoad 已做环境变量覆盖），
// 口令因此不在源码里出现；也不通过 -p 参数传递——命令行参数在 ps 里
// 对同机其他用户可见。
func cleanMySQL() {
	cfg, err := config.AutoLoad()
	if err != nil {
		fmt.Printf("   [WARN] 读取配置失败，跳过 MySQL 清理: %v\n", err)
		return
	}
	db := cfg.Database
	sql := fmt.Sprintf("DELETE FROM %s.bookings WHERE customer_name LIKE '压测%%'", db.DBName)
	cmd := exec.Command("mysql",
		"-h", db.Host,
		"-P", strconv.Itoa(db.Port),
		"-u", db.User,
		"-e", sql,
	)
	cmd.Env = append(os.Environ(), "MYSQL_PWD="+db.Password)
	if out, err := cmd.CombinedOutput(); err != nil {
		fmt.Printf("   [WARN] MySQL 清理失败: %v (%s)\n", err, strings.TrimSpace(string(out)))
	}
}

func cleanRedisLocks() {
	cfg, err := config.AutoLoad()
	if err != nil {
		fmt.Printf("   [WARN] 读取配置失败，跳过 Redis 清理: %v\n", err)
		return
	}
	host, port, ok := strings.Cut(cfg.Redis.Addr, ":")
	if !ok {
		host, port = "127.0.0.1", "6379"
	}
	cmd := exec.Command("redis-cli", "-h", host, "-p", port, "EVAL",
		"local k=redis.call('keys','slot:*'); for i=1,#k do redis.call('del',k[i]) end", "0")
	if cfg.Redis.Password != "" {
		cmd.Env = append(os.Environ(), "REDISCLI_AUTH="+cfg.Redis.Password)
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		fmt.Printf("   [WARN] Redis 清理失败: %v (%s)\n", err, strings.TrimSpace(string(out)))
	}
}

// ==================== 工具 ====================

type testService struct{ ID int }

func getService(slug string) *testService {
	resp, err := httpClient.Get(fmt.Sprintf("%s/api/v1/book/%s", serverURL, slug))
	if err != nil {
		fmt.Printf("[FAIL] 无法连接服务器: %v\n", err)
		return nil
	}
	defer resp.Body.Close()
	var data struct {
		Data struct {
			Services []struct {
				ID int `json:"id"`
			} `json:"services"`
		} `json:"data"`
	}
	body, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(body, &data); err != nil {
		fmt.Printf("[FAIL] 解析商户信息失败 (HTTP %d): %v\n", resp.StatusCode, err)
		return nil
	}
	if len(data.Data.Services) == 0 {
		fmt.Printf("[FAIL] 未找到服务：商户 %q 不存在或没有可预约的服务项目 (HTTP %d)\n", slug, resp.StatusCode)
		return nil
	}
	return &testService{ID: data.Data.Services[0].ID}
}

// parseArgs 解析命令行参数。
//
// 历史坑：README 里写的是 `-slug dentist -mode same -c 200` 这种带 flag 的用法，
// 但旧实现只按"非数字就当 slug"来解析，于是 "-slug" 这个字面量被当成了 slug 值，
// 请求打到 /api/v1/book/-slug 返回 404，最终报出含义完全无关的"未找到服务"。
//
// 现在显式识别 -slug / -mode / -c 三个 flag，同时保留纯位置参数的写法。
func parseArgs() (slug string, concurrency, parallel int, mode string) {
	slug = "dentist"
	concurrency = 500
	parallel = 500
	mode = modeSame

	var nums []int
	args := os.Args[1:]

	for i := 0; i < len(args); i++ {
		arg := args[i]

		// 带值的 flag：取下一个参数作为值，并跳过它
		switch arg {
		case "-slug", "--slug":
			if i+1 < len(args) {
				slug = args[i+1]
				i++
			}
			continue
		case "-mode", "--mode":
			if i+1 < len(args) {
				mode = args[i+1]
				i++
			}
			continue
		case "-c", "--c", "-concurrency", "--concurrency":
			if i+1 < len(args) {
				if n, err := strconv.Atoi(args[i+1]); err == nil {
					nums = append(nums, n)
				}
				i++
			}
			continue
		}

		// rate 模式下，数字参数依次解释为 worker 数与持续秒数
		switch arg {
		case modeSame, modeRandom, modeClean, modeStep, modeRate:
			mode = arg
		default:
			if n, err := strconv.Atoi(arg); err == nil {
				nums = append(nums, n)
			} else if slug == "dentist" {
				// 兼容纯位置参数写法：stress dentist same 200
				slug = arg
			}
		}
	}

	if mode == modeRate {
		if len(nums) > 0 && nums[0] > 0 {
			rateWorkers = nums[0]
		}
		if len(nums) > 1 && nums[1] > 0 {
			rateSeconds = nums[1]
		}
		return
	}

	if len(nums) > 0 {
		concurrency = nums[0]
	}
	if len(nums) > 1 {
		parallel = nums[1]
	}
	if parallel > 500 {
		parallel = 500
	}
	return
}
