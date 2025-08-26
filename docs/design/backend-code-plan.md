# 后端代码开发计划和单元测试策略

## DDD架构代码结构

### 📁 完整的后端项目结构
```
backend/
├── cmd/
│   └── server/
│       └── main.go                 # 应用入口
├── internal/
│   ├── domain/                     # 领域层（需要单元测试）
│   │   ├── entity/                # 实体
│   │   │   ├── user.go
│   │   │   ├── user_test.go       # 单元测试
│   │   │   ├── company.go
│   │   │   ├── company_test.go
│   │   │   ├── jobseeker.go
│   │   │   ├── jobseeker_test.go
│   │   │   ├── job.go
│   │   │   ├── job_test.go
│   │   │   ├── application.go
│   │   │   └── application_test.go
│   │   ├── value_object/          # 值对象
│   │   │   ├── email.go
│   │   │   ├── email_test.go
│   │   │   ├── password.go
│   │   │   ├── password_test.go
│   │   │   ├── role.go
│   │   │   └── role_test.go
│   │   ├── repository/            # 仓储接口
│   │   │   ├── user_repository.go
│   │   │   ├── company_repository.go
│   │   │   ├── jobseeker_repository.go
│   │   │   ├── job_repository.go
│   │   │   └── application_repository.go
│   │   └── service/               # 领域服务
│   │       ├── auth_service.go
│   │       ├── auth_service_test.go
│   │       ├── job_service.go
│   │       ├── job_service_test.go
│   │       ├── application_service.go
│   │       └── application_service_test.go
│   ├── application/               # 应用层
│   │   ├── command/               # 命令
│   │   │   ├── create_user_command.go
│   │   │   ├── create_job_command.go
│   │   │   └── apply_job_command.go
│   │   ├── query/                 # 查询
│   │   │   ├── user_query.go
│   │   │   ├── job_query.go
│   │   │   └── stats_query.go
│   │   ├── handler/               # 应用服务处理器
│   │   │   ├── auth_handler.go
│   │   │   ├── auth_handler_test.go
│   │   │   ├── company_handler.go
│   │   │   ├── company_handler_test.go
│   │   │   ├── jobseeker_handler.go
│   │   │   ├── jobseeker_handler_test.go
│   │   │   └── stats_handler.go
│   │   └── dto/                   # 数据传输对象
│   │       ├── user_dto.go
│   │       ├── company_dto.go
│   │       ├── job_dto.go
│   │       └── application_dto.go
│   ├── infrastructure/            # 基础设施层
│   │   ├── database/              # 数据库实现
│   │   │   ├── migrations/        # 数据库迁移
│   │   │   │   ├── 001_create_users.sql
│   │   │   │   ├── 002_create_companies.sql
│   │   │   │   ├── 003_create_jobseekers.sql
│   │   │   │   ├── 004_create_jobs.sql
│   │   │   │   └── 005_create_applications.sql
│   │   │   ├── model/             # XORM数据模型
│   │   │   │   ├── user_model.go
│   │   │   │   ├── company_model.go
│   │   │   │   ├── jobseeker_model.go
│   │   │   │   ├── job_model.go
│   │   │   │   └── application_model.go
│   │   │   └── repository/        # 仓储实现
│   │   │       ├── user_repository_impl.go
│   │   │       ├── user_repository_impl_test.go
│   │   │       ├── company_repository_impl.go
│   │   │       ├── company_repository_impl_test.go
│   │   │       ├── jobseeker_repository_impl.go
│   │   │       ├── jobseeker_repository_impl_test.go
│   │   │       ├── job_repository_impl.go
│   │   │       ├── job_repository_impl_test.go
│   │   │       ├── application_repository_impl.go
│   │   │       └── application_repository_impl_test.go
│   │   ├── auth/                  # 认证相关
│   │   │   ├── jwt_service.go
│   │   │   ├── jwt_service_test.go
│   │   │   ├── bcrypt_service.go
│   │   │   └── bcrypt_service_test.go
│   │   ├── config/                # 配置管理
│   │   │   ├── config.go
│   │   │   └── database.go
│   │   └── logger/                # 日志服务
│   │       ├── logger.go
│   │       └── logger_test.go
│   └── interfaces/                # 接口层
│       ├── http/                  # HTTP控制器
│       │   ├── controller/
│       │   │   ├── auth_controller.go
│       │   │   ├── auth_controller_test.go
│       │   │   ├── company_controller.go
│       │   │   ├── company_controller_test.go
│       │   │   ├── jobseeker_controller.go
│       │   │   ├── jobseeker_controller_test.go
│       │   │   └── stats_controller.go
│       │   ├── middleware/
│       │   │   ├── auth_middleware.go
│       │   │   ├── auth_middleware_test.go
│       │   │   ├── cors_middleware.go
│       │   │   ├── rate_limit_middleware.go
│       │   │   └── error_middleware.go
│       │   ├── router/
│       │   │   ├── router.go
│       │   │   └── routes.go
│       │   └── response/
│       │       ├── response.go
│       │       └── error_response.go
├── pkg/                           # 共享包
│   ├── validator/                 # 数据验证
│   │   ├── validator.go
│   │   └── validator_test.go
│   ├── utils/                     # 工具函数
│   │   ├── string_utils.go
│   │   ├── string_utils_test.go
│   │   ├── time_utils.go
│   │   └── time_utils_test.go
│   └── errors/                    # 错误定义
│       ├── domain_errors.go
│       └── app_errors.go
├── configs/                       # 配置文件
│   ├── config.dev.yml
│   ├── config.prod.yml
│   └── database.yml
├── tests/                         # 集成测试
│   ├── integration/
│   │   ├── auth_test.go
│   │   ├── company_test.go
│   │   ├── jobseeker_test.go
│   │   └── stats_test.go
│   └── fixtures/                  # 测试数据
│       ├── users.json
│       ├── companies.json
│       └── jobs.json
├── scripts/                       # 脚本文件
│   ├── migrate.go
│   ├── seed.go
│   └── test.sh
├── go.mod
├── go.sum
├── Makefile
├── .env.example
└── README.md
```

## 单元测试策略

### 🧪 测试覆盖率目标
- **领域层**: 100%覆盖率（核心业务逻辑）
- **应用层**: 90%以上覆盖率
- **基础设施层**: 80%以上覆盖率
- **接口层**: 70%以上覆盖率

### 📋 领域层单元测试详细计划

#### 1. 实体(Entity)测试
```go
// user_test.go 示例
func TestUser_ValidateEmail(t *testing.T) {
    // 测试有效邮箱
    // 测试无效邮箱格式
    // 测试空邮箱
}

func TestUser_ValidatePassword(t *testing.T) {
    // 测试密码长度验证
    // 测试密码复杂度验证
}

func TestUser_HashPassword(t *testing.T) {
    // 测试密码哈希生成
    // 测试哈希结果不可预测性
}
```

#### 2. 值对象(Value Object)测试
```go
// email_test.go
func TestEmail_Create(t *testing.T) {
    // 测试有效邮箱创建
    // 测试无效邮箱格式拒绝
}

// password_test.go  
func TestPassword_Validate(t *testing.T) {
    // 测试密码强度验证规则
}
```

#### 3. 领域服务(Domain Service)测试
```go
// auth_service_test.go
func TestAuthService_Register(t *testing.T) {
    // 测试成功注册
    // 测试重复邮箱注册失败
    // 测试无效数据注册失败
}

func TestAuthService_Login(t *testing.T) {
    // 测试正确密码登录成功
    // 测试错误密码登录失败
    // 测试不存在用户登录失败
}
```

### 🔧 测试工具和框架

#### Go测试工具选择
1. **标准库testing** - 基础测试框架
2. **testify/assert** - 断言库，让测试更清晰
3. **testify/mock** - Mock工具，用于依赖注入测试
4. **testify/suite** - 测试套件，组织复杂测试
5. **ginkgo/gomega** - BDD风格测试（可选）

#### Mock策略
```go
// 仓储接口Mock示例
type MockUserRepository struct {
    mock.Mock
}

func (m *MockUserRepository) Save(user *entity.User) error {
    args := m.Called(user)
    return args.Error(0)
}

func (m *MockUserRepository) FindByEmail(email string) (*entity.User, error) {
    args := m.Called(email)
    return args.Get(0).(*entity.User), args.Error(1)
}
```

## 📅 开发和测试时间分配

### Week 1: 基础架构 + 领域层测试
**开发任务**:
- [x] 项目目录结构创建
- [ ] Go项目初始化和依赖管理
- [ ] 数据库连接和XORM配置
- [ ] 领域实体开发 + 单元测试
- [ ] 值对象开发 + 单元测试
- [ ] 仓储接口定义

**测试任务**:
- [ ] 设置测试环境配置
- [ ] User实体单元测试
- [ ] Company实体单元测试
- [ ] Job实体单元测试
- [ ] Email值对象测试
- [ ] Password值对象测试

### Week 2: 应用层 + 认证服务测试
**开发任务**:
- [ ] JWT认证服务开发 + 测试
- [ ] bcrypt密码服务开发 + 测试
- [ ] 认证应用服务开发 + 测试
- [ ] 用户注册/登录API开发

**测试任务**:
- [ ] AuthService领域服务测试
- [ ] JWT服务单元测试
- [ ] bcrypt服务单元测试
- [ ] 认证应用处理器测试
- [ ] 认证控制器集成测试

### Week 3: 企业功能 + 业务逻辑测试  
**开发任务**:
- [ ] 企业仓储实现 + 测试
- [ ] 职位管理服务 + 测试
- [ ] 企业相关API开发

**测试任务**:
- [ ] JobService领域服务测试
- [ ] 企业仓储实现测试
- [ ] 职位仓储实现测试
- [ ] 企业应用处理器测试

### Week 4: 求职者功能 + 申请逻辑测试
**开发任务**:
- [ ] 求职者仓储实现 + 测试
- [ ] 申请服务开发 + 测试
- [ ] 求职者相关API开发

**测试任务**:
- [ ] ApplicationService领域服务测试
- [ ] 求职者仓储实现测试
- [ ] 申请仓储实现测试
- [ ] 申请业务逻辑测试

### Week 5: 集成测试 + 性能测试
**测试任务**:
- [ ] 端到端集成测试
- [ ] API接口测试
- [ ] 数据库性能测试
- [ ] 并发访问测试
- [ ] 测试覆盖率检查

## 🚀 测试执行命令

### 测试脚本设置
```makefile
# Makefile 示例
test:
	go test ./... -v

test-coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out

test-domain:
	go test ./internal/domain/... -v

test-integration:
	go test ./tests/integration/... -v

lint:
	golangci-lint run

benchmark:
	go test ./... -bench=.
```

### CI/CD集成
```bash
# test.sh
#!/bin/bash
echo "Running unit tests..."
go test ./internal/domain/... -v

echo "Running integration tests..."  
go test ./tests/integration/... -v

echo "Checking test coverage..."
go test ./... -coverprofile=coverage.out
COVERAGE=$(go tool cover -func=coverage.out | grep total | awk '{print $3}' | sed 's/%//')
if (( $(echo "$COVERAGE < 80" | bc -l) )); then
    echo "Test coverage $COVERAGE% is below 80%"
    exit 1
fi

echo "All tests passed with $COVERAGE% coverage"
```

## 📊 测试数据管理

### 测试数据库
- 使用内存SQLite进行单元测试
- 使用Docker容器进行集成测试
- 测试数据通过fixtures管理

### 测试数据fixtures示例
```json
[
    {
        "id": 1,
        "email": "company@test.com",
        "role": "company",
        "password": "hashedpassword123"
    },
    {
        "id": 2,
        "email": "jobseeker@test.com", 
        "role": "jobseeker",
        "password": "hashedpassword456"
    }
]
```
