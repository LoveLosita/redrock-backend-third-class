# ============================================================
# Dockerfile — 多阶段构建
# ============================================================
# 本文件描述如何将 Go 源码构建为可运行的 Docker 镜像。
# 采用多阶段构建（multi-stage build），分为两个阶段：
#
# 阶段一（builder）：用 golang:1.26-alpine 编译 Go 源码为二进制文件。
# 阶段二（runtime）：用 alpine:3.22 运行编译好的二进制文件。
#
# 为什么要多阶段构建？
# - 编译环境（~1GB）和运行环境（~10MB）分离，最终镜像非常小。
# - 不把整个 Go 工具链（编译器、模块缓存等）带进生产运行环境。
# - 减少攻击面：运行镜像中只有二进制文件和必要的系统库。
# ============================================================

# ----------------------------------------------------------
# 阶段一：构建阶段（builder）
# ----------------------------------------------------------
# 使用 Go 官方镜像作为编译环境。
# alpine 版本基于 Alpine Linux，比完整 Debian 镜像小很多。
FROM golang:1.26-alpine AS builder

# 设置工作目录为 /src，后续的 COPY、RUN 等命令都相对于这个目录。
WORKDIR /src

# 设置 Go 模块代理。
# Docker build 阶段同样需要下载 Go 依赖。
# 这里显式设置 GOPROXY，是为了降低课堂环境下因为外网波动导致构建失败的概率。
ENV GOPROXY=https://goproxy.cn,direct

# 先只复制 go.mod 文件。
# Docker 的构建是分层缓存机制：每一条指令生成一个镜像层。
# 如果 go.mod 没有变化，Docker 可以复用 go mod download 的缓存层，
# 不需要每次重新下载所有依赖，大幅加速后续构建。
COPY go.mod ./

# 复制 go.sum 文件（如果存在的话）。
# 当前仓库的 go.sum 会在本地 tidy 后生成。
# 使用通配符 go.sum* 允许该文件暂时不存在，
# 这样第一次搭骨架时 Dockerfile 也不会因为缺少 go.sum 直接失败。
COPY go.sum* ./

# 下载 Go 模块依赖。
# 先判断 go.sum 是否存在，存在才执行下载。
RUN if [ -f go.sum ]; then go mod download; fi

# 复制全部源码到构建镜像中。
# 放在依赖下载之后，这样只有源码变动时才会重新构建，
# 而依赖不变时可以复用之前的缓存层。
COPY . .

# 编译 Go 程序。
# CGO_ENABLED=0：禁用 CGO，生成纯静态链接的二进制文件。
#   这样运行镜像中不需要安装 C 标准库（glibc），alpine 的 musl libc 即可运行。
# GOOS=linux：目标操作系统为 Linux（容器内是 Linux 环境）。
# GOARCH=amd64：目标架构为 amd64（x86_64）。
# -o /out/server：输出编译结果到 /out/server。
# ./cmd/server：程序入口包路径。
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/server ./cmd/server

# ----------------------------------------------------------
# 阶段二：运行阶段（runtime）
# ----------------------------------------------------------
# 使用更小的 Alpine 镜像作为运行环境。
# 这个镜像只有约 5MB，不包含 Go 编译器等开发工具。
FROM alpine:3.22

# 设置工作目录为 /app，二进制文件将放在这里。
WORKDIR /app

# 安装运行时需要的系统依赖。
# --no-cache：不缓存包索引，保持镜像精简。
# ca-certificates：SSL/TLS 根证书，Go 程序访问 HTTPS 接口（如 OTel Exporter）时需要。
# tzdata：时区数据，确保时间相关的功能（如日志时间戳）正确处理时区。
RUN apk add --no-cache ca-certificates tzdata

# 从 builder 阶段复制编译好的二进制文件。
# --from=builder 指定从名为 builder 的阶段复制。
# 这样最终的运行镜像中只有编译好的二进制，没有源码和编译工具。
COPY --from=builder /out/server /app/server

# EXPOSE 声明容器监听的端口。
# 这只是一个文档性质的声明，不会实际发布端口。
# 真正的端口暴露由 docker-compose.yml 中的 expose/ports 控制。
EXPOSE 8080

# CMD：容器启动时执行的默认命令。
# 启动编译好的 Go 服务器二进制文件。
CMD ["/app/server"]
