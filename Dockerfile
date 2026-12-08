# syntax=docker/dockerfile:1

# ---------- 前端构建 ----------
FROM node:20-alpine AS web-builder
WORKDIR /app/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

# ---------- 后端构建 ----------
FROM golang:1.23-alpine AS server-builder
# 默认代理在国内不可达，使用可配置的 Go 模块代理
ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=${GOPROXY}
WORKDIR /app/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
# 关闭 CGO 以得到静态二进制
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/ops ./cmd/api

# ---------- 配置选择 ----------
# 有 configs/config.yaml（或 config-<profile>.yaml）时打入镜像；
# 云端构建（如 Render）仓库中没有真实配置时跳过，由 OPS_ 环境变量提供配置
FROM alpine:3.20 AS config-picker
ARG CONFIG_PROFILE=default
COPY server/configs/ /configs/
RUN touch /selected.yaml \
    && if [ "$CONFIG_PROFILE" != "default" ] && [ -f "/configs/config-${CONFIG_PROFILE}.yaml" ]; then \
        cp "/configs/config-${CONFIG_PROFILE}.yaml" /selected.yaml; \
    elif [ -f /configs/config.yaml ]; then \
        cp /configs/config.yaml /selected.yaml; \
    fi

# ---------- 运行镜像 ----------
FROM alpine:3.20
RUN apk add --no-cache tzdata ca-certificates \
    && addgroup -S ops && adduser -S -G ops ops

WORKDIR /app/server
COPY --from=server-builder /out/ops /app/server/ops
# 只打入构建时选定的配置文件，统一落到 configs/config.yaml
COPY --from=config-picker /selected.yaml /app/server/configs/config.yaml
# DDL 脚本随镜像发布，由 DBA 手动执行（程序自身不建表）
COPY server/migrations /app/server/migrations
# 后端按 ../web/dist 查找前端静态资源，保持此目录结构
COPY --from=web-builder /app/web/dist /app/web/dist
RUN mkdir -p /app/server/data /app/server/logs && chown -R ops:ops /app/server

USER ops

# ---------- 默认环境变量（优先级：命令行参数 > 环境变量 > 配置文件 > 默认值） ----------
# 均可被 docker run -e / compose environment / K8s env 覆盖；
# 未声明 JWT 密钥默认值，启动前必须提供 OPS_AUTH_JWT_SECRET（强随机密钥）
ENV OPS_SERVER_ADDR=":8080" \
    OPS_SERVER_TIMEZONE="Asia/Shanghai" \
    OPS_DATABASE_DRIVER="mysql" \
    OPS_DATABASE_DSN="ops@tcp(127.0.0.1:3306)/ops?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true" \
    OPS_DATABASE_USER="" \
    OPS_DATABASE_PASSWORD="" \
    OPS_DATABASE_MAX_OPEN=10 \
    OPS_DATABASE_MAX_IDLE=5 \
    OPS_DATABASE_CONN_MAX_LIFETIME=3600 \
    OPS_DATABASE_CONN_MAX_IDLE_TIME=600 \
    OPS_DATABASE_DIAL_TIMEOUT=5 \
    OPS_DATABASE_READ_TIMEOUT=60 \
    OPS_DATABASE_WRITE_TIMEOUT=15 \
    OPS_AUTH_TOKEN_HOURS=8 \
    OPS_LOG_DIR="logs"

EXPOSE 8080
VOLUME ["/app/server/data"]

HEALTHCHECK --interval=30s --timeout=3s --start-period=15s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/api/v1/health || exit 1

ENTRYPOINT ["/app/server/ops"]
