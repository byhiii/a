# ───── 构建阶段 ─────
FROM golang:1.26-alpine AS builder

WORKDIR /build

# 1. 先复制依赖文件（利用 Docker 缓存层）
COPY go.mod go.sum ./
RUN go mod download

# 2. 再复制源码 + 构建
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /server ./cmd/server/ && \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /consumer ./cmd/consumer/

# ───── 运行阶段（最小镜像）─────
FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /server /server
COPY --from=builder /consumer /consumer
COPY --from=builder /build/config/config.yaml /config/config.yaml

ENV CONFIG_PATH=/config/config.yaml

EXPOSE 8080
CMD ["/server"]
