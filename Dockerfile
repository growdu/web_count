# ---------- Build stage ----------
FROM golang:1.22-alpine AS build

# 安装 git（go mod download 某些包需要）
RUN apk add --no-cache git

WORKDIR /app

# 先拷贝 go.mod / go.sum 并下载依赖，加速构建
COPY go.mod go.sum ./
RUN go mod download

# 拷贝源代码
COPY . .

# 编译二进制
RUN go build -o app .

# ---------- Final stage ----------
FROM alpine:latest

WORKDIR /app

# 拷贝编译好的二进制
COPY --from=build /app/app .

# 创建数据目录（备份文件存储）
RUN mkdir -p /data

# 暴露端口（默认 8080，可用 APP_PORT 覆盖）
EXPOSE 8080

# 启动命令
CMD ["./app"]
    