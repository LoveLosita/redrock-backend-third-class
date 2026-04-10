# 运维与观测专题最小 Demo

这个目录是课堂用的最小 demo，目标是把下面这条链路跑起来：

`client -> nginx -> gin handler -> service -> dao/gorm -> mysql`

同时把 trace 导出到 Jaeger：

`go app -> OpenTelemetry -> Jaeger`

## 组件

- `nginx`
- `app`（Gin + GORM + api/service/dao）
- `mysql`
- `jaeger`

## 快速启动

1. 进入当前目录：

```powershell
cd E:\SystemFolders\Desktop\后端第三节课\demo
```

2. 启动所有组件：

```powershell
docker compose up --build
```

3. 打开接口和页面：

- `http://localhost:8080/api/health`
- `http://localhost:8080/api/users`
- `http://localhost:16686`

## 常用接口

### 创建用户

```powershell
curl -X POST http://localhost:8080/api/users `
  -H "Content-Type: application/json" `
  -d "{\"name\":\"Alice\",\"email\":\"alice@example.com\"}"
```

### 查询用户列表

```powershell
curl http://localhost:8080/api/users
```

## 课堂演示重点

- `docker-compose.yml`：多组件怎么一条命令启动
- `nginx/nginx.conf`：请求为什么先经过入口层
- `app/internal/api/service/dao`：错误为什么可能发生在不同层
- `app/internal/telemetry/telemetry.go`：OpenTelemetry 怎么接进去
- Jaeger UI：一条请求怎么被 trace 记录下来
