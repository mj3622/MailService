# GitHub 上传指南

本文档说明如何将项目上传到 GitHub。

## 准备工作

### 1. 检查 release 目录

确保 `release/` 目录包含所有必要的文件：

```bash
cd /Users/minjer/Code/Go/MailService/release
ls -la
```

应该包含：
- ✅ 所有源代码文件（.go）
- ✅ 配置文件示例（config.yaml.example）
- ✅ 模板文件
- ✅ 文档文件（README.md, USAGE.md, DEPLOY.md, EXTEND.md）
- ✅ LICENSE
- ✅ .gitignore
- ✅ Makefile
- ✅ go.mod, go.sum
- ❌ 不包含敏感配置文件（config.yaml）
- ❌ 不包含二进制文件（bin/）
- ❌ 不包含部署文件（deploy/）

### 2. 初始化 Git 仓库

```bash
cd /Users/minjer/Code/Go/MailService/release

# 初始化 Git
git init

# 添加所有文件
git add .

# 提交
git commit -m "Initial commit: Mail Service"
```

### 3. 创建 GitHub 仓库

1. 登录 GitHub
2. 点击右上角 "+" → "New repository"
3. 填写仓库信息：
   - Repository name: `mailservice`（或你喜欢的名字）
   - Description: `一个功能完整的 Go 语言邮件发送服务，支持 HTTP REST API 和模板化邮件`
   - Visibility: Public（开源）或 Private（私有）
   - 不要初始化 README、.gitignore 或 LICENSE（我们已经有了）

### 4. 连接并推送

```bash
# 添加远程仓库（替换为你的仓库地址）
git remote add origin https://github.com/yourusername/mailservice.git

# 推送代码
git branch -M main
git push -u origin main
```

## 仓库设置建议

### 1. 添加仓库描述

在 GitHub 仓库设置中添加：
- Description: `功能完整的 Go 语言邮件发送服务，支持 HTTP REST API、模板化邮件、多系统支持`
- Topics: `go`, `email`, `smtp`, `rest-api`, `mail-service`, `golang`, `http-server`

### 2. 添加 README 徽章（可选）

在 README.md 顶部添加：

```markdown
![Go Version](https://img.shields.io/badge/go-1.21+-blue.svg)
![License](https://img.shields.io/badge/license-MIT-green.svg)
![Build Status](https://img.shields.io/badge/build-passing-brightgreen.svg)
```

### 3. 设置分支保护（可选）

在 Settings → Branches 中：
- 保护 main 分支
- 要求 Pull Request 审查
- 要求状态检查通过

### 4. 添加 GitHub Actions（可选）

创建 `.github/workflows/ci.yml`：

```yaml
name: CI

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.21'
      - run: go mod download
      - run: go test ./...
      - run: go build ./...
```

## 发布版本

### 创建 Release

1. 在 GitHub 仓库页面，点击 "Releases"
2. 点击 "Create a new release"
3. 填写信息：
   - Tag: `v1.0.0`
   - Title: `v1.0.0 - 初始版本`
   - Description: 描述新功能和改进
4. 上传构建好的二进制文件（可选）

### 打标签

```bash
# 创建标签
git tag -a v1.0.0 -m "Release version 1.0.0"

# 推送标签
git push origin v1.0.0
```

## 维护建议

### 1. 定期更新依赖

```bash
go get -u ./...
go mod tidy
```

### 2. 保持文档更新

- 新功能添加后更新 README.md
- 重大更改更新 CHANGELOG.md（如果创建了）

### 3. 响应 Issues

- 及时回复 Issue
- 标记和分类 Issue
- 定期关闭已解决的问题

## 文件清单

上传前确认以下文件：

```
release/
├── .gitignore          ✅
├── LICENSE             ✅
├── README.md           ✅
├── USAGE.md            ✅
├── DEPLOY.md           ✅
├── EXTEND.md           ✅
├── CONTRIBUTING.md     ✅
├── GITHUB_SETUP.md     ✅
├── Makefile            ✅
├── go.mod              ✅
├── go.sum              ✅
├── main.go             ✅
├── config/
│   ├── config.go       ✅
│   └── config.yaml.example ✅
├── internal/
│   ├── auth/
│   │   └── middleware.go ✅
│   ├── mail/
│   │   └── sender.go   ✅
│   ├── server/
│   │   └── http_server.go ✅
│   └── template/
│       └── manager.go  ✅
├── templates/
│   ├── verification_code.html ✅
│   ├── welcome.html    ✅
│   └── password_reset.html ✅
└── examples/
    ├── test_*.sh       ✅
    ├── http_client.go  ✅
    └── README.md       ✅
```

## 快速上传命令

```bash
cd /Users/minjer/Code/Go/MailService/release

# 初始化 Git（如果还没有）
git init

# 添加所有文件
git add .

# 提交
git commit -m "Initial commit: Mail Service - A complete email sending service"

# 添加远程仓库（替换为你的仓库地址）
git remote add origin https://github.com/yourusername/mailservice.git

# 推送
git branch -M main
git push -u origin main
```

## 后续更新

```bash
# 修改文件后
git add .
git commit -m "描述你的更改"
git push origin main
```

## 注意事项

1. ✅ **已清理敏感信息**：配置文件中的真实密码、API Key 等已移除
2. ✅ **已清理调试日志**：生产代码中移除了详细的调试日志
3. ✅ **文档完整**：包含使用、部署、扩展等完整文档
4. ✅ **示例文件**：提供了配置示例和测试脚本示例
5. ⚠️ **不要上传**：`config/config.yaml`（包含真实配置）、`bin/`、`deploy/`

现在可以安全地上传到 GitHub 了！

