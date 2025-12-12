.PHONY: build run clean deps build-linux build-linux-arm64 deploy check-go

# 检查 Go 是否安装
check-go:
	@which go > /dev/null || (echo "错误: Go 未安装或不在 PATH 中" && exit 1)
	@go version

# 构建项目（当前平台）
build: check-go
	go build -o bin/mailservice main.go

# 构建 Linux x86_64 版本（用于服务器部署）
build-linux: check-go
	GOOS=linux GOARCH=amd64 go build -o bin/mailservice-linux-amd64 main.go
	@echo "✓ Linux x86_64 版本构建完成: bin/mailservice-linux-amd64"

# 构建 Linux ARM64 版本
build-linux-arm64: check-go
	GOOS=linux GOARCH=arm64 go build -o bin/mailservice-linux-arm64 main.go
	@echo "✓ Linux ARM64 版本构建完成: bin/mailservice-linux-arm64"

# 运行服务
run: check-go
	go run main.go

# 清理
clean:
	rm -rf bin/
	rm -rf deploy/

# 安装依赖
deps: check-go
	go mod download
	go mod tidy

# 创建部署包（x86_64）
deploy: build-linux
	@echo "创建部署包（Linux x86_64）..."
	@mkdir -p deploy
	@cp bin/mailservice-linux-amd64 deploy/mailservice
	@cp -r config deploy/
	@cp -r templates deploy/
	@echo "✓ 部署包已创建在 deploy/ 目录"
	@echo "请编辑 deploy/config/config.yaml 后上传到服务器"

# 创建部署包（ARM64）
deploy-arm64: build-linux-arm64
	@echo "创建部署包（Linux ARM64）..."
	@mkdir -p deploy
	@cp bin/mailservice-linux-arm64 deploy/mailservice
	@cp -r config deploy/
	@cp -r templates deploy/
	@echo "✓ 部署包已创建在 deploy/ 目录"
	@echo "请编辑 deploy/config/config.yaml 后上传到服务器"

# 测试
test:
	go test ./...

# 格式化代码
fmt:
	go fmt ./...

# 代码检查
lint:
	golangci-lint run
