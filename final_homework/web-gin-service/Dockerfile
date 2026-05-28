# 第一阶段：构建构建器
FROM golang:1.26-alpine AS builder

# 设置工作目录
WORKDIR /app

# 配置 Go 环境变量，使用国内代理加速依赖下载
ENV GO111MODULE=on \
    GOPROXY=https://goproxy.cn,direct

# 缓存依赖
COPY go.mod go.sum ./
RUN go mod download

# 拷贝全量源码
COPY . .

# 编译二进制可执行文件（禁用 CGO 以确保跨平台兼容性）
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o web-gin-server main.go

# 第二阶段：构建极简运行镜像
FROM alpine:latest

WORKDIR /app

# 设置时区为上海
RUN apk --no-cache add tzdata \
    && cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
    && echo "Asia/Shanghai" > /etc/timezone

# 从构建器拷贝编译产物
COPY --from=builder /app/web-gin-server .

# 暴露 Gin 监听端口
EXPOSE 8080

# 启动服务
CMD ["./web-gin-server"]