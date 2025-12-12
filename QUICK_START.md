# 快速开始指南

## 5 分钟快速上手

### 1. 克隆或下载项目

```bash
git clone https://github.com/yourusername/mailservice.git
cd mailservice
```

### 2. 安装依赖

```bash
go mod download
```

### 3. 配置

```bash
# 复制示例配置
cp config/config.yaml.example config/config.yaml

# 编辑配置
nano config/config.yaml
```

**最小配置：**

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
```

### 4. 运行

```bash
go run main.go
```

### 5. 测试

```bash
# 健康检查
curl http://localhost:8080/health

# 发送测试邮件
curl -X POST http://localhost:8080/api/v1/mail/send \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-api-key-1" \
  -d '{
    "to": ["test@example.com"],
    "subject": "测试",
    "template": "verification_code",
    "system_name": "测试系统",
    "data": {
      "Code": "123456",
      "ExpireMinutes": "10"
    }
  }'
```

## 下一步

- 📖 查看 [USAGE.md](USAGE.md) 了解详细使用方法
- 🚀 查看 [DEPLOY.md](DEPLOY.md) 了解如何部署到生产环境
- 🔧 查看 [EXTEND.md](EXTEND.md) 了解如何扩展功能

