# 定时任务系统构建文件

.PHONY: help build test clean fmt lint docker deploy

# 默认目标
help:
	@echo "可用的命令："
	@echo "  build     - 构建所有服务"
	@echo "  test      - 运行测试"
	@echo "  clean     - 清理构建文件"
	@echo "  fmt       - 格式化代码"
	@echo "  lint      - 代码检查"
	@echo "  docker    - 构建 Docker 镜像"
	@echo "  deploy    - 部署服务"

# 构建变量
VERSION ?= $(shell git describe --tags --always --dirty)
BUILD_TIME := $(shell date +%Y-%m-%d\ %H:%M:%S)
COMMIT_SHA := $(shell git rev-parse --short HEAD)

LDFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.CommitSHA=$(COMMIT_SHA)"

# 构建所有服务
build:
	@echo "构建调度器..."
	@go build $(LDFLAGS) -o bin/scheduler cmd/scheduler/main.go
	@echo "构建执行器..."
	@go build $(LDFLAGS) -o bin/executor cmd/executor/main.go
	@echo "构建 API 服务..."
	@go build $(LDFLAGS) -o bin/api cmd/api/main.go
	@echo "构建 CLI 工具..."
	@go build $(LDFLAGS) -o bin/cli cmd/cli/main.go
	@echo "构建完成！"

# 构建 Linux 版本
build-linux:
	@echo "构建 Linux 版本..."
	@GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o bin/linux/scheduler cmd/scheduler/main.go
	@GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o bin/linux/executor cmd/executor/main.go
	@GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o bin/linux/api cmd/api/main.go
	@GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o bin/linux/cli cmd/cli/main.go

# 运行测试
test:
	@echo "运行单元测试..."
	@go test -v ./tests/unit/...
	@echo "运行集成测试..."
	@go test -v ./tests/integration/...

# 测试覆盖率
test-coverage:
	@echo "生成测试覆盖率报告..."
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "覆盖率报告已生成: coverage.html"

# 清理构建文件
clean:
	@echo "清理构建文件..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@echo "清理完成！"

# 格式化代码
fmt:
	@echo "格式化代码..."
	@go fmt ./...
	@echo "格式化完成！"

# 代码检查
lint:
	@echo "运行代码检查..."
	@golangci-lint run
	@echo "代码检查完成！"

# 生成代码
generate:
	@echo "生成代码..."
	@go generate ./...
	@echo "代码生成完成！"

# 下载依赖
deps:
	@echo "下载依赖..."
	@go mod download
	@go mod tidy
	@echo "依赖下载完成！"

# 构建 Docker 镜像
docker:
	@echo "构建 Docker 镜像..."
	@docker build -f deployments/docker/Dockerfile.scheduler -t cronjob-scheduler:$(VERSION) .
	@docker build -f deployments/docker/Dockerfile.executor -t cronjob-executor:$(VERSION) .
	@docker build -f deployments/docker/Dockerfile.api -t cronjob-api:$(VERSION) .
	@echo "Docker 镜像构建完成！"

# 推送 Docker 镜像
docker-push:
	@echo "推送 Docker 镜像..."
	@docker push cronjob-scheduler:$(VERSION)
	@docker push cronjob-executor:$(VERSION)
	@docker push cronjob-api:$(VERSION)
	@echo "Docker 镜像推送完成！"

# 启动开发环境
dev:
	@echo "启动开发环境..."
	@docker-compose -f deployments/docker/docker-compose.yml up -d
	@echo "开发环境已启动！"

# 停止开发环境
dev-stop:
	@echo "停止开发环境..."
	@docker-compose -f deployments/docker/docker-compose.yml down
	@echo "开发环境已停止！"

# 部署到 Kubernetes
deploy:
	@echo "部署到 Kubernetes..."
	@kubectl apply -f deployments/kubernetes/
	@echo "部署完成！"

# 数据库迁移
migrate:
	@echo "执行数据库迁移..."
	@go run tools/migration/main.go
	@echo "数据库迁移完成！"

# 安装开发工具
install-tools:
	@echo "安装开发工具..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install github.com/swaggo/swag/cmd/swag@latest
	@echo "开发工具安装完成！"

# 生成 API 文档
swagger:
	@echo "生成 API 文档..."
	@swag init -g cmd/api/main.go -o docs/swagger
	@echo "API 文档生成完成！"

# 性能测试
benchmark:
	@echo "运行性能测试..."
	@go test -bench=. -benchmem ./...
	@echo "性能测试完成！"