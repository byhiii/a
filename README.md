# 多租户在线预约调度 SaaS

> 类似 Calendly / 腾讯会议预约 —— 牙医、教练、律师等商家注册后生成公开预约链接，客户在线预约。
>
> 技术栈：**Go 1.26 + Gin + GORM + MySQL + Redis + RabbitMQ + WebSocket + Vue3 + TypeScript + Tailwind**

---

## 一、项目起源与技术选型

### 1.1 项目背景

需要一个有真实业务价值的项目，覆盖主流后端技术栈，体现高并发场景下的工程能力。

### 1.2 技术栈选型决策

| 技术 | 为什么选 | 不选什么 |
|------|---------|---------|
| **Go 1.26** | 协程轻量，适合 I/O 密集场景，性能高 | Java（太重）、Python（性能不够） |
| **Gin** | Go 最主流 HTTP 框架，性能高，文档多 | Echo、Fiber（生态不如 Gin） |
| **GORM** | Go ORM 首选，自动迁移开发快 | sqlx（手写 SQL 多）、ent（太复杂） |
| **MySQL 8.0** | GORM 原生支持，ACID 事务保障 | PostgreSQL（本地环境配置复杂） |
| **Redis 7** | 原子锁、令牌桶、缓存、幂等都要用 | 无替代品 |
| **RabbitMQ** | 成熟的消息中间件，Topic 交换机灵活 | Kafka（太重，不需要日志存储） |
| **WebSocket** | 管理端实时推送新预约 | SSE（单向）、轮询（浪费资源） |
| **Vue3 + TS** | 前端主流，组合式 API 比 Options API 更干净 | React（学习成本更高）、模板（无科技感） |
| **Tailwind** | 自定义设计自由度高，不需要 UI 库约束 | Element Plus（千篇一律） |

### 1.3 项目目标

- 多租户（商家）注册后，生成公开预约链接
- 客户无需注册即可预约，注册后可查看预约历史
- 所有租户共享系统，数据天然隔离（tenant_id）
- 高并发下时段抢占不超卖（Redis Lua 原子锁）
- 异步通知不丢不重（RabbitMQ Confirm + 幂等 + 死信）
- 限流保护 API（令牌桶多租户差异化）

---

## 二、架构演进（0→1 全过程）

### 阶段一：单体 CRUD（基础功能）

**目标：让预约流程跑通。**

```
handler → service → model → GORM → MySQL
```

先画数据表：

```
tenants          → 商家（牙医、教练、律师…）
services         → 服务项目（洗牙、科目二、钢琴课…）
working_hours    → 工作时间（周一 9:00-18:00）
bookings         → 预约记录（客户选时间下单）
customers        → 注册客户（可查预约历史）
tenant_settings  → 店铺设置（限流参数、自动确认、文案）
notification_logs → 通知发送记录
```

**代码结构：**

```
backend/
├── cmd/server/main.go        ← 入口，启动服务
├── internal/
│   ├── config/               ← 配置加载
│   ├── database/             ← MySQL 连接
│   ├── model/                ← GORM 模型
│   ├── dto/                  ← 请求/响应结构体
│   ├── service/              ← 业务逻辑
│   ├── handler/              ← HTTP 处理器
│   ├── middleware/           ← 中间件
│   └── router/               ← 路由注册
└── pkg/
    ├── errcode/              ← 业务错误码
    ├── response/             ← 统一响应格式
    └── jwt/                  ← JWT 管理器
```

**演进起点：** 完成基础数据模型与接口，下一步解决同一时段的并发占槽问题。

### 阶段二：引入 Redis + Lua（防超卖核心）

**发现场景：** 两个客户同时预约牙医 10:00 的洗牙，系统会都成功。同一时段超卖。

**解决方案：Redis Lua 原子占槽**

```lua
-- 检查并占用：Redis 单线程执行此脚本，GET+SET 不可中断
local current = redis.call('GET', key)
if current then return 0 end         -- 已被占
redis.call('SET', key, ARGV[1], 'EX', ARGV[2])
return 1                             -- 抢占成功
```

**降级策略：** Redis 宕机 → MySQL 唯一索引 `uk_slot(tenant_id, book_date, book_time)` 兜底

**验证：** 压测脚本 3000 并发打同一个时段，只有 1 人成功。

### 阶段三：接入 RabbitMQ（异步通知）

**场景：** 客户预约后需要发短信/邮件通知商家。如果在请求里同步发，接口 RT 会变长，且发短信失败会导致预约失败。

**方案：**

```
预约成功
  → Worker Pool（8 个 goroutine，队列 1024）
    → RabbitMQ Topic 交换机（booking.events）
      → booking.created 队列
        → Consumer 消费
          ├─ 模拟短信发送（20% 失败模拟）
          │   ├─ 重试 < 3 次 → NACK 重入队列
          │   └─ 重试 ≥ 3 次 → 死信交换机 → booking.created.dlq
          ├─ NotificationLog 写入 MySQL
          └─ WebSocket 推送到管理端仪表盘
```

**MQ 可靠性：**
- 生产者 Confirm 模式：`channel.Confirm()` + 等待 `NotifyPublish`
- 消费者手动 ACK：处理成功才 `d.Ack()`，失败 `d.Nack()`
- 幂等消费：`Redis SETNX msg_id` 24h 去重
- 死信队列：`booking.created.dlq` 绑定死信交换机，记录失败原因

### 阶段四：令牌桶限流（API 保护）

**场景：** 恶意用户 1 秒刷 10000 次预约接口。

**方案：Redis 令牌桶 Lua**

```lua
-- 每个租户独立令牌桶，按配置填充
local tokens = redis.call('HGET', key, 'tokens') or capacity
local lastRefill = redis.call('HGET', key, 'last_refill') or now
tokens = math.min(capacity, tokens + (now - lastRefill) * rate)
if tokens < 1 then return -1 end    -- 拒绝
tokens = tokens - 1
HSET key tokens/last_refill
return tokens
```

**多租户差异化：**
- 公开接口（无登录）：按 IP 限流，容量 3，速率 1/s
- 管理端：从 TenantSetting 读配置，Redis 缓存 5min，MySQL 兜底

### 阶段五：WebSocket 实时推送

**场景：** 商家管理端需要实时看到新预约，不能等刷新页面。

**方案：gorilla/websocket Hub**

```
WebSocket Hub（按 tenantID 分组）
  ├─ Register(tenantID, conn)
  ├─ Unregister(tenantID, conn)
  └─ BroadcastToTenant(tenantID, msg)

Consumer 处理完通知后 → Hub.BroadcastToTenant → 管理端仪表盘弹 Toast
```

### 阶段六：全局幂等中间件

**场景：** 用户手抖点了两次"确认预约"，发了两个请求。

**方案：**

```
客户端 Header: X-Idempotency-Key: uuid
  → Redis SETNX idempotent:{key}:{bodyHash} 5min
    → 存在 → 409 "请勿重复提交"
    → 不存在 → 放行
    → Redis 挂了 → 降级放行
```

### 阶段七：工程化

**1. Zap 分级日志**

```go
logger.Info("预约创建", zap.Uint("booking_id", id), zap.String("status", "pending"))
logger.Error("Redis 异常", zap.Error(err))
```

**2. Worker Pool（防 goroutine 泄漏）**

```go
pool := worker.NewPool(size=8, queue=1024)
pool.Submit(func() { /* 异步任务 */ })
pool.Shutdown() // 优雅关闭
```

**3. MySQL 连接池**

```go
sqlDB.SetMaxOpenConns(200)  // 最大连接数
sqlDB.SetMaxIdleConns(50)   // 最大空闲
```

**4. Redis 连接池**

```go
redis.NewClient(&redis.Options{
    PoolSize: 100,
    MinIdleConns: 10,
    MaxRetries: 2,
})
```

**5. Docker 多阶段构建**

```dockerfile
FROM golang:1.26-alpine AS builder
COPY go.mod go.sum ./ && go mod download
COPY . . && go build -ldflags="-s -w" -o /server ./cmd/server/

FROM scratch
COPY --from=builder /server /server
CMD ["/server"]
# 最终镜像约 20MB
```

---

## 三、数据模型

```
tenants: id, name, email, password, slug, description
customers: id, name, email, password, phone
services: id, tenant_id, name, description, duration_minutes, price, is_active
working_hours: id, tenant_id, day_of_week, start_time, end_time, is_active
bookings: id, tenant_id, service_item_id, customer_id, customer_name/phone/email,
          book_date, book_time, end_time, status(pending/confirmed/completed/cancelled/no_show),
          remark, cancel_reason, version

tenant_settings: id, tenant_id, auto_confirm, cancel_before_hours,
                 booking_page_title, thank_you_message,
                 rate_limit_capacity, rate_limit_rate
notification_logs: id, booking_id, type(sms/email), status, retry_count, error_msg
```

---

## 四、完整 API 清单

### 公开（无需登录）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/auth/register | 租户注册 |
| POST | /api/v1/auth/login | 租户登录 |
| GET | /api/v1/book/:slug | 公开预约页信息 |
| POST | /api/v1/book/:slug/booking | 客户提交预约 |
| GET | /api/v1/tenants | 公开租户列表 |
| GET | /api/v1/tenants/:slug | 租户详情+服务 |

### 客户（需 JWT）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/customer/register | 客户注册 |
| POST | /api/v1/customer/login | 客户登录 |
| GET | /api/v1/customer/bookings | 我的预约列表 |
| POST | /api/v1/customer/bookings | 客户创建预约 |

### 管理端（需 JWT）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/dashboard/full | 仪表盘全量数据 |
| GET | /api/v1/bookings | 预约列表（筛选+分页） |
| GET | /api/v1/bookings/:id | 预约详情 |
| PUT | /api/v1/bookings/:id/status | 更新预约状态 |
| POST | /api/v1/bookings/batch-status | 批量更新状态 |
| GET | /api/v1/customers | 客户列表（聚合） |
| GET | /api/v1/customers/bookings | 某客户预约历史 |
| CRUD | /api/v1/services | 服务管理 |
| POST/GET/DELETE | /api/v1/working-hours | 工作时间管理 |
| GET/PUT | /api/v1/settings | 店铺设置 |
| GET | /api/v1/ws | WebSocket 连接 |

---

## 五、请求全链路流程

```
客户提交预约 POST /api/v1/book/:slug/booking
  │
  ├─ [幂等中间件] Redis SETNX (X-Idempotency-Key)
  │    重复 → 409 "请勿重复提交"
  │    新请求 → 放行
  │
  ├─ [限流中间件] Redis 令牌桶 Lua
  │    公开接口按 IP 限流 (cap=3, rate=1)
  │    管理端按租户配置 (Redis 缓存 5min)
  │    超限 → 429 "请求太频繁"
  │
  ├─ [参数校验] ShouldBindJSON + validate tag
  │    无效 → 400 错误
  │
  ├─ [业务逻辑] BookingService.CreateBooking
  │    │
  │    ├─ Redis Lua 原子占 slot:{tenant}:{date}:{time}
  │    │    成功 → TTL 30s 临时锁
  │    │    失败 → 400 "已被抢占"
  │    │    Redis 异常 → MySQL 唯一索引 uk_slot 降级
  │    │
  │    ├─ MySQL INSERT booking
  │    │    成功 → ConfirmSlot (TTL 延长 24h)
  │    │    失败 → ReleaseSlot
  │    │
  │    └─ Worker Pool → RabbitMQ Publish booking.created
  │          │
  │          └─ Consumer (独立进程)
  │                ├─ Redis 幂等 (msg_id, 24h TTL)
  │                ├─ 模拟通知 (失败重试 3 次 → DLQ)
  │                ├─ NotificationLog 入库
  │                └─ WebSocket → 管理端仪表盘实时弹窗
  │
  └─ 返回 201 { "message": "预约成功" }
```

---

## 六、高并发设计

### 1. Redis Lua 原子占槽

```
问题：同一时段多人并发预约 → 超卖
方案：Redis 单线程执行 Lua，GET+SET 原子操作
验证：3000 并发打同一时段 → 1 成功 2999 拒绝，零超卖

降级：Redis 宕机 → MySQL 唯一索引 (tenant_id+date+time)
```

### 2. 限流保护

```
问题：恶意刷接口、突发流量
方案：令牌桶算法，Redis Lua 实现
       公开 IP: cap=3, rate=1/s
       管理端: 按租户配置，Redis 缓存 5min
       
兜底：分布式(IP)+本地(令牌桶) 双层，单层失效另一层仍工作
```

### 3. MQ 可靠消息

```
问题：异步通知可能丢失、重复
方案：
  生产者 Confirm → 等待 broker 确认
  消费者手动 ACK → 失败 NACK 重试
  幂等 Redis SETNX → 24h 去重
  死信队列 DLQ → 重试 3 次后落库
```

### 4. 连接池配置

```
MySQL: MaxOpen=200, MaxIdle=50, MaxLifetime=1h
Redis: PoolSize=100, MinIdleConns=10
HTTP Client: MaxConnsPerHost=500, KeepAlive=30s
Worker Pool: 8 workers, queue 1024
```

---

## 七、性能测试

### 单机压测数据（Windows 笔记本 + Docker 基础服务）

```
阶梯压测（stepping 1000→3000→5000→8000）:

并发数       QPS     成功   Redis拒  限流  P50(ms)  P99(ms)
1000       7629     1      2       260    34      127
3000       9515     0      0       229    32      311
5000       9375     1      3       259    33      519
8000       9405     1      1       310    33      828

结论：
✅ 零超卖（所有阶段成功=1 或 0）
✅ 限流有效（每阶段 200-450 被限流）
✅ 服务器处理 P50 ≈ 33ms
⚠️ 大量“连接错误”是压测客户端的瓶颈，不是服务器的
```

### 压测工具

```bash
# 阶梯压测（自动 1000→3000→5000→8000 + JSON 报告）
go run cmd/stress/main.go dentist step

# 单次防超卖测试
go run cmd/stress/main.go dentist 3000 500 same

# 吞吐测试
go run cmd/stress/main.go dentist 5000 500 random

# 清理测试数据
go run cmd/stress/main.go dentist clean
```

### 测试覆盖

```
15 个单元测试：JWT(4) + 错误码(3) + Worker Pool(4) + Handler(4)
测试范围：JWT 生成/解析/过期、错误码完整性、Worker Pool 并发/panic恢复、Handler 参数校验
```

---

## 八、项目结构

```
scheduling-saas/
├── backend/
│   ├── cmd/
│   │   ├── server/          ← 主服务入口
│   │   ├── consumer/        ← RabbitMQ 消费者
│   │   ├── seed/            ← 种子数据
│   │   └── stress/          ← 并发压测
│   ├── internal/
│   │   ├── config/          ← 配置加载（多路径自动查找）
│   │   ├── database/        ← MySQL + Redis 连接池
│   │   ├── dto/             ← 数据传输 + Model→DTO 转换
│   │   ├── handler/         ← HTTP 处理器
│   │   ├── middleware/      ← 幂等/限流/认证/CORS/日志
│   │   ├── model/           ← 8 张数据表
│   │   ├── router/          ← 路由注册
│   │   └── service/         ← 业务逻辑
│   └── pkg/
│       ├── errcode/         ← 业务错误码
│       ├── jwt/             ← 统一 JWT 管理器
│       ├── lock/            ← Redis Lua 原子占槽
│       ├── logger/          ← Zap 结构化日志
│       ├── metrics/         ← 压测指标收集
│       ├── mq/              ← RabbitMQ (Confirm + DLQ)
│       ├── ratelimit/       ← 令牌桶限流
│       ├── response/        ← 统一响应格式
│       ├── worker/          ← Goroutine 工作池
│       └── ws/              ← WebSocket Hub
├── frontend/
│   └── src/
│       ├── api/             ← 8 个模块，全类型安全
│       ├── components/      ← 侧边栏 + 粒子动画
│       ├── router/          ← 双角色路由守卫
│       ├── stores/          ← Pinia 状态管理
│       ├── utils/           ← Toast + 格式化
│       └── views/           ← 11 个页面
├── docker-compose.yml        ← 一键编排
└── README.md
```

---

## 九、快速启动

### 传统方式（开发推荐）

```bash
# 1. 启动基础服务（MySQL / Redis / RabbitMQ）
docker compose up -d mysql redis rabbitmq

# 2. 初始化种子数据
cd backend && go run cmd/seed/main.go

# 3. 启动后端 API
cd backend && go run cmd/server/main.go

# 4. 启动消息消费者（另开终端）
cd backend && go run cmd/consumer/main.go

# 5. 启动前端（另开终端）
cd frontend && npm run dev
```

### Docker 全量启动

```bash
cd frontend && npm install && npm run build && cd ..
docker compose up -d
docker exec scheduling-backend /app/seed
```

## 十、访问

| 地址 | 用途 |
|------|------|
| http://localhost:3333 | 管理端（注册/登录后使用） |
| http://localhost:3333/#/book/dentist | 公开预约页 |
| http://localhost:3333/#/tenants | 客户浏览服务商 |
| http://localhost:3333/#/customer/login | 客户登录 |
| http://localhost:15672 | RabbitMQ 管理（guest/guest） |

### 测试账号（密码 123456）

| 邮箱 | Slug | 行业 |
|------|------|------|
| zhang@test.com | dentist | 牙科诊所 |
| li@test.com | driving | 驾校教练 |
| wang@test.com | piano | 钢琴老师 |
| chen@test.com | lawyer | 法律咨询 |
| sun@test.com | psy | 心理咨询 |
| liu@test.com | fitness | 健身教练 |

---

## 十一、常见技术问题

| 问题 | 说明 |
|------|------|
| **防超卖** | Redis Lua 原子占槽，单线程执行 GET+SET。3000 并发实测零超卖。Redis 挂了降级 MySQL 唯一索引 |
| **消息可靠性** | 生产者 Confirm + 持久化，消费者手动 ACK，失败重试 3 次进死信队列。Redis SETNX 幂等 24h 去重 |
| **限流** | 令牌桶算法，Redis Lua 实现。公开 IP 限流 3/s，管理端按租户配置。支持突发流量 |
| **多租户隔离** | 所有 SQL 都带 `tenant_id` 条件，中间件从 JWT 解析当前租户 |
| **压测** | 阶梯压测 1000→3000→5000→8000，JSON 报告自动导出。可验证零超卖、限流有效性、RT 分布 |
