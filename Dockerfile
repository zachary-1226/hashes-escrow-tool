# 使用官方的 golang alpine 镜像作为基础镜像
FROM golang:1.22-alpine

# 设置工作目录
WORKDIR /app

# 安装必要的系统级依赖
RUN apk add --no-cache git ca-certificates tzdata

# 将当前目录下的所有文件拷贝到容器的工作目录中
COPY . .

# 下载依赖并编译应用
RUN go mod download && \
    go build -o hashes-escrow-tool .

# 设置启动命令
CMD ["/app/hashes-escrow-tool"]
