# 多租户在线预约调度 SaaS

面向中小商户（牙医、健身教练、律师等）的在线预约系统。商家注册后生成公开预约链接，顾客无需注册即可下单，商家在管理端处理预约。

**技术栈**：Go 1.26 + Gin + GORM + MySQL 8 + Redis 7 + RabbitMQ + WebSocket + Vue3 + TypeScript

---

## 这个项目解决的核心问题

预约系统的技术难点集中在三处：**同一时段不能超卖**、**取消后时段必须能被重新预约**、**通知不能丢也不能重**。以下是本项目在真实运行中定位并修复的问题，每条都可在提交记录与 `scripts/integration-test.ps1` 中验证。

### 1. 取消预约后，该时段被永久封死

唯一索引直接建在 `(tenant_id, book_date, book_time)` 上，而取消预约只把 `status` 改成 `cancelled`、数据行仍在表里，于是该时段的唯一约束一直被占用——**任何新预约插入都会冲突，取消功能等于把时段永久封死**。

**修复**：把占位逻辑抽成可空列 `active_slot_key`（取值 `租户ID:日期:时间`），仅在 `pending`/`confirmed` 时非空。取消、爽约、完成时置为 `NULL`，MySQL 唯一索引允许多个 NULL，时段随之释放；同时活跃预约之间的互斥仍由数据库层面保证，Redis 不可用时的降级路径也依然安全。

配套迁移在 `internal/database/mysql.go` 的 `migrateSlotConstraint`，幂等可重复执行：加列 → 回填存量数据 → 删旧索引 → 建新索引。

### 2. 并发抢同一时段 → 依赖 Redis Lua 原子占槽

防超卖不能靠"先查再写"，两步之间有竞态窗口。这里用单条 Lua 脚本在 Redis 内完成"检查 + 占位"，Redis 单线程执行保证原子性。

但**光有原子占槽还不够**，占槽与释放都需要校验持有者归属：

- **确认**（`ConfirmSlot`）：MySQL 写入成功后要把临时 token 换成正式预约 ID。原实现用无条件 `SET`，若临时锁已过期且时段被他人抢占，会把别人的锁覆盖掉，导致同一时段出现两条有效预约。改为 Lua 校验 token 后才写入。
- **释放**（`ReleaseSlot`）：原实现用无条件 `DEL`，任何一次取消都会删掉该时段的锁；若此刻锁已属于另一个预约，就会把新预约的锁删掉。改为"仅当 token 匹配才删除"。

### 3. 降级路径原本是错的

`AcquireSlot` 返回错误时，原实现把"时段被占用"和"Redis 挂了"视为同类，**并且在出错时仍然继续写库**——等于 Redis 一抖动防超卖完全失效。

**修复**：引入 `lock.ErrLockUnavailable` 区分两种失败。Redis 不可用时降级为 MySQL 查询，并由 `uk_active_slot` 唯一索引兜底；唯一的键冲突（错误码 1062）会返回"时段已被占用"而不是 500，让前端能给出正确提示。

### 4. 异步任务会静默丢弃

`WorkerPool.Submit` 无返回值，队列满时只打一行日志。于是"预约创建成功但通知事件丢失"会无声发生。

**修复**：`Submit` 返回 `bool`，调用方在入队失败时降级为同步发布。

### 5. 消费端的幂等与重试互相冲突（含一处必然 panic）

接入真实 RabbitMQ 后暴露三个叠加问题：

- **消费者必然 panic**：`d.Headers["x-retry-count"] = ...` 在消息没有自定义头时是向 nil map 赋值，
  直接 `panic: assignment to entry in nil map`，**消费者进程整个退出**，
  之后消息在队列里堆积无人消费（实测队列显示 `消息=3 消费者=0`）。
- **幂等标记阻断重试**：`SetNX(msg:idempotent:xxx, "1", 0)` 写在**发送之前**且**永不过期**。
  发送失败、消息被重投后，幂等检查命中直接 `Ack` —— 消息被静默丢弃，重试从未发生。
- **重试计数传不回去**：修改 `d.Headers` 只改了本地结构体副本，**不会随 `Nack(requeue=true)` 重投带回**，
  所以重试计数恒为 0，"最多重试 3 次"从未生效，且 requeue 会立即重投形成忙循环。

**修复**：幂等改为"处理前查、成功后写"并设 7 天过期；重试改为**重新发布一条带递增 header 的消息**
（不依赖 Nack 重投），重试副本排到队尾，退避由队列顺序自然形成，不阻塞消费循环。

验证结果（注入 `booking_id=55`）：

```
[主队列] 通知失败（第 1/3 次），重新入队重试 booking_id=55
[主队列] 通知失败（第 2/3 次），重新入队重试 booking_id=55
[主队列] 通知失败（第 3/3 次），重新入队重试 booking_id=55
[主队列] 通知彻底失败 booking_id=55
死信队列 booking.created.dlq 消息=1
数据库 notification_logs: booking_id=55 status=failed retry_count=3
```

另外修复了发布确认通道泄漏：原实现每次 `Publish` 都新建 `NotifyPublish` 通道却从不注销，
长时间运行持续泄漏监听器；而"每次新建 + 立即注销"又会让确认信号收不到 ——
实测出现"重试发布失败：等待 Broker Confirm 超时"但消息其实已成功入队。
改为初始化时注册唯一确认通道，发布前排空残留确认避免串台。

### 6. 服务配置无法注入容器

配置文件里写的是 `127.0.0.1`，而容器内 MySQL/Redis/RabbitMQ 是独立的服务名；同时 `docker-compose.yml` 的 `CONFIG_PATH` 指向 `/app/config/config.yaml`，Dockerfile 却把配置拷到 `/config/config.yaml`，**路径对不上导致容器启动即失败**。

**修复**：开放全部地址类环境变量（`DB_HOST`、`REDIS_ADDR`、`RABBITMQ_URL` 等），Dockerfile 与 compose 的路径统一到 `/app/config/config.docker.yaml`，并新增 `Config.Validate()` 做启动期校验。

### 7. 没有任何健康检查

Redis 或 RabbitMQ 挂掉时服务只打一条警告日志继续运行，而防超卖、异步通知其实已经失效，外部完全看不出来。

**修复**：新增 `/healthz`（存活，不查下游，避免依赖故障引发无意义重启）与 `/readyz`（就绪，真实检查 MySQL 与 Redis，任一不可用返回 503 并给出各依赖耗时）。

---

## 架构

```
                    ┌─────────────────────────────────────────┐
   商家管理端 ──────▶│              Go 后端 (:8080)             │
   顾客预约页        │  ┌───────────────────────────────────┐  │
   (Vue3 + TS)      │  │ Router → Middleware → Handler      │  │
                    │  │   CORS / JWT / 幂等 / 令牌桶限流     │  │
                    │  └───────────────┬───────────────────┘  │
                    │                  ▼                      │
                    │  ┌───────────────────────────────────┐  │
                    │  │ Service（业务逻辑）                 │  │
                    │  │  · 预约创建：Lua 原子占槽 + 唯一索引 │  │
                    │  │  · 状态流转：同步维护两侧时段占用    │  │
                    │  └───────┬───────────────┬───────────┘  │
                    └──────────┼───────────────┼──────────────┘
                               │               │
              ┌────────────────▼──┐   ┌────────▼─────────┐
              │   MySQL 8          │   │   Redis 7        │
              │  · uk_active_slot  │   │  · 时段锁 + TTL  │
              │    活跃预约互斥     │   │  · 令牌桶限流    │
              │  · 业务数据         │   │  · 消息幂等标记  │
              └────────────────────┘   └──────────────────┘
                               ▲
                               │ 发布 booking.created
                    ┌──────────┴──────────┐
                    │  RabbitMQ            │
                    │  主队列 + 死信队列    │
                    └──────────┬──────────┘
                               │ 消费
                    ┌──────────▼──────────┐
                    │  Consumer (:无端口)  │
                    │  · 幂等检查          │
                    │  · 失败重试 → 死信   │
                    │  · WebSocket 推送    │
                    └─────────────────────┘
```

### 时段占用的一致性设计

时段占用同时存在于两个地方，**必须一起维护才不会出现不一致**：

| 位置 | 作用 | 释放方式 |
|------|------|----------|
| Redis `slot:{tenant}:{date}:{time}` | 主路径，拦截并发抢占 | token 归属校验后删除 |
| MySQL `bookings.active_slot_key` | 兜底，Redis 不可用时仍保证互斥 | 置 `NULL` |

进入非活跃态（`cancelled`/`no_show`/`completed`）时两者都要释放。单条更新走 `UpdateStatus`，批量更新走 `BatchUpdateStatus`——**原实现的批量路径完全没有释放逻辑**，导致批量取消后时段在两侧都仍被占用。

### 目录结构

```
scheduling-saas/
├── backend/
│   ├── cmd/
│   │   ├── server/         # HTTP 服务入口
│   │   ├── consumer/       # RabbitMQ 消费者（通知 + WebSocket 推送）
│   │   ├── seed/           # 测试数据填充
│   │   └── stress/         # 压测工具
│   ├── internal/
│   │   ├── config/         # 配置加载 + 环境变量覆盖 + 校验
│   │   ├── database/       # MySQL / Redis 初始化 + 时段约束迁移
│   │   ├── dto/            # 请求/响应结构
│   │   ├── handler/        # HTTP 处理层
│   │   ├── health/         # 健康检查与就绪探针
│   │   ├── middleware/     # CORS / JWT / 幂等 / 令牌桶限流
│   │   ├── model/          # GORM 模型
│   │   ├── router/         # 路由注册
│   │   └── service/        # 业务逻辑
│   └── pkg/
│       ├── errcode/        # 业务错误码
│       ├── jwt/            # JWT 签发与解析
│       ├── lock/           # 时段锁（Lua：占槽 / 释放 / 确认）
│       ├── logger/         # 日志
│       ├── metrics/        # 压测指标采集
│       ├── mq/             # RabbitMQ 封装（主队列 + 死信）
│       ├── ratelimit/      # 令牌桶（Lua）
│       ├── response/       # 统一响应格式
│       ├── worker/         # goroutine 工作池
│       └── ws/             # WebSocket Hub
├── frontend/               # Vue3 + TypeScript + Tailwind
├── scripts/
│   └── integration-test.ps1  # 接口集成测试（含防超卖/取消重订用例）
├── docker-compose.yml
└── README.md
```

---

## 快速开始

### 方式一：Docker Compose（推荐）

```bash
# 前端产物需要预先构建，否则 nginx 挂载的是空目录
cd frontend && npm ci && npm run build && cd ..

docker compose up -d --build
curl http://localhost:8080/readyz
```

宿主机端口刻意避开本机常用端口，避免与已安装的 MySQL/Redis 冲突：

| 服务 | 宿主机端口 | 说明 |
|------|-----------|------|
| backend | 8080 | HTTP API |
| frontend | 3333 | 管理端页面 |
| mysql | 3307 | 映射到容器 3306 |
| redis | 6380 | 映射到容器 6379 |
| rabbitmq | 5672 / 15672 | 15672 是管理台 |

### 方式二：本地运行

前置条件：Go 1.26+、MySQL 8、Redis 7、RabbitMQ 3。

```bash
# 1. 创建数据库
mysql -uroot -p -e "CREATE DATABASE scheduling_saas CHARACTER SET utf8mb4;"

# 2. 按实际环境修改 backend/config/config.yaml

# 3. 启动服务（会自动建表并执行时段约束迁移）
cd backend
go run ./cmd/server

# 4. 另开终端启动消费者（通知链路）
go run ./cmd/consumer

# 5. 可选：填充测试数据
go run ./cmd/seed
```

**环境变量覆盖**（优先级高于配置文件，容器部署时使用）：

```bash
DB_HOST=mysql REDIS_ADDR=redis:6379 RABBITMQ_URL=amqp://guest:guest@rabbitmq:5672/ \
  go run ./cmd/server
```

可覆盖项：`SERVER_PORT` `SERVER_MODE` `DB_HOST` `DB_PORT` `DB_USER` `DB_PASSWORD` `DB_NAME` `REDIS_ADDR` `REDIS_PASSWORD` `REDIS_DB` `RABBITMQ_URL` `JWT_SECRET` `JWT_EXPIRE_HOURS`

`CONFIG_PATH` 指定配置文件路径，未设置时按 `config/config.yaml` → `../config/config.yaml` → `../../config/config.yaml` 顺序查找。

> **仓库里的口令与密钥只是本地开发占位值**（`DB_PASSWORD` 默认 `123456`，`JWT_SECRET` 默认
> `dev-only-change-me`）。任何非本地环境都必须用环境变量覆盖这两项——把固定字符串当 JWT 签名
> 密钥等于把私钥公开在仓库里。压测工具的清理逻辑也从同一份配置读连接信息，源码里不含口令。

### 方式三：Windows 本机运行（本机已装 RabbitMQ 时的做法）

本机已有 `D:\RabbitMQ\rabbitmq_server-3.13.7` 与 `D:\otp\ErlangOTP`，但 **RabbitMQ 依赖 Erlang，必须显式设置环境变量才能启动**（未设置时报 `ERLANG_HOME is not recognized` 之类的错误）。

```bat
set ERLANG_HOME=D:\otp\ErlangOTP
set RABBITMQ_HOME=D:\RabbitMQ\rabbitmq_server-3.13.7
set RABBITMQ_BASE=D:\RabbitMQ\data
set PATH=%ERLANG_HOME%\bin;%RABBITMQ_HOME%\sbin;%PATH%
"%RABBITMQ_HOME%\sbin\rabbitmq-plugins.bat" enable rabbitmq_management
"%RABBITMQ_HOME%\sbin\rabbitmq-server.bat"
```

管理台：<http://localhost:15672>（guest / guest）。

`D:\RabbitMQ\data\rabbitmq.conf` 中配置了两项：
- `disk_free_limit.relative = 0.0001` —— **降低磁盘告警阈值**。
  RabbitMQ 默认在剩余空间低于 50MB 时进入告警状态，而**告警状态下会阻塞所有发布操作**。
  本机 C 盘可用空间偏低，实测启动时出现 `disk_almost_full` 告警，
  导致 `booking.created` 事件发不出去。这是开发机容量问题而非代码缺陷，
  但必须先解除告警才能验证通知链路。
- `management.tcp.port = 15672` —— 启用管理台。

> 排查提示：`rabbitmqctl alarms` 与 `rabbitmqctl listeners` 这两个子命令在 3.13 中不存在，
> 应改用 `rabbitmqctl status` 查看 `Free disk space` 与告警信息。

---

## 接口一览

统一响应格式 `{"code":0,"message":"success","data":{...}}`，`code` 非 0 表示业务失败。

### 运维

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/healthz` | 存活探针，不检查下游依赖 |
| GET | `/readyz` | 就绪探针，检查 MySQL 与 Redis，异常返回 503 |

### 认证

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/auth/register` | 租户注册（`name` `email` `password` `slug`） |
| POST | `/api/v1/auth/login` | 租户登录，返回 JWT |

### 公开预约（无需登录）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/book/:slug` | 公开预约页（商户信息 + 服务列表） |
| POST | `/api/v1/book/:slug/booking` | 提交预约（令牌桶限流） |
| GET | `/api/v1/tenants` | 商户列表 |
| GET | `/api/v1/tenants/:slug` | 商户详情 |

预约请求体：

```json
{
  "service_item_id": 1,
  "customer_name": "张三",
  "customer_phone": "13800000000",
  "customer_email": "z@example.com",
  "book_date": "2026-10-01",
  "book_time": "10:00"
}
```

`book_date` 必须 10 位（`YYYY-MM-DD`），`book_time` 必须 5 位（`HH:MM`）。

### 客户（需客户 JWT）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/customer/register` | 客户注册 |
| POST | `/api/v1/customer/login` | 客户登录 |
| GET | `/api/v1/customer/bookings` | 我的预约 |
| POST | `/api/v1/customer/bookings` | 以登录身份预约 |

### 商家管理端（需租户 JWT）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/dashboard/full` | 仪表盘 |
| GET | `/api/v1/bookings` | 预约列表（筛选 + 分页） |
| GET | `/api/v1/bookings/:id` | 预约详情 |
| PUT | `/api/v1/bookings/:id/status` | 更新状态（取消会释放时段） |
| POST | `/api/v1/bookings/batch-status` | 批量更新状态 |
| GET/POST/PUT/DELETE | `/api/v1/services` | 服务项目管理 |
| GET/PUT | `/api/v1/settings` | 店铺设置 |
| GET/POST/DELETE | `/api/v1/working-hours` | 工作时间 |
| GET | `/api/v1/ws` | WebSocket（token 走 query 参数） |

预约状态机：

```
pending ──▶ confirmed ──▶ completed
   │            │
   └────────────┴──────▶ cancelled    (释放时段)
                │
                └──────▶ no_show      (释放时段)
```

**只有 `pending` 与 `confirmed` 占用时段**，其余状态必须释放。

---

## 测试

### 接口集成测试（推荐）

覆盖健康检查、认证、预约、时段冲突、**取消后重新预约**、**并发防超卖**、批量更新、限流。

```powershell
# 先确保 MySQL / Redis / RabbitMQ 已启动，后端已运行
powershell -ExecutionPolicy Bypass -File scripts\integration-test.ps1

# 自定义地址与并发数
powershell -ExecutionPolicy Bypass -File scripts\integration-test.ps1 -BaseUrl http://localhost:8080 -Concurrency 100
```

脚本会打印每条用例的通过/失败，并返回退出码（0=全部通过）。当前实测 **32 项断言全部通过**：

```
7. 【核心】取消后时段必须能被重新预约
   [PASS] 取消后同一时段可重新预约（原实现此处必然失败）
8. 【核心】并发抢同一时段，只能有 1 个成功
   并发数: 30   结果: 成功=1  时段占用=3  限流429=26  其它=0
   [PASS] 并发抢占下恰好 1 个成功（防超卖）
   [PASS] 数据库中该时段仅 1 条活跃预约
10. 限流
   快速连发 12 次下单: 成功=3  429=9
```

> **两个容易踩的坑**（都已在脚本中处理，自行改脚本时注意）：
> 1. 脚本必须保存为 **UTF-8 with BOM**。Windows PowerShell 5.1 会把无 BOM 的 UTF-8
>    当作 ANSI 读取，中文字符串乱码后连语法解析都会失败。
> 2. 限流中间件只挂在 `POST /book/:slug/booking`（下单）。
>    `GET /book/:slug`（公开页）没有限流中间件，用它验证限流会得出"限流失效"的错误结论。

### 单元测试

```bash
cd backend
go test ./...
go vet ./...
```

### 验证消息重试与死信

`cmd/consumer` 的 `simulateSend` 会对 `bookingID % 5 == 0` 的预约造失败，用于验证重试链路。
可注入一条消息直接验证：

```powershell
$auth = [Convert]::ToBase64String([Text.Encoding]::ASCII.GetBytes("guest:guest"))
$payload = @{
  properties = @{ content_type = "application/json"; delivery_mode = 2; message_id = "retry-test" }
  routing_key = "booking.created"
  payload = (@{ type="created"; booking_id=55; tenant_id=1; customer_name="重试测试"
                service_name="洗牙"; book_date="2026-10-01"; book_time="09:00"
                status="pending"; msg_id="retry-test" } | ConvertTo-Json -Compress)
  payload_encoding = "string"
} | ConvertTo-Json -Depth 5
Invoke-RestMethod -Method POST -Headers @{Authorization="Basic $auth"; "Content-Type"="application/json"} `
  -Uri 'http://localhost:15672/api/exchanges/%2F/booking.events/publish' -Body $payload
```

预期在消费者日志看到三次重试后转入死信，且数据库中留下失败记录：

```
[主队列] 通知失败（第 1/3 次），重新入队重试 booking_id=55
[主队列] 通知失败（第 2/3 次），重新入队重试 booking_id=55
[主队列] 通知失败（第 3/3 次），重新入队重试 booking_id=55
[主队列] 通知彻底失败 booking_id=55
```

### 压测

项目自带压测工具，支持三种模式：

```bash
cd backend
go run ./cmd/stress -slug <商户slug> -mode step      # 阶梯压测
go run ./cmd/stress -slug <商户slug> -mode same -c 1000   # 全部抢同一时段（测防超卖）
go run ./cmd/stress -slug <商户slug> -mode random -c 1000 # 每人随机时段（测吞吐）
go run ./cmd/stress -slug <商户slug> -mode clean     # 清理测试数据
```

结果输出为 JSON 报告，含 QPS、p50/p99 延迟、成功率、限流数。

> **读压测报告时要注意**：`qps` 是"总请求数 ÷ 耗时"，**把错误响应也算作吞吐**。
> 判断结果必须同时看 `success` / `rejected` / `rate_limited` / `errors` 四项。
> 仓库中旧报告 `stress-report-dentist-*.json` 的 `errors` 占绝大多数
> （并发 1000 时 success=1、errors=730），说明当时请求大量失败，
> 那些 QPS 数字没有参考价值。

---

## 已知限制

1. **一个时段只允许一条活跃预约**：时长（`duration_minutes`）目前仅作展示，不参与排期计算，不支持同一时段并行多个不同服务。
2. **无认证限流**：管理端接口未做限流，仅公开预约接口有令牌桶。
3. **限流按秒取整**：令牌桶 Lua 用整数秒计算补充量，低于 1 次/秒的速率会失真。
4. **Redis 故障时限流失效**：`ratelimit.Allow` 出错时中间件忽略错误放行（fail-open），属于可用性优先的取舍。
5. **通知是模拟的**：`cmd/consumer` 的 `simulateSend` 按 `bookingID % 5 == 0` 造失败，用于演示重试与死信，未接真实短信网关。
6. **JWT 无法主动失效**：没有 token 黑名单，登录态只能等过期。
7. **未实现预约时长占位**：占用的粒度为"时:分"，不校验与前一时段是否重叠。
8. **删除商户不级联**：商户删除后其服务项与预约记录保留。

## 后续计划

- [ ] 按服务时长计算连续时段占用（避免 10:00-30min 与 10:15 冲突）
- [ ] 商户端接口限流
- [ ] JWT 黑名单 / 刷新令牌
- [ ] 预约提醒定时任务（提前 24 小时通知）
- [ ] 前端管理端补齐设置页与工作时间页
- [ ] 接入真实短信服务商
