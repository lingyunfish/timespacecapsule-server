# Makefile for TimeSpace Capsule gRPC API

# 变量定义
PROTO_DIR = proto
GO_OUT_DIR = .
BINARY_NAME = timespacecapsule-server
BINARY_PATH = cmd/server

# 默认目标
.PHONY: all
all: proto build

# 生成 protobuf 文件
.PHONY: proto
proto:
	@echo "Generating protobuf files..."
	@protoc --go_out=$(GO_OUT_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(GO_OUT_DIR) --go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/*.proto

# 安装依赖
.PHONY: deps
deps:
	@echo "Installing dependencies..."
	@go mod tidy
	@go mod download

# 构建项目
.PHONY: build
build: deps
	@echo "Building server..."
	@go build -o bin/$(BINARY_NAME) $(BINARY_PATH)/main.go

# 运行服务器
.PHONY: run
run: build
	@echo "Starting server..."
	@./bin/$(BINARY_NAME)

# 开发模式运行
.PHONY: dev
dev:
	@echo "Running in development mode..."
	@go run $(BINARY_PATH)/main.go

# 测试
.PHONY: test
test:
	@echo "Running tests..."
	@go test -v ./...

# 清理
.PHONY: clean
clean:
	@echo "Cleaning up..."
	@rm -rf bin/
	@rm -f $(PROTO_DIR)/*.pb.go

# 格式化代码
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# 代码检查
.PHONY: lint
lint:
	@echo "Running linter..."
	@golangci-lint run

# 安装 protoc 插件
.PHONY: install-proto
install-proto:
	@echo "Installing protoc plugins..."
	@go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Docker 构建
.PHONY: docker-build
docker-build:
	@echo "Building Docker image..."
	@docker build -t timespacecapsule-api .

# Docker 运行
.PHONY: docker-run
docker-run:
	@echo "Running Docker container..."
	@docker run -p 8080:8080 timespacecapsule-api

# 帮助
.PHONY: help
help:
	@echo "Available commands:"
	@echo "  all           - Generate proto files and build"
	@echo "  proto         - Generate protobuf files"
	@echo "  deps          - Install dependencies"
	@echo "  build         - Build the server"
	@echo "  run           - Build and run the server"
	@echo "  dev           - Run in development mode"
	@echo "  test          - Run tests"
	@echo "  clean         - Clean build artifacts"
	@echo "  fmt           - Format code"
	@echo "  lint          - Run linter"
	@echo "  install-proto - Install protoc plugins"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-run    - Run Docker container"
	@echo "  help          - Show this help"