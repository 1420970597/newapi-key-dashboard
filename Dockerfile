# ==================== 阶段 1: 构建前端 ====================
FROM node:20-alpine AS frontend-builder

WORKDIR /build/frontend

# 安装依赖
COPY frontend/package*.json ./
RUN npm install

# 构建
COPY frontend/ ./
RUN npm run build

# ==================== 阶段 2: 构建 Go 后端 ====================
FROM golang:1.21-alpine AS backend-builder

ENV GO111MODULE=on \
    CGO_ENABLED=1 \
    GOOS=linux \
    GOARCH=amd64

WORKDIR /build

# 安装 SQLite 依赖
RUN apk add --no-cache gcc musl-dev sqlite-dev

# 下载依赖
COPY go.mod ./
RUN go mod download

# 复制代码
COPY . .

# 复制前端构建产物
COPY --from=frontend-builder /build/frontend/dist ./frontend/dist

# 更新依赖并构建（嵌入前端）
RUN go mod tidy && \
    CGO_CFLAGS="-D_LARGEFILE64_SOURCE" \
    go build -tags "sqlite_omit_load_extension" -ldflags="-s -w" -o dashboard ./main.go

# ==================== 阶段 3: 最终镜像 ====================
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata sqlite-libs && \
    cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    echo "Asia/Shanghai" > /etc/timezone

WORKDIR /app

# 复制二进制文件
COPY --from=backend-builder /build/dashboard /app/dashboard

# 创建数据目录
RUN mkdir -p /app/data /app/logs

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD wget --quiet --tries=1 --spider http://localhost:8080/api/health || exit 1

ENTRYPOINT ["/app/dashboard"]
