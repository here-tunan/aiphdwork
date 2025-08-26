# PhD Job Platform Backend

基于Go语言和Fiber框架构建的博士求职平台后端服务，采用DDD架构设计。

## 🚀 快速开始

### 环境要求
- Go 1.24+
- SQLite 3

### 运行项目
```bash
# 下载依赖
make deps

# 构建项目
make build

# 运行开发服务器
make run

# 或直接运行
go run cmd/server/main.go
```

服务器将在 `http://localhost:8080` 启动。

### 测试
```bash
# 运行所有测试
make test

# 只运行领域层测试
make test-domain

# 运行测试并生成覆盖率报告
make test-coverage
```

## 📊 项目结构

```
backend/
├── cmd/server/           # 应用入口
├── internal/
│   ├── domain/          # 领域层
│   │   ├── entity/      # 实体
│   │   ├── value_object/ # 值对象
│   │   ├── repository/  # 仓储接口
│   │   └── service/     # 领域服务
│   ├── application/     # 应用层
│   ├── infrastructure/  # 基础设施层
│   └── interfaces/      # 接口层
├── pkg/                 # 共享包
├── configs/             # 配置文件
└── tests/               # 测试文件
```

## 🔧 API接口

### 健康检查
```
GET /health
```

### API端点
```
GET /api/v1/auth/        # 认证相关（开发中）
GET /api/v1/stats        # 统计数据（开发中）
```

## 🛠 开发工具

### Makefile命令
- `make build` - 构建项目
- `make run` - 运行开发服务器
- `make test` - 运行所有测试
- `make test-coverage` - 生成测试覆盖率报告
- `make clean` - 清理构建产物
- `make fmt` - 格式化代码
- `make vet` - 代码检查

## 🏗 架构特点

### DDD四层架构
1. **领域层** - 核心业务逻辑，100%单元测试覆盖
2. **应用层** - 用例编排和命令处理
3. **基础设施层** - 数据库、外部服务集成
4. **接口层** - HTTP API和中间件

### 技术栈
- **Web框架**: Fiber v2
- **配置管理**: 环境变量 + YAML
- **日志**: 结构化日志 (slog)
- **测试**: Go标准库 + testify
- **中间件**: CORS, 限流, 错误处理

## 📝 当前状态

### ✅ 已完成
- [x] 项目基础架构
- [x] 值对象实现 (Email, Password, Role)
- [x] Fiber框架集成
- [x] 基础中间件 (CORS, 限流, 错误处理)
- [x] 统一响应格式
- [x] 健康检查接口
- [x] 完整的单元测试

### 🚧 开发中
- [ ] 数据库集成 (XORM + SQLite)
- [ ] 用户实体和仓储
- [ ] 认证系统 (JWT)
- [ ] 企业和求职者功能

## 🧪 测试覆盖率

当前测试覆盖率：
- **领域层值对象**: 100%
- **中间件**: 100%

## 📋 环境变量

复制 `.env.example` 到 `.env` 并配置：

```env
APP_ENV=development
APP_PORT=8080
DB_TYPE=sqlite
DB_PATH=./data/phd_job_platform.db
JWT_SECRET=your-secret-key
```

## 🤝 贡献指南

1. 遵循DDD架构原则
2. 领域层必须有100%测试覆盖率
3. 使用 `make fmt` 格式化代码
4. 运行 `make test` 确保测试通过

---

**开发状态**: Week 1 进行中 - 基础架构搭建完成