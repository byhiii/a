# ───── 构建阶段 ─────
FROM golang:1.26-alpine AS builder

WORKDIR /build

# 1. 先复制依赖文件（利用 Docker 缓存层：go.mod/go.sum 未变时复用依赖层）
COPY go.mod go.sum ./
RUN go mod download

# 2. 再复制源码 + 构建（-trimpath 去掉构建机路径）
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /server ./cmd/server/ && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /consumer ./cmd/consumer/ && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /seed ./cmd/seed/

# ───── 运行阶段 ─────
# 用 alpine 而不是 scratch：健康检查需要 sh/wget 这类可执行文件，
# scratch 镜像里什么都没有，HEALTHCHECK 无法工作。
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata wget && \
    adduser -D -u 10001 appuser

WORKDIR /app

COPY --from=builder /server /app/server
COPY --from=builder /consumer /app/consumer
COPY --from=builder /seed /app/seed

# 配置统一放 /app/config，与 docker-compose 的 CONFIG_PATH 保持一致。
# 此前 Dockerfile 拷到 /config/config.yaml，而 compose 里配的是
# /app/config/config.yaml，路径不一致导致容器启动即失败。
COPY config/ /app/config/

ENV CONFIG_PATH=/app/config/config.docker.yaml

# 以非 root 运行
USER appuser

EXPOSE 8080

# 存活探针走 /healthz（不检查下游依赖，避免依赖故障引发无意义重启）
HEALTHCHECK --interval=15s --timeout=5s --start-period=20s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1

ENTRYPOINT ["/app/server"]
