# 邮件发送服务 (Mail Service)

一个功能完整、易于扩展的 Go 语言邮件发送服务，提供 HTTP REST API 接口，支持模板化邮件发送，具有完善的安全机制。

## ✨ 功能特性

- ✅ **HTTP REST API**：提供标准的 RESTful API 接口
- ✅ **安全机制**：API Key 认证、JWT 支持、TLS 加密
- ✅ **模板系统**：支持 HTML 邮件模板，系统名动态拼接
- ✅ **预置模板**：验证码、欢迎注册、密码重置等常用模板
- ✅ **多系统支持**：同一邮箱可为多个系统服务，发送者名称动态设置
- ✅ **附件支持**：支持邮件附件
- ✅ **SMTP 支持**：支持 SSL/TLS (端口 465) 和 STARTTLS (端口 587)
- ✅ **易于扩展**：清晰的代码结构，易于添加新功能

## 📋 目录结构

```
MailService/
├── config/              # 配置管理
│   ├── config.go
│   └── config.yaml.example
├── internal/
│   ├── auth/           # 认证授权模块
│   │   └── middleware.go
│   ├── mail/           # 邮件发送核心
│   │   └── sender.go
│   ├── server/         # HTTP服务器
│   │   └── http_server.go
│   └── template/       # 模板管理
│       └── manager.go
├── templates/          # 邮件模板
│   ├── verification_code.html
│   ├── welcome.html
│   └── password_reset.html
├── examples/           # 测试脚本示例
│   ├── test_*.sh
│   └── README.md
├── main.go            # 主程序入口
├── go.mod
├── Makefile
└── README.md
```

## 🚀 快速开始

### 1. 安装依赖

```bash
go mod download
```

### 2. 配置

复制示例配置文件并编辑：

```bash
cp config/config.yaml.example config/config.yaml
nano config/config.yaml
```

配置 SMTP 服务器和 API 密钥：

```yaml
server:
  http_port: 8080

mail:
  smtp_host: "smtp.example.com"
  smtp_port: 587
  smtp_username: "your_email@example.com"
  smtp_password: "your_password"
  from_email: "noreply@example.com"
  from_name: "邮件服务"

security:
  api_keys:
    - "your-api-key-1"
    - "your-api-key-2"
  jwt_secret: "your-jwt-secret-key"
  enable_tls: true
```

### 3. 运行服务

```bash
# 使用 Makefile
make run

# 或直接运行
go run main.go
```

服务将在 `http://localhost:8080` 启动。

## 📖 使用文档

详细的使用说明请查看 [USAGE.md](USAGE.md)

### 快速示例

#### 发送验证码邮件

```bash
curl -X POST http://localhost:8080/api/v1/mail/send \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-api-key-1" \
  -d '{
    "to": ["user@example.com"],
    "subject": "验证码",
    "template": "verification_code",
    "system_name": "我的系统",
    "data": {
      "Code": "123456",
      "ExpireMinutes": "10"
    }
  }'
```

#### 健康检查

```bash
curl http://localhost:8080/health
```

## 🔧 部署

详细的部署说明请查看 [DEPLOY.md](DEPLOY.md)

### 快速部署

```bash
# 构建 Linux x86_64 版本
make build-linux

# 创建部署包
make deploy

# 上传到服务器
scp -r deploy/ user@your-server:/opt/mailservice/
```

## 🔌 API 文档

### 发送邮件

**端点：** `POST /api/v1/mail/send`

**认证：** 需要在请求头中提供 `X-API-Key`

**请求体：**

```json
{
  "to": ["user@example.com"],
  "subject": "邮件主题",
  "template": "模板名称",
  "system_name": "系统名称",
  "data": {
    "字段1": "值1",
    "字段2": "值2"
  },
  "cc": ["cc@example.com"],
  "bcc": ["bcc@example.com"],
  "attachments": ["/path/to/file.pdf"]
}
```

**响应：**

```json
{
  "success": true,
  "message": "邮件发送成功"
}
```

### 健康检查

**端点：** `GET /health`

**认证：** 不需要

**响应：**

```json
{
  "status": "healthy",
  "service": "mail-service"
}
```

## 📝 邮件模板

### 预置模板

1. **verification_code** - 验证码邮件
   - 必需字段：`Code`, `ExpireMinutes`
   - 系统名：自动从 `system_name` 字段获取

2. **welcome** - 欢迎注册邮件
   - 必需字段：`Username`
   - 可选字段：`ActivationLink`
   - 系统名：自动从 `system_name` 字段获取

3. **password_reset** - 密码重置邮件
   - 必需字段：`ResetLink`, `ExpireHours`
   - 系统名：自动从 `system_name` 字段获取

### 自定义模板

在 `templates/` 目录下创建新的 HTML 模板文件，模板可以使用以下变量：

- `{{.SystemName}}` - 系统名称（自动注入）
- 其他自定义数据字段

详细说明请查看 [EXTEND.md](EXTEND.md)

## 🔒 安全机制

1. **API Key 认证**：所有 API 调用都需要在请求头中提供有效的 API Key
2. **TLS 支持**：支持 HTTPS 加密
3. **JWT 支持**：可选的 JWT 令牌认证（已实现，可根据需要启用）

## 🛠️ 开发

### 构建

```bash
# 当前平台
make build

# Linux x86_64
make build-linux

# Linux ARM64
make build-linux-arm64
```

### 测试

```bash
cd examples
chmod +x *.sh
./test_all.sh
```

## 📚 文档

- [使用文档](USAGE.md) - 详细的使用说明和示例
- [部署文档](DEPLOY.md) - 生产环境部署指南
- [扩展文档](EXTEND.md) - 如何扩展和自定义功能

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📄 许可证

MIT License

## 🙏 致谢

- [Gin](https://github.com/gin-gonic/gin) - HTTP Web 框架
- [jordan-wright/email](https://github.com/jordan-wright/email) - 邮件发送库

