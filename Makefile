# Makefile

.PHONY: build test lint vet cover clean release help

# 默认目标
all: build test

# 构建
build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o ./bin/markbin ./cmd/markbin

# 测试
test:
	go test -v ./...

# 测试覆盖率
cover:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Linter
lint:
	golangci-lint run ./...

# 代码检查
vet:
	go vet ./...

# 基准测试
bench:
	go test -v -bench=. -benchmem -benchtime=3s ./...

# 清理
clean:
	rm -rf ./bin
	rm -rf coverage.out coverage.html

# Release 构建
release: build
	./bin/markbin version

# 安装开发工具
install-tools:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# 格式化
fmt:
	go fmt ./...

# 帮助
help:
	@echo "Available targets:"
	@echo "  build    - Build the project"
	@echo "  test     - Run tests"
	@echo "  cover    - Generate coverage report"
	@echo "  lint     - Run linter"
	@echo "  vet      - Run go vet"
	@echo "  bench    - Run benchmarks"
	@echo "  clean    - Clean build artifacts"
	@echo "  release  - Build release binary"
	@echo "  fmt      - Format code"
	@echo "  help     - Show this help"
