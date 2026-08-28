# 乡村民宿旅游平台

这是一个基于 Go 实现的文旅新乡村综合服务平台，支持民宿房源管理、订单预订、活动组织、游客评价和多角色结算等真实业务流程。

## 主要功能

- 民宿房源上架与库存管理
- 订单全生命周期管理（预订、确认、入住、完成、取消）
- 活动报名与容量控制
- 游客评价与房东回复
- 多角色权限管理（房东、游客、管理员）
- 审计日志与结算记录

## 技术栈

- Go 1.22
- PostgreSQL
- HTTP/REST API

## 快速开始

### 环境要求

- Go 1.22+
- PostgreSQL 14+

### 安装依赖

```bash
go mod download
```

### 数据库设置

```bash
# 创建数据库
createdb rural_homestay

# 设置环境变量
export DATABASE_URL=postgres://user:password@localhost:5432/rural_homestay?sslmode=disable

# 运行迁移
go run ./cmd/migrate up
```

### 运行服务

```bash
go run ./cmd/server
```

服务将在 `http://localhost:8080` 启动

### 运行测试

```bash
# 所有测试
go test ./... -count=1

# 竞态检测
go test -race ./... -count=1

# 静态分析
go vet ./...
```

## 项目结构

```
.
├── cmd/
│   ├── server/         # HTTP 服务入口
│   └── migrate/        # 数据库迁移工具
├── internal/
│   ├── domain/         # 领域模型
│   ├── service/        # 业务逻辑
│   ├── repository/     # 数据访问
│   ├── httpapi/        # HTTP 处理
│   ├── middleware/     # 中间件
│   ├── config/         # 配置
│   ├── worker/         # 后台任务
│   └── audit/          # 审计
├── migrations/         # 数据库迁移文件
└── testdata/           # 测试数据
```

## API 端点

### 认证
- `POST /api/auth/login` - 用户登录
- `POST /api/auth/logout` - 退出登录

### 订单
- `POST /api/bookings` - 创建订单
- `GET /api/bookings/:id` - 查询订单
- `PATCH /api/bookings/:id/confirm` - 确认订单
- `PATCH /api/bookings/:id/cancel` - 取消订单

### 活动
- `GET /api/activities` - 获取活动列表
- `POST /api/activities/:id/register` - 报名活动
- `DELETE /api/activities/:id/register` - 取消报名

### 评价
- `POST /api/reviews` - 提交评价
- `PATCH /api/reviews/:id/reply` - 房东回复
