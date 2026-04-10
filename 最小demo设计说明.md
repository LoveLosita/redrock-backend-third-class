# 运维与观测专题最小 Demo 设计说明

## 1. Demo 目标

本 Demo 用于支撑一节 90 分钟的“运维与观测专题”课程，目标不是构建完整业务系统，而是在一个尽量贴近真实项目的最小场景中，把以下能力串起来：

- 使用 Docker Compose 启动一组协作组件。
- 使用 Nginx 作为入口层，将请求转发到 Go 服务。
- 在 Go 项目中接入配置管理。
- 在 Go 项目中接入 OpenTelemetry。
- 将 trace 导出到 Jaeger，并能在页面中观察一次请求。
- 通过 MySQL 完成一个简单业务场景，让 trace 不只是“空跑”。

一句话概括：

> 做一个运行在 Docker Compose 中的“用户 CRUD MVP”，并让学员能看到一次请求如何经过 Nginx、Go 服务、MySQL，最终在 Jaeger 中形成链路。

## 2. 为什么选 MySQL + 用户 CRUD

本 Demo 选择 MySQL 和用户增删改查，而不是纯 `hello world`，原因如下：

- 比纯演示接口更接近真实后端项目。
- 能自然带出“业务请求会访问数据库”这一常见链路。
- CRUD 场景简单，学员容易理解，不会把精力消耗在业务规则上。
- 对后续讲 trace 很友好，HTTP 请求和 SQL 操作都能成为课堂上的观察对象。

同时，本 Demo 仍然坚持“最小化”原则：

- 只保留一张表。
- 只保留最核心的几个接口。
- 不引入 Redis、消息队列、Prometheus、Grafana 等额外组件。
- 不在本 Demo 中追求复杂分层、权限、鉴权、分页、事务等企业级能力。

## 3. Demo 范围

### 3.1 本 Demo 包含

- 一个 Go HTTP 服务
- 一个 MySQL 服务
- 一个 Nginx 服务
- 一个 Jaeger 服务
- 一份 Docker Compose 配置
- 一份数据库初始化脚本
- 一份 Nginx 配置
- 一套最小配置管理方案
- 一套最小 OpenTelemetry 接入方案

### 3.2 本 Demo 不包含

- Redis
- 消息队列
- Prometheus
- Grafana
- 完整 CI/CD 平台
- 用户登录鉴权
- 复杂业务校验
- 分页、模糊搜索、软删除等增强功能

## 4. 总体架构

### 4.1 组件列表

- `nginx`
  - 作为统一入口
  - 对外暴露课堂访问端口
  - 将 `/api/*` 请求转发到 Go 服务
- `app`
  - Go 编写的 HTTP 服务
  - 负责用户接口、配置读取、日志输出、trace 生成
- `mysql`
  - 存储用户数据
  - 通过初始化 SQL 自动建表
- `jaeger`
  - 接收并展示 trace

### 4.2 请求链路

```mermaid
flowchart LR
    A["Client"] --> B["Nginx"]
    B --> C["Go App"]
    C --> D["MySQL"]
    C --> E["Jaeger"]
```

说明：

- 业务请求从客户端进入 Nginx。
- Nginx 将请求转发到 Go 服务。
- Go 服务处理请求时访问 MySQL。
- Go 服务在处理请求时创建 trace，并导出到 Jaeger。
- 教学重点是让学员同时看到“请求流转路径”和“项目工程接入点”。

## 5. 业务设计

### 5.1 业务主题

主题固定为“用户管理 MVP”。

业务目标很简单：

- 创建用户
- 查询用户列表
- 查询单个用户
- 更新用户
- 删除用户

说明：

- 课堂主演示接口不必覆盖全部 CRUD。
- 代码层面可以保留完整 CRUD，方便课后复习和拓展。
- 课堂重点不是讲业务，而是借业务展示工程能力。

### 5.2 用户表结构

建议表名：`users`

建议字段：

- `id`：主键，自增
- `name`：用户名
- `email`：邮箱，建议唯一
- `created_at`：创建时间
- `updated_at`：更新时间

建议 SQL 结构：

```sql
CREATE TABLE IF NOT EXISTS users (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(64) NOT NULL,
    email VARCHAR(128) NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

## 6. 接口设计

### 6.1 核心接口

建议保留以下接口：

- `GET /api/health`
  - 作用：健康检查
  - 用途：课堂上说明“服务是否活着”与“容器是否起来”是两个层次的问题
- `POST /api/users`
  - 作用：创建用户
  - 用途：最适合作为核心演示接口
- `GET /api/users`
  - 作用：查询用户列表
  - 用途：展示数据库查询链路
- `GET /api/users/:id`
  - 作用：查询单个用户
- `PUT /api/users/:id`
  - 作用：更新用户
- `DELETE /api/users/:id`
  - 作用：删除用户

### 6.2 课堂主演示建议

为了控制课堂节奏，建议重点演示这三个接口：

- `GET /api/health`
- `POST /api/users`
- `GET /api/users`

原因：

- 足够体现 Nginx 转发。
- 足够体现 Go 服务处理请求。
- 足够体现 MySQL 写入和查询。
- 足够体现 Jaeger 中的 trace 和 span。
- 不会把时间耗在路径参数和更新逻辑上。

## 7. Go 服务设计

### 7.1 设计原则

- 代码量尽量少，但结构不能太乱。
- 采用“轻分层”而不是“重架构”，既能体现真实项目结构，又不至于让课堂负担过重。
- 注释尽量解释“为什么这样接入”，而不是只解释语法。
- 方便大一同学阅读，不引入过重框架。
- 保证上课时容易定位代码位置。
- 分层要能服务于排障讲解，让学员能理解错误大致发生在接口层、业务层还是数据访问层。

### 7.2 建议分层

本 Demo 建议采用最小三层结构：

- `api/handler`
  - 负责接收 HTTP 请求
  - 负责解析参数、调用 service、返回 HTTP 响应
- `service`
  - 负责组织业务流程
  - 负责承接“创建用户”“查询用户列表”这样的业务动作
- `dao/repository`
  - 负责与 MySQL 交互
  - 负责通过 GORM 操作数据库并返回结果

另外保留少量公共模块：

- `config`
  - 负责读取环境变量和运行配置
- `telemetry`
  - 负责初始化 OpenTelemetry
- `model`
  - 负责定义用户数据结构

说明：

- 课堂上可以直接告诉学员，这基本对应常见的 `api / service / dao` 思路。
- 这里使用“轻分层”，是为了让项目结构清晰、方便讲排障，而不是为了堆架构名词。
- 不额外引入复杂接口抽象、工厂模式或一层套一层的封装。

### 7.3 分层与排障的关系

本 Demo 的分层不只是代码组织方式，也服务于观测与排障讲解。

可以引导学员这样理解：

- `api/handler` 层出错
  - 常见是参数解析失败、请求格式错误、路由未命中
- `service` 层出错
  - 常见是业务校验不通过、业务流程执行失败
- `dao/repository` 层出错
  - 常见是数据库连接失败、ORM 查询失败、唯一键冲突、记录不存在

这样做的教学价值在于：

- 学员能理解“错误不是只有一种”。
- 学员能知道排查问题时先判断问题在哪一层。
- 学员能理解 trace 和日志为什么不仅要有“请求信息”，还要能体现“处理阶段”。

### 7.4 建议技术选型

- Web 框架：`gin`
- ORM：`gorm`
- 数据库驱动：`gorm.io/driver/mysql`
- OpenTelemetry：
  - `go.opentelemetry.io/otel`
  - `go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp`
  - Gin 中间件接入方案
  - GORM 观测接入方案或手动 span
- 配置读取：优先使用环境变量 + 少量默认值

说明：

- 本 Demo 采用 `Gin + GORM`，因为这更贴近你们已经学过、也更接近真实项目的常见写法。
- 这样既能减少样板代码，也能让课堂重点放在分层、容器化、观测接入和排障思路上。
- 依然要控制复杂度，不继续引入脚手架、权限框架或过重封装。

### 7.5 建议目录结构

```text
demo/
  docker-compose.yml
  .env.example
  app/
    Dockerfile
    go.mod
    go.sum
    cmd/
      server/
        main.go
    internal/
      config/
        config.go
      model/
        user.go
      api/
        handler/
          health.go
          user.go
      service/
        user.go
      dao/
        user.go
      telemetry/
        telemetry.go
  nginx/
    nginx.conf
  mysql/
    init.sql
```

说明：

- `api/handler`、`service`、`dao` 三层是本 Demo 代码结构的主线。
- 目录命名尽量直白，方便课堂上快速定位。
- `model` 中的数据结构可以同时承担 JSON 序列化与 GORM 映射职责，避免为了课堂 demo 再额外拆出过多对象层次。
- 如果后续代码实现中觉得 `dao/user.go` 不够明确，也可以命名为 `dao/user_repository.go`，但整体层次不要变化。

### 7.6 配置项设计

Go 服务建议读取以下配置项：

- `APP_PORT`
- `APP_ENV`
- `MYSQL_HOST`
- `MYSQL_PORT`
- `MYSQL_USER`
- `MYSQL_PASSWORD`
- `MYSQL_DATABASE`
- `OTEL_SERVICE_NAME`
- `OTEL_EXPORTER_OTLP_ENDPOINT`

说明：

- 课堂上要强调“配置不要写死在代码里”。
- 优先使用环境变量，因为它最容易和容器结合起来讲。

## 8. OpenTelemetry 设计

### 8.1 本 Demo 的观测目标

本 Demo 不追求把所有观测能力都接齐，而是只完成最小 trace 闭环：

- 请求进入 Go 服务时产生 trace
- 每个 HTTP 请求至少生成一个 span
- 关键业务操作可补充子 span
- trace 导出到 Jaeger

### 8.2 接入策略

建议策略如下：

- 在服务启动时初始化 tracer provider
- 使用 Gin 中间件为 HTTP 请求自动生成基础 span
- 在 `service` 层为关键业务动作增加自定义 span
- 在 `dao/repository` 层为数据库操作增加自定义 span
- 日志中打印 `trace_id`
- 日志中增加简单的 `layer` 标识，便于课堂讲解

说明：

- 如果 GORM 的自动观测接入成本高，可以先在 repository 方法中手动创建数据库相关 span。
- 课堂目标是让学员看见 trace 形成过程，而不是追求 instrumentation 的完整性。
- 不要求每一层都做非常细的 span 拆分，但至少要让学员能看出请求进入、业务处理、数据库访问这几个阶段。

### 8.3 课堂中必须讲清楚的关系

- 链路追踪：这是要解决的问题
- OpenTelemetry：这是常见接入标准
- Jaeger：这是看 trace 的工具

这三者不能混着讲，否则学生很容易误以为它们是同一个东西。

## 9. Jaeger 设计

### 9.1 使用方式

使用 Jaeger `all-in-one` 镜像即可，降低搭建复杂度。

课堂用途：

- 查看一次请求生成的 trace
- 查看 span 名称
- 查看请求耗时
- 查看父子 span 关系

### 9.2 演示目标

至少能在 Jaeger 中看到：

- 一次 `POST /api/users`
- 一次 `GET /api/users`
- 至少一个 HTTP span
- 最好再有一个数据库相关子 span

## 10. Nginx 设计

### 10.1 目标

Nginx 在本 Demo 中的定位是“入口层”，不做复杂配置，只做最小反向代理。

### 10.2 最小职责

- 监听一个对外端口
- 将 `/api/` 请求转发到 `app`
- 保留必要请求头

### 10.3 课堂要讲的点

- 为什么客户端通常不会直接访问后端服务
- 为什么会有统一入口层
- 为什么把 Nginx 放在容器编排里一起启动很方便

## 11. MySQL 设计

### 11.1 使用方式

直接使用官方 MySQL 镜像。

关键点：

- 使用环境变量初始化数据库
- 挂载初始化 SQL
- 在 Compose 内通过服务名访问数据库，例如 `mysql:3306`

### 11.2 课堂要讲的点

- 业务服务为什么需要外部依赖
- 容器网络下服务之间如何互相访问
- 配置项为什么要从环境变量读取

## 12. Docker Compose 设计

### 12.1 设计目标

使用一份 `docker-compose.yml` 把所有需要的组件串起来，并满足以下要求：

- 一条命令即可启动课堂环境
- 组件之间通过服务名通信
- 关键配置通过环境变量传递
- 尽量不要求课前人工安装大量工具

### 12.2 服务清单

建议包含以下服务：

- `app`
- `mysql`
- `nginx`
- `jaeger`

### 12.3 Go 项目是否需要先放到 Git 仓库

不需要。

说明：

- `docker compose` 可以直接使用本地目录作为构建上下文。
- Go 服务镜像可以通过 `build: ./app` 或 `build: .` 从本地 `Dockerfile` 构建。
- MySQL 和 Jaeger 通常直接使用官方镜像。
- 只有在需要远程构建上下文时，才会涉及 Git 仓库拉取。

课堂和本地开发场景下，最推荐的方式是：

- Go 源码保存在本地项目目录
- Compose 使用本地 `Dockerfile` 构建 `app` 镜像
- 所有服务由 Compose 一起启动

### 12.4 Go 服务容器化策略

建议采用多阶段构建：

- 第一阶段：使用 Go 镜像编译二进制
- 第二阶段：使用轻量基础镜像运行编译产物

原因：

- 更贴近真实项目部署方式
- 容器内运行的是编译好的程序，更稳定
- 课堂演示比“源码挂载 + 热更新”更可控

## 13. 日志设计

本 Demo 不做完整日志系统接入，但建议做到以下最小能力：

- 每次请求打印一条结构相对清晰的日志
- 错误时打印错误信息
- 日志中尽量带上 `trace_id`
- 关键日志中带上 `layer`，例如 `api`、`service`、`dao`

课堂讲法：

- 日志和 trace 是互补关系
- trace 适合看一次请求的路径
- 日志适合看具体错误与上下文
- 当错误发生时，`layer` 可以帮助快速判断问题大致落在哪一层
- 结合 `Gin + GORM` 的分层写法，学员更容易把日志位置和代码目录对应起来

## 14. 推荐演示流程

课堂上建议按如下顺序演示：

1. 展示项目目录
2. 展示 `docker-compose.yml`
3. 启动所有容器
4. 访问 `GET /api/health`
5. 演示 Nginx 转发关系
6. 调用 `POST /api/users`
7. 调用 `GET /api/users`
8. 打开 Jaeger 查看 trace
9. 展示关键配置项
10. 总结 OpenTelemetry、Jaeger、Nginx、MySQL 在链路中的位置

## 15. 验收标准

后续实现完成后，至少应满足以下验收标准：

- `docker compose up` 可以启动 `app`、`mysql`、`nginx`、`jaeger`
- 访问 `GET /api/health` 返回成功
- 访问 `POST /api/users` 可以成功写入数据
- 访问 `GET /api/users` 可以成功读取数据
- 请求通过 Nginx 暴露端口进入，而不是直接访问 app 容器端口
- Go 服务配置不是写死在代码中的
- Jaeger 中能够看到至少一条完整 trace
- trace 中至少能看出 HTTP 请求处理过程
- 最好能看出 `api -> service -> dao` 这样的处理阶段
- 当出现错误时，日志或 trace 至少能辅助判断错误大致发生在哪一层
- 代码注释足以支撑课堂讲解

## 16. 课上不必强求的点

以下内容可以在课堂中提及，但实现时不必强求：

- SQL span 的自动采集
- 完整 JSON 结构化日志
- 优雅退出
- 健康检查和就绪检查的严格区分
- 生产级多环境配置
- 完整错误码体系

原因：

- 这些内容有价值，但会明显增加 demo 复杂度。
- 当前阶段更重要的是保证主链路稳定、易讲、可复现。

## 17. 后续落地顺序

基于本说明，后续建议按以下顺序实施：

1. 创建 demo 工程目录
2. 先完成 Go 服务最小 HTTP 能力
3. 接入 MySQL 并打通 CRUD 中的创建和查询
4. 接入 OpenTelemetry 和 Jaeger
5. 接入 Nginx
6. 编写 Compose 与初始化脚本
7. 补充注释、运行说明和课件截图素材

## 18. 当前结论

本 Demo 的最佳形态不是“功能最多”，而是“链路最完整、组件最克制、课堂最稳”。

因此，本次最小 demo 的核心方案确定为：

- `Nginx + Go App + MySQL + Jaeger`
- 业务主题为“用户 CRUD MVP”
- Go 服务采用 `Gin + GORM + 轻分层`
- OpenTelemetry 只做最小 trace 闭环
- Docker Compose 使用本地 `Dockerfile` 构建 Go 服务，不依赖远程 Git 仓库
