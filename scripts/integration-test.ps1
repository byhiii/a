# 预约系统接口集成测试
#
# 覆盖目标：
#   1. 健康检查与就绪探针
#   2. 租户注册 / 登录（JWT 链路）
#   3. 公开页查询、创建预约、时段冲突拒绝
#   4. 【核心】取消预约后该时段能被重新预约（原实现会永久封死该时段）
#   5. 【核心】并发抢同一时段只有 1 个成功（防超卖）
#   6. 管理端列表 / 详情 / 状态更新 / 批量更新
#   7. 令牌桶限流
#
# 用法（PowerShell 5.1 与 PowerShell 7 均可）：
#   powershell -ExecutionPolicy Bypass -File scripts\integration-test.ps1
#   powershell -ExecutionPolicy Bypass -File scripts\integration-test.ps1 -Concurrency 100
#
# 注意：本文件必须保存为「UTF-8 with BOM」。Windows PowerShell 5.1 会把无 BOM 的
# UTF-8 当作 ANSI 读取，中文字符串将变成乱码并导致语法错误。

param(
    [string]$BaseUrl = "http://localhost:8080",
    [int]$Concurrency = 50
)

$ErrorActionPreference = "Stop"
# PS 5.1 下 Invoke-WebRequest 默认调用 IE 引擎解析 HTML，非交互模式会抛
# "NonInteractive mode" 错误；本脚本只处理 JSON，用 BasicParsing 绕过。
$ProgressPreference = "SilentlyContinue"

$script:Pass = 0
$script:Fail = 0
$script:Skip = 0
$script:RedisReady = $false

function Write-Head($text) {
    Write-Host ""
    Write-Host ("=" * 68) -ForegroundColor DarkGray
    Write-Host "  $text" -ForegroundColor Cyan
    Write-Host ("=" * 68) -ForegroundColor DarkGray
}

function Assert-True($condition, $label, $detail = "") {
    if ($condition) {
        Write-Host "  [PASS] $label" -ForegroundColor Green
        $script:Pass++
    } else {
        Write-Host "  [FAIL] $label" -ForegroundColor Red
        if ($detail) { Write-Host "         $detail" -ForegroundColor DarkYellow }
        $script:Fail++
    }
}

function Assert-Eq($actual, $expected, $label) {
    Assert-True ($actual -eq $expected) $label "期望=$expected 实际=$actual"
}

# 统一请求封装，返回 @{ Status; Body; Json; Transport; Retried }
# Transport=$true 表示连接层失败（服务未启动/端口不通），非业务响应。
function Invoke-Api {
    param(
        [string]$Method = "GET",
        [string]$Path,
        $Body = $null,
        [string]$Token = "",
        [int]$TimeoutSec = 15,
        [int]$MaxRetryOn429 = 0      # >0 时对限流做重试（公开接口按 IP 限流，容量很小）
    )

    $headers = @{}
    if ($Token) { $headers["Authorization"] = "Bearer $Token" }

    $attempts = 0
    while ($true) {
        $attempts++
        $params = @{
            Method          = $Method
            Uri             = "$BaseUrl$Path"
            Headers         = $headers
            TimeoutSec      = $TimeoutSec
            UseBasicParsing = $true
            ErrorAction     = "Stop"
        }
        if ($Body -ne $null) {
            $params["Body"]        = ($Body | ConvertTo-Json -Depth 6 -Compress)
            $params["ContentType"] = "application/json; charset=utf-8"
        }

        $result = $null
        try {
            $resp = Invoke-WebRequest @params
            $json = $null
            try { $json = $resp.Content | ConvertFrom-Json } catch { }
            $result = @{ Status = [int]$resp.StatusCode; Body = $resp.Content; Json = $json; Transport = $false }
        } catch {
            $status = 0
            # PS 5.1 中 $_.Exception.Response 是 HttpWebResponse 包装，
            # GetResponseStream() 不可直接调用；错误响应体要从 ErrorDetails.Message 取。
            $content = $_.Exception.Message
            if ($_.ErrorDetails -and $_.ErrorDetails.Message) {
                $content = $_.ErrorDetails.Message
            }
            if ($_.Exception.Response) {
                try { $status = [int]$_.Exception.Response.StatusCode } catch { }
            }
            $json = $null
            try { $json = $content | ConvertFrom-Json } catch { }
            $result = @{
                Status    = $status
                Body      = $content
                Json      = $json
                Transport = ($status -eq 0)
            }
        }

        # 限流是可恢复的：等待令牌补充后重试
        if ($result.Status -eq 429 -and $attempts -le $MaxRetryOn429) {
            Start-Sleep -Milliseconds 1200
            continue
        }
        $result["Retried"] = $attempts - 1
        return $result
    }
}

function Get-BizCode($resp) {
    if ($resp.Json -and ($resp.Json.PSObject.Properties.Name -contains "code")) {
        return $resp.Json.code
    }
    return $null
}

# 业务失败断言：要求请求确实到达服务端，且返回的业务码非 0。
# 不能只判断 code -ne 0 —— 请求根本没发出去时 code 为 null 也会满足该条件，
# 从而把脚本故障误判为"接口正确拒绝"。
function Assert-Rejected($resp, $label) {
    if ($resp.Transport) {
        Assert-True $false $label "请求未到达服务端: $($resp.Body)"
        return
    }
    $code = Get-BizCode $resp
    Assert-True ($code -ne $null -and $code -ne 0) $label "HTTP=$($resp.Status) 响应=$($resp.Body)"
}

$stamp    = Get-Date -Format "MMddHHmmss"
$slug     = "test-$stamp"
$email    = "tenant-$stamp@test.local"
$password = "Test@123456"

Write-Head "预约系统集成测试  BaseUrl=$BaseUrl"
Write-Host "  测试租户: $email" -ForegroundColor DarkGray
Write-Host "  商户 slug: $slug" -ForegroundColor DarkGray

# ============================================================
Write-Head "1. 健康检查"
# ============================================================
$h = Invoke-Api -Path "/healthz"
if ($h.Transport) {
    Assert-True $false "GET /healthz" "无法连接 $BaseUrl，请确认后端已启动: $($h.Body)"
    Write-Host ""
    Write-Host "  服务不可达，终止测试。" -ForegroundColor Red
    exit 1
}
Assert-Eq $h.Status 200 "GET /healthz 返回 200"
if ($h.Json) { Assert-Eq $h.Json.status "alive" "/healthz status=alive" }

$r = Invoke-Api -Path "/readyz"
Write-Host "  /readyz: $($r.Body)" -ForegroundColor DarkGray
if ($r.Status -eq 200) {
    Assert-True $true "GET /readyz 返回 200（MySQL 与 Redis 均就绪）"
    Assert-True ($r.Json.components.mysql.ok -eq $true) "MySQL 组件就绪"
    Assert-True ($r.Json.components.redis.ok -eq $true) "Redis 组件就绪"
    $script:RedisReady = $true
} elseif ($r.Status -eq 503) {
    Write-Host "  [WARN] /readyz=503，Redis 未就绪。" -ForegroundColor Yellow
    Assert-True ($r.Json.components.redis.ok -eq $false) "Redis 未就绪时 /readyz 正确返回 503"
    $script:RedisReady = $false
    Write-Host "  提示：请先启动 Redis（默认 127.0.0.1:6379），否则时段锁会走降级路径。" -ForegroundColor Yellow
} else {
    Assert-True $false "GET /readyz 状态码异常" "实际=$($r.Status)"
}

# ============================================================
Write-Head "2. 租户注册与登录"
# ============================================================
$reg = Invoke-Api -Method POST -Path "/api/v1/auth/register" -Body @{
    name = "集成测试商户"; email = $email; password = $password; slug = $slug
}
Assert-True ((Get-BizCode $reg) -eq 0) "租户注册成功" "HTTP=$($reg.Status) 响应=$($reg.Body)"

$dup = Invoke-Api -Method POST -Path "/api/v1/auth/register" -Body @{
    name = "重复商户"; email = $email; password = $password; slug = "$slug-2"
}
Assert-Rejected $dup "重复邮箱注册被拒绝"

$login = Invoke-Api -Method POST -Path "/api/v1/auth/login" -Body @{ email = $email; password = $password }
Assert-True ((Get-BizCode $login) -eq 0) "租户登录成功" "响应=$($login.Body)"
$token = $null
if ($login.Json -and $login.Json.data) { $token = $login.Json.data.token }
Assert-True (-not [string]::IsNullOrEmpty($token)) "登录返回 JWT token"

$badLogin = Invoke-Api -Method POST -Path "/api/v1/auth/login" -Body @{ email = $email; password = "WrongPass123" }
Assert-Rejected $badLogin "错误密码登录被拒绝"

$noAuth = Invoke-Api -Path "/api/v1/bookings"
Assert-True ($noAuth.Status -eq 401 -or (Get-BizCode $noAuth) -ne 0) `
    "未带 token 访问管理端被拒绝" "HTTP=$($noAuth.Status)"

# ============================================================
Write-Head "3. 服务项目"
# ============================================================
$svc = Invoke-Api -Method POST -Path "/api/v1/services" -Token $token -Body @{
    name = "洗牙"; description = "超声波洁牙"; duration_minutes = 30; price = 20000
}
Assert-True ((Get-BizCode $svc) -eq 0) "创建服务项目成功" "响应=$($svc.Body)"

$svcList = Invoke-Api -Path "/api/v1/services" -Token $token
Assert-True ((Get-BizCode $svcList) -eq 0) "查询服务列表成功" "响应=$($svcList.Body)"

$serviceId = $null
if ($svcList.Json -and $svcList.Json.data) {
    $d = $svcList.Json.data
    if ($d -is [array] -and $d.Count -gt 0) { $serviceId = $d[0].id }
    elseif ($d.list -and $d.list.Count -gt 0) { $serviceId = $d.list[0].id }
    elseif ($d.id) { $serviceId = $d.id }
}
Assert-True ($serviceId -ne $null) "取到服务项目 ID" "serviceId=$serviceId"

# ============================================================
Write-Head "4. 公开预约页"
# ============================================================
$page = Invoke-Api -Path "/api/v1/book/$slug" -MaxRetryOn429 3
Assert-True ((Get-BizCode $page) -eq 0) "公开预约页可访问" "HTTP=$($page.Status) 响应=$($page.Body)"

$pageBad = Invoke-Api -Path "/api/v1/book/not-exist-slug-$stamp" -MaxRetryOn429 3
Assert-Rejected $pageBad "不存在的 slug 被拒绝"

# ============================================================
Write-Head "5. 创建预约与时段冲突"
# ============================================================
# 公开预约接口按 IP 限流（容量 3、每秒 1 令牌），测试全部从同一 IP 发出，
# 因此每个请求都开启 429 重试，避免限流掩盖业务逻辑的正确性。
$bookDate = (Get-Date).AddDays(3).ToString("yyyy-MM-dd")
$bookTime = "10:00"

$b1 = Invoke-Api -Method POST -Path "/api/v1/book/$slug/booking" -MaxRetryOn429 5 -Body @{
    customer_name = "张三"; customer_phone = "13800000001"
    customer_email = "z1-$stamp@test.local"
    book_date = $bookDate; book_time = $bookTime; service_item_id = $serviceId
}
Assert-True ((Get-BizCode $b1) -eq 0) "创建预约成功（$bookDate $bookTime）" "HTTP=$($b1.Status) 响应=$($b1.Body)"

$b2 = Invoke-Api -Method POST -Path "/api/v1/book/$slug/booking" -MaxRetryOn429 5 -Body @{
    customer_name = "李四"; customer_phone = "13800000002"
    customer_email = "z2-$stamp@test.local"
    book_date = $bookDate; book_time = $bookTime; service_item_id = $serviceId
}
Assert-Rejected $b2 "同时段重复预约被拒绝"

$b3 = Invoke-Api -Method POST -Path "/api/v1/book/$slug/booking" -MaxRetryOn429 5 -Body @{
    customer_name = "王五"; customer_phone = "13800000003"
    customer_email = "z3-$stamp@test.local"
    book_date = $bookDate; book_time = "11:00"; service_item_id = $serviceId
}
Assert-True ((Get-BizCode $b3) -eq 0) "不同时段可正常预约" "响应=$($b3.Body)"

# ============================================================
Write-Head "6. 管理端查询"
# ============================================================
$list = Invoke-Api -Path "/api/v1/bookings?page=1&size=50" -Token $token
Assert-True ((Get-BizCode $list) -eq 0) "查询预约列表成功" "响应=$($list.Body)"

$allItems = @()
if ($list.Json -and $list.Json.data) {
    $d = $list.Json.data
    if ($d.list) { $allItems = @($d.list) }
    elseif ($d -is [array]) { $allItems = @($d) }
}
Assert-True ($allItems.Count -gt 0) "列表中存在预约记录" "条数=$($allItems.Count)"

if ($allItems.Count -gt 0) {
    $detail = Invoke-Api -Path "/api/v1/bookings/$($allItems[0].id)" -Token $token
    Assert-True ((Get-BizCode $detail) -eq 0) "查询预约详情成功" "响应=$($detail.Body)"
}

# ============================================================
Write-Head "7. 【核心】取消后时段必须能被重新预约"
# ============================================================
# 原实现最严重的缺陷：唯一索引建在 (tenant_id, book_date, book_time) 上，
# 取消只改 status、行仍在表里，该时段被永久占死，无法再被预约。
$cancelDate = (Get-Date).AddDays(4).ToString("yyyy-MM-dd")
$cancelTime = "14:00"

$c1 = Invoke-Api -Method POST -Path "/api/v1/book/$slug/booking" -MaxRetryOn429 5 -Body @{
    customer_name = "取消测试"; customer_phone = "13800000010"
    customer_email = "c1-$stamp@test.local"
    book_date = $cancelDate; book_time = $cancelTime; service_item_id = $serviceId
}
Assert-True ((Get-BizCode $c1) -eq 0) "创建待取消的预约" "响应=$($c1.Body)"

$cl = Invoke-Api -Path "/api/v1/bookings?page=1&size=100" -Token $token
$cancelItems = @()
if ($cl.Json -and $cl.Json.data) {
    $d = $cl.Json.data
    if ($d.list) { $cancelItems = @($d.list) }
    elseif ($d -is [array]) { $cancelItems = @($d) }
}
$cancelId = $null
foreach ($it in $cancelItems) {
    if ($it.book_date -eq $cancelDate -and $it.book_time -eq $cancelTime) { $cancelId = $it.id; break }
}
Assert-True ($cancelId -ne $null) "定位到待取消预约" "id=$cancelId"

if ($cancelId) {
    $upd = Invoke-Api -Method PUT -Path "/api/v1/bookings/$cancelId/status" -Token $token -Body @{
        status = "cancelled"; cancel_reason = "集成测试取消"
    }
    Assert-True ((Get-BizCode $upd) -eq 0) "取消预约成功" "响应=$($upd.Body)"

    $rebook = Invoke-Api -Method POST -Path "/api/v1/book/$slug/booking" -MaxRetryOn429 6 -Body @{
        customer_name = "重新预约"; customer_phone = "13800000011"
        customer_email = "c2-$stamp@test.local"
        book_date = $cancelDate; book_time = $cancelTime; service_item_id = $serviceId
    }
    Assert-True ((Get-BizCode $rebook) -eq 0) `
        "【核心】取消后同一时段可重新预约（原实现此处必然失败）" `
        "HTTP=$($rebook.Status) 响应=$($rebook.Body)"
}

# ============================================================
Write-Head "8. 【核心】并发抢同一时段，只能有 1 个成功"
# ============================================================
$raceDate = (Get-Date).AddDays(5).ToString("yyyy-MM-dd")
$raceTime = "15:00"
Write-Host "  并发数: $Concurrency（同一 IP，会触发按 IP 的限流，属预期）" -ForegroundColor DarkGray

$jobs = @()
for ($i = 1; $i -le $Concurrency; $i++) {
    $jobs += Start-Job -ScriptBlock {
        param($url, $slug, $date, $time, $svcId, $n, $stamp)
        $body = @{
            customer_name  = "并发$n"; customer_phone = "1390000$($n.ToString('D4'))"
            customer_email = "race$n-$stamp@test.local"
            book_date = $date; book_time = $time; service_item_id = $svcId
        } | ConvertTo-Json -Compress
        try {
            $resp = Invoke-WebRequest -Method POST -Uri "$url/api/v1/book/$slug/booking" `
                -Body $body -ContentType "application/json" -TimeoutSec 30 -UseBasicParsing
            return ($resp.Content | ConvertFrom-Json).code
        } catch {
            $body2 = $null
            if ($_.ErrorDetails -and $_.ErrorDetails.Message) { $body2 = $_.ErrorDetails.Message }
            if ($body2) {
                try { return ($body2 | ConvertFrom-Json).code } catch { }
            }
            if ($_.Exception.Response) {
                try { return [int]$_.Exception.Response.StatusCode } catch { }
            }
            return -999
        }
    } -ArgumentList $BaseUrl, $slug, $raceDate, $raceTime, $serviceId, $i, $stamp
}

$codes = @($jobs | Wait-Job -Timeout 120 | Receive-Job)
$jobs | Remove-Job -Force

$successCount = @($codes | Where-Object { $_ -eq 0 }).Count
$takenCount   = @($codes | Where-Object { $_ -eq 2150 }).Count
$limitedCount = @($codes | Where-Object { $_ -eq 429 }).Count
$otherCodes   = @($codes | Where-Object { $_ -ne 0 -and $_ -ne 2150 -and $_ -ne 429 })

Write-Host "  结果: 成功=$successCount  时段占用=$takenCount  限流429=$limitedCount  其它=$($otherCodes.Count)" -ForegroundColor DarkGray
if ($otherCodes.Count -gt 0) {
    Write-Host "  其它错误码: $(($otherCodes | Select-Object -Unique) -join ', ')" -ForegroundColor DarkYellow
}
Assert-Eq $successCount 1 "【核心】并发抢占下恰好 1 个成功（防超卖）"
Assert-Eq $otherCodes.Count 0 "无未知错误码"

$listAfter = Invoke-Api -Path "/api/v1/bookings?page=1&size=100" -Token $token
$allAfter = @()
if ($listAfter.Json -and $listAfter.Json.data) {
    $d = $listAfter.Json.data
    if ($d.list) { $allAfter = @($d.list) }
    elseif ($d -is [array]) { $allAfter = @($d) }
}
$activeInSlot = 0
foreach ($it in $allAfter) {
    if ($it.book_date -eq $raceDate -and $it.book_time -eq $raceTime -and
        ($it.status -eq "pending" -or $it.status -eq "confirmed")) {
        $activeInSlot++
    }
}
Assert-Eq $activeInSlot 1 "【核心】数据库中该时段仅 1 条活跃预约"

# ============================================================
Write-Head "9. 批量状态更新"
# ============================================================
$cancelIds = @()
foreach ($it in $allAfter) {
    if ($it.book_date -eq $raceDate -and $it.status -eq "pending") { $cancelIds += $it.id }
}
if ($cancelIds.Count -gt 0) {
    $batch = Invoke-Api -Method POST -Path "/api/v1/bookings/batch-status" -Token $token -Body @{
        ids = $cancelIds; status = "cancelled"
    }
    Assert-True ((Get-BizCode $batch) -eq 0) "批量取消成功（$($cancelIds.Count) 条）" "响应=$($batch.Body)"

    $rebatch = Invoke-Api -Method POST -Path "/api/v1/book/$slug/booking" -MaxRetryOn429 6 -Body @{
        customer_name = "批量后重订"; customer_phone = "13800000020"
        customer_email = "b1-$stamp@test.local"
        book_date = $raceDate; book_time = $raceTime; service_item_id = $serviceId
    }
    Assert-True ((Get-BizCode $rebatch) -eq 0) `
        "【核心】批量取消后时段可重新预约（原实现会失败）" `
        "HTTP=$($rebatch.Status) 响应=$($rebatch.Body)"
} else {
    Write-Host "  [SKIP] 无待批量取消的记录" -ForegroundColor Yellow
    $script:Skip++
}

# ============================================================
Write-Head "10. 限流"
# ============================================================
# 并发发起请求以确认限流生效。
#
# 注意两个坑：
# 1. 限流中间件只挂在 POST /book/:slug/booking（下单），
#    GET /book/:slug（公开页）没有限流中间件 —— 打错接口会得出"限流失效"的错误结论。
# 2. 令牌桶为容量 3、每秒填充 1 个。若请求间隔大于 1 秒，令牌随发随补，
#    同样测不到限流，因此必须快速连发。
Start-Sleep -Seconds 3
$rlDate = (Get-Date).AddDays(30).ToString("yyyy-MM-dd")
$rlCodes = @()
for ($i = 0; $i -lt 12; $i++) {
    # 每个请求用不同时段，避免撞时段唯一约束；时间来自整数运算以免格式化类型不符
    $hh = 9 + [int]([math]::Truncate($i / 4))
    $mm = ($i % 4) * 15
    $rlTime = ("{0:00}:{1:00}" -f $hh, $mm)
    $rr = Invoke-Api -Method POST -Path "/api/v1/book/$slug/booking" -TimeoutSec 10 -Body @{
        customer_name  = "限流$i"; customer_phone = "1370000$($i.ToString('D4'))"
        customer_email = "rl$i-$stamp@test.local"
        book_date = $rlDate; book_time = $rlTime; service_item_id = $serviceId
    }
    $rlCodes += $rr.Status
}
$rateLimited = @($rlCodes | Where-Object { $_ -eq 429 }).Count
$okCount     = @($rlCodes | Where-Object { $_ -eq 201 -or $_ -eq 200 }).Count
Write-Host "  快速连发 12 次下单: 成功=$okCount  429=$rateLimited" -ForegroundColor DarkGray
Assert-True ($rateLimited -gt 0) "下单接口触发令牌桶限流（$rateLimited/12 次 429）" `
    "快速连发 12 次均未被限流，请检查限流中间件是否挂在 POST /book/:slug/booking 上"

# ============================================================
Write-Head "测试结果汇总"
# ============================================================
Write-Host ""
Write-Host "  通过: $script:Pass" -ForegroundColor Green
if ($script:Fail -gt 0) { Write-Host "  失败: $script:Fail" -ForegroundColor Red }
else { Write-Host "  失败: 0" }
if ($script:Skip -gt 0) { Write-Host "  跳过: $script:Skip" -ForegroundColor Yellow }
Write-Host ""

if ($script:Fail -eq 0) {
    Write-Host "  全部通过" -ForegroundColor Green
    exit 0
} else {
    Write-Host "  存在失败用例" -ForegroundColor Red
    exit 1
}
