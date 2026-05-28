FROM golang:1.26-alpine AS builder

WORKDIR /app
ENV GO111MODULE=on \
    GOPROXY=https://goproxy.cn,direct

COPY logic-grpc-service/go.mod logic-grpc-service/go.sum ./
RUN go mod download

COPY logic-grpc-service/ .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o logic-grpc-server main.go

FROM alpine:latest

WORKDIR /app

RUN apk --no-cache add tzdata \
    && cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
    && echo "Asia/Shanghai" > /etc/timezone

COPY --from=builder /app/logic-grpc-server .
COPY --from=builder /app/config.yaml ./config.yaml

# 复制 skills/ 目录（SKILL.md 文件供 Agent 动态加载）
COPY skills/ ./skills/

EXPOSE 9090

CMD ["./logic-grpc-server"]
