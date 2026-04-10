FROM golang:1.26-alpine AS builder

WORKDIR /src

# Docker build 阶段同样需要下载 Go 依赖。
# 这里显式设置 GOPROXY，是为了降低课堂环境下因为外网波动导致构建失败的概率。
ENV GOPROXY=https://goproxy.cn,direct

# 先复制 go.mod，后续如果依赖不变，Docker 可以复用这一层缓存。
COPY go.mod ./

# 当前仓库的 go.sum 会在本地 tidy 后生成。这里允许它暂时不存在，
# 这样第一次搭骨架时 Dockerfile 也不会因为缺少 go.sum 直接失败。
COPY go.sum* ./

RUN if [ -f go.sum ]; then go mod download; fi

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/server ./cmd/server

FROM alpine:3.22

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /out/server /app/server

EXPOSE 8080

CMD ["/app/server"]
