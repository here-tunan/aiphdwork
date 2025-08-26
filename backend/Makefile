# 项目配置
BINARY_NAME=phd-job-platform
MAIN_PATH=./cmd/server
BUILD_DIR=./bin

# Go相关命令
.PHONY: build run test test-coverage clean deps help

# 默认目标
all: deps test build

# 下载依赖
deps:
	@echo "下载Go依赖..."
	go mod download
	go mod tidy

# 构建项目
build:
	@echo "构建项目..."
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)

# 运行项目
run:
	@echo "启动开发服务器..."
	go run $(MAIN_PATH)

# 运行所有测试
test:
	@echo "运行单元测试..."
	go test ./... -v

# 运行测试并生成覆盖率报告
test-coverage:
	@echo "运行测试并生成覆盖率报告..."
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "覆盖率报告已生成: coverage.html"

# 只测试领域层
test-domain:
	@echo "运行领域层测试..."
	go test ./internal/domain/... -v

# 只测试值对象
test-valueobjects:
	@echo "运行值对象测试..."
	go test ./internal/domain/value_object/... -v

# 运行集成测试
test-integration:
	@echo "运行集成测试..."
	go test ./tests/integration/... -v

# 代码格式化
fmt:
	@echo "格式化代码..."
	go fmt ./...

# 代码检查
vet:
	@echo "代码检查..."
	go vet ./...

# 清理构建产物
clean:
	@echo "清理构建产物..."
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

# 创建数据目录
init-data:
	@echo "创建数据目录..."
	mkdir -p ./data

# 开发环境设置
dev-setup: deps init-data
	@echo "开发环境设置完成"

# 显示帮助信息
help:
	@echo "可用的命令:"
	@echo "  deps            - 下载Go依赖"
	@echo "  build           - 构建项目"
	@echo "  run             - 运行开发服务器"
	@echo "  test            - 运行所有测试"
	@echo "  test-coverage   - 运行测试并生成覆盖率报告"
	@echo "  test-domain     - 只运行领域层测试"
	@echo "  test-valueobjects - 只运行值对象测试"
	@echo "  test-integration - 运行集成测试"
	@echo "  fmt             - 格式化代码"
	@echo "  vet             - 代码检查"
	@echo "  clean           - 清理构建产物"
	@echo "  init-data       - 创建数据目录"
	@echo "  dev-setup       - 开发环境设置"
	@echo "  help            - 显示此帮助信息"