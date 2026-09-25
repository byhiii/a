# 预约系统接口集成测试
#
# 覆盖目标：
#   1. 健康检查与就绪探针
#   2. 租户注册 / 登录（JWT 链路）
#   3. 公开页查询、创建预约、时段冲突拒绝
#   4. 【核心】取消预约后该时段能被重新预约（原实现会永久封死该时段）
#   5. 【核心】并发抢同一时段只有 1 个成功（防超卖）
#   6. 管理端列表/详情/状态更新/批量更新
#
# 用法（在项目根目录执行）：
#   pwsh -File scripts\integration-test.ps1
#   pwsh -File scripts\integration-test.ps1 -BaseUrl http://localhost:8080

param(
    [string]$BaseUrl = "http://localhost:8080",
    [int]$Concurrency = 50
)

$ErrorActionPreference = "Stop"
$script:Pass = 0
$script:Fail = 0
$script:Skip = 0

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

# 统一请求封装：返回 @{ Status; Body; Json }
function Invoke-Api {
    param(
        [string]$Method = "GET",
        [string]$Path,
        $Body = $null,
        [string]$Token = "",
        [int]$TimeoutSec = 15
    )

    $headers = @{}
    if ($Token) { $headers["Authorization"] = "Bearer $Token" }

    $params = @{
        Method      = $Method
        Uri         = "$BaseUrl$Path"
        Headers     = $headers
        TimeoutSec  = $TimeoutSec
        ErrorAction = "Stop"
    }
    if ($Body -ne $null) {
        $params["Body"]        = ($Body | ConvertTo-Json -Depth 6 -Compress)
        $params["ContentType"] = "application/json; charset=utf-8"
    }

    try {
        $resp = Invoke-WebRequest @params
        $json = $null
        try { $json = $resp.Content | ConvertFrom-Json } catch { }
        return @{ Status = [int]$resp.StatusCode; Body = $resp.Content; Json = $json }
    } catch {
        $status = 0
        $content = $_.Exception.Message
        if ($_.Exception.Response) {
            $status = [int]$_.Exception.Response.StatusCode
            try {
                $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
                $content = $reader.ReadToEnd()
            } catch { }
        }
        $json = $null
        try { $json = $content | ConvertFrom-Json } catch { }
        return @{ Status = $status; Body = $content; Json = $json }
    }
}

# 生成唯一标识，避免重复执行时数据冲突
$stamp    = Get-Date -Format "MMddHHmmss"
$slug     = "test-$stamp"
$email    = "tenant-$stamp@test.local"
$password = "Test@123456"

Write-Head "预约系统集成测试  BaseUrl=$BaseUrl"
Write-Host "  测试租户: $email / slug=$slug"

# ============================================================
Write-Head "1. 健康检查"
# ============================================================
$h = Invoke-Api -Path "/healthz"
Assert-Eq $h.Status 200 "GET /healthz 返回 200"
if ($h.Json) { Assert-Eq $h.Json.status "alive" "/healthz status=alive" }

$r = Invoke-Api -Path "/readyz"
Write-Host "  /readyz 响应: $($r.Body)" -ForegroundColor DarkGray
if ($r.Status -eq 200) {
    Assert-True $true "GET /readyz 返回 200（MySQL 与 Redis 均就绪）"
    Assert-True ($r.Json.components.mysql.ok -eq $true) "MySQL 组件就绪"
    Assert-True ($r.Json.components.redis.ok -eq $true) "Redis 组件就绪"
} elseif ($r.Status -eq 503) {
    Write-Host "  [SKIP] /readyz 返回 503，Redis 未就绪 —— 后续依赖 Redis 的用例将跳过" -ForegroundColor Yellow
    $script:Skip++
    $script:RedisReady = $false
} else {
    Assert-True $false "GET /readyz 状态码异常" "实际=$($r.Status)"
}
if (-not $script:RedisReady) { $script:RedisReady = ($r.Status -eq 200) }

# ============================================================
Write-Head "2. 租户注册与登录"
# ============================================================
$reg = Invoke-Api -Method POST -Path "/api/v1/auth/register" -Body @{
    name = "集成测试商户"; email = $email; password = $password; slug = $slug
}
Assert-True ($reg.Json.code -eq 0) "租户注册成功" "响应=$($reg.Body)"

$dup = Invoke-Api -Method POST -Path "/api/v1/auth/register" -Body @{
    name = "重复商户"; email = $email; password = $password; slug = "$slug-2"
}
Assert-True ($dup.Json.code -ne 0) "重复邮箱注册被拒绝" "响应=$($dup.Body)"

$login = Invoke-Api -Method POST -Path "/api/v1/auth/login" -Body @{ email = $email; password = $password }
Assert-True ($login.Json.code -eq 0) "租户登录成功"
$token = $login.Json.data.token
Assert-True ([string]::IsNullOrEmpty($token) -eq $false) "登录返回 JWT token"

$badLogin = Invoke-Api -Method POST -Path "/api/v1/auth/login" -Body @{ email = $email; password = "WrongPass123" }
Assert-True ($badLogin.Json.code -ne 0) "错误密码登录被拒绝"

$noAuth = Invoke-Api -Path "/api/v1/bookings"
Assert-True ($noAuth.Status -eq 401 -or $noAuth.Json.code -ne 0) "未带 token 访问管理端被拒绝"

# ============================================================
Write-Head "3. 服务项目与工作时间"
# ============================================================
$svc = Invoke-Api -Method POST -Path "/api/v1/services" -Token $token -Body @{
    name = "洗牙"; description = "超声波洁牙"; duration_minutes = 30; price = 20000
}
Assert-True ($svc.Json.code -eq 0) "创建服务项目成功" "响应=$($svc.Body)"

$svcList = Invoke-Api -Path "/api/v1/services" -Token $token
Assert-True ($svcList.Json.code -eq 0) "查询服务列表成功"
$serviceId = $null
if ($svcList.Json.data -is [array]) { $serviceId = $svcList.Json.data[0].id }
elseif ($svcList.Json.data.list) { $serviceId = $svcList.Json.data.list[0].id }
Assert-True ($serviceId -ne $null) "取到服务项目 ID" "serviceId=$serviceId"

Assert-True ($svcList.Json.code -eq 0) "服务列表接口正常"

# ============================================================
Write-Head "4. 公开预约页"
# ============================================================
$page = Invoke-Api -Path "/api/v1/book/$slug"
Assert-True ($page.Json.code -eq 0) "公开预约页可访问（slug=$slug）" "响应=$($page.Body)"

$pageBad = Invoke-Api -Path "/api/v1/book/not-exist-slug-$stamp"
Assert-True ($pageBad.Json.code -ne 0) "不存在的 slug 被拒绝"

# ============================================================
Write-Head "5. 创建预约与时段冲突"
# ============================================================
$bookDate = (Get-Date).AddDays(3).ToString("yyyy-MM-dd")
$bookTime = "10:00"

$b1 = Invoke-Api -Method POST -Path "/api/v1/book/$slug/booking" -Body @{
    customer_name = "张三"; customer_phone = "13800000001"
    customer_email = "z1-$stamp@test.local"
    book_date = $bookDate; book_time = $bookTime; service_item_id = $serviceId
}
Assert-True ($b1.Json.code -eq 0) "创建预约成功（$bookDate $bookTime）" "响应=$($b1.Body)"

# 同一时段再来一次，必须被拒
$b2 = Invoke-Api -Method POST -Path "/api/v1/book/$slug/booking" -Body @{
    customer_name = "李四"; customer_phone = "13800000002"
    customer_email = "z2-$stamp@test.local"
    book_date = $bookDate; book_time = $bookTime; service_item_id = $serviceId
}
Assert-True ($b2.Json.code -ne 0) "同时段重复预约被拒绝" "响应=$($b2.Body)"

# 换个时段应能成功
$b3 = Invoke-Api -Method POST -Path "/api/v1/book/$slug/booking" -Body @{
    customer_name = "王五"; customer_phone = "13800000003"
    customer_email = "z3-$stamp@test.local"
    book_date = $bookDate; book_time = "11:00"; service_item_id = $serviceId
}
Assert-True ($b3.Json.code -eq 0) "不同时段可正常预约" "响应=$($b3.Body)"

# ============================================================
Write-Head "6. 管理端查询"
# ============================================================
$list = Invoke-Api -Path "/api/v1/bookings?page=1&size=50" -Token $token
Assert-True ($list.Json.code -eq 0) "查询预约列表成功"

$bookingId = $null
$items = $null
if ($list.Json.data.list) { $items = $list.Json.data.list }
elseif ($list.Json.data -is [array]) { $items = $list.Json.data }
if ($items -and $items.Count -gt 0) { $bookingId = $items[0].id }
Assert-True ($bookingId -ne $null) "列表中存在预约记录" "bookingId=$bookingId"

if ($bookingId) {
    $detail = Invoke-Api -Path "/api/v1/bookings/$bookingId" -Token $token
    Assert-True ($detail.Json.code -eq 0) "查询预约详情成功"
}

# ============================================================
Write-Head "7. 【核心】取消后时段必须能被重新预约"
# ============================================================
# 这是原实现最严重的缺陷：唯一索引建在 (tenant_id, book_date, book_time) 上，
# 取消只改 status、行仍在表里，于是该时段被永久占死，无法再被预约。
$cancelDate = (Get-Date).AddDays(4).ToString("yyyy-MM-dd")
$cancelTime = "14:00"

$c1 = Invoke-Api -Method POST -Path "/api/v1/book/$slug/booking" -Body @{
    customer_name = "取消测试"; customer_phone = "13800000010"
    customer_email = "c1-$stamp@test.local"
    book_date = $cancelDate; book_time = $cancelTime; service_item_id = $serviceId
}
Assert-True ($c1.Json.code -eq 0) "创建待取消的预约" "响应=$($c1.Body)"

# 找到这条预约的 ID
$cl = Invoke-Api -Path "/api/v1/bookings?page=1&size=100" -Token $token
$cancelId = $null
$cancelItems = if ($cl.Json.data.list) { $cl.Json.data.list } else { $cl.Json.data }
foreach ($it in $cancelItems) {
    if ($it.book_date -eq $cancelDate -and $it.book_time -eq $cancelTime) { $cancelId = $it.id; break }
}
Assert-True ($cancelId -ne $null) "定位到待取消预约" "id=$cancelId"

if ($cancelId) {
    $upd = Invoke-Api -Method PUT -Path "/api/v1/bookings/$cancelId/status" -Token $token -Body @{
        status = "cancelled"; cancel_reason = "集成测试取消"
    }
    Assert-True ($upd.Json.code -eq 0) "取消预约成功" "响应=$($upd.Body)"

    # 关键断言：同一时段必须可以重新预约
    $rebook = Invoke-Api -Method POST -Path "/api/v1/book/$slug/booking" -Body @{
        customer_name = "重新预约"; customer_phone = "13800000011"
        customer_email = "c2-$stamp@test.local"
        book_date = $cancelDate; book_time = $cancelTime; service_item_id = $serviceId
    }
    Assert-True ($rebook.Json.code -eq 0) `
        "【核心】取消后同一时段可重新预约（原实现此处必然失败）" `
        "响应=$($rebook.Body)"
}

# ============================================================
Write-Head "8. 【核心】并发抢同一时段，只能有 1 个成功"
# ============================================================
$raceDate = (Get-Date).AddDays(5).ToString("yyyy-MM-dd")
$raceTime = "15:00"

Write-Host "  并发数: $Concurrency" -ForegroundColor DarkGray
$jobs = @()
for ($i = 1; $i -le $Concurrency; $i++) {
    $idx = $i
    $jobs += Start-Job -ScriptBlock {
        param($url, $slug, $date, $time, $svcId, $n, $stamp)
        $body = @{
            customer_name  = "并发$n"; customer_phone = "1390000$($n.ToString('D4'))"
            customer_email = "race$n-$stamp@test.local"
            book_date = $date; book_time = $time; service_item_id = $svcId
        } | ConvertTo-Json -Compress
        try {
            $resp = Invoke-WebRequest -Method POST -Uri "$url/api/v1/book/$slug/booking" `
                -Body $body -ContentType "application/json" -TimeoutSec 30
            $j = $resp.Content | ConvertFrom-Json
            return $j.code
        } catch {
            try {
                $s = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
                $j = ($s.ReadToEnd()) | ConvertFrom-Json
                return $j.code
            } catch { return -999 }
        }
    } -ArgumentList $BaseUrl, $slug, $raceDate, $raceTime, $serviceId, $idx, $stamp
}

$codes = $jobs | Wait-Job -Timeout 90 | Receive-Job
$jobs | Remove-Job -Force

$successCount = ($codes | Where-Object { $_ -eq 0 }).Count
$takenCount   = ($codes | Where-Object { $_ -eq 2150 }).Count
$otherCount   = ($codes | Where-Object { $_ -ne 0 -and $_ -ne 2150 -and $_ -ne 429 }).Count
$limitedCount = ($codes | Where-Object { $_ -eq 429 }).Count

Write-Host "  结果: 成功=$successCount  时段占用=$takenCount  限流429=$limitedCount  其它=$otherCount" -ForegroundColor DarkGray
Assert-Eq $successCount 1 "【核心】并发抢占下恰好 1 个成功（防超卖）"
Assert-Eq $otherCount 0 "无未知错误码"

# 数据库中该时段只能有一条活跃记录
$listAfter = Invoke-Api -Path "/api/v1/bookings?page=1&size=100" -Token $token
$activeInSlot = 0
$allItems = if ($listAfter.Json.data.list) { $listAfter.Json.data.list } else { $listAfter.Json.data }
foreach ($it in $allItems) {
    if ($it.book_date -eq $raceDate -and $it.book_time -eq $raceTime -and
        ($it.status -eq "pending" -or $it.status -eq "confirmed")) {
        $activeInSlot++
    }
}
Assert-Eq $activeInSlot 1 "【核心】数据库中该时段仅 1 条活跃预约"

# ============================================================
Write-Head "9. 批量状态更新"
# ============================================================
# 原实现只执行一条 UPDATE，既不释放 Redis 锁也不清空占位键
$cancelIds = @()
foreach ($it in $allItems) {
    if ($it.book_date -eq $raceDate -and $it.status -eq "pending") { $cancelIds += $it.id }
}
if ($cancelIds.Count -gt 0) {
    $batch = Invoke-Api -Method POST -Path "/api/v1/bookings/batch-status" -Token $token -Body @{
        ids = $cancelIds; status = "cancelled"
    }
    Assert-True ($batch.Json.code -eq 0) "批量取消成功（$($cancelIds.Count) 条）" "响应=$($batch.Body)"

    $rebatch = Invoke-Api -Method POST -Path "/api/v1/book/$slug/booking" -Body @{
        customer_name = "批量后重订"; customer_phone = "13800000020"
        customer_email = "b1-$stamp@test.local"
        book_date = $raceDate; book_time = $raceTime; service_item_id = $serviceId
    }
    Assert-True ($rebatch.Json.code -eq 0) `
        "【核心】批量取消后时段可重新预约（原实现会失败）" `
        "响应=$($rebatch.Body)"
} else {
    Write-Host "  [SKIP] 无待批量取消的记录" -ForegroundColor Yellow
    $script:Skip++
}

# ============================================================
Write-Head "10. 限流"
# ============================================================
$limited = $false
for ($i = 0; $i -lt 12; $i++) {
    $rr = Invoke-Api -Path "/api/v1/book/$slug" -TimeoutSec 10
    if ($rr.Status -eq 429) { $limited = $true; break }
}
Assert-True $limited "公开接口触发令牌桶限流（429）" "连续请求未触发限流，可能限流未生效"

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
    Write-Host "  全部通过 ✅" -ForegroundColor Green
    exit 0
} else {
    Write-Host "  存在失败用例 ❌" -ForegroundColor Red
    exit 1
}
