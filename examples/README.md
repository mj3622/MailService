# 测试脚本说明

本目录包含使用 curl 命令测试邮件服务的脚本。

## 使用方法

### 1. 设置权限

```bash
chmod +x *.sh
```

### 2. 配置 API Key

编辑各个测试脚本，将 `API_KEY` 变量设置为你在 `config/config.yaml` 中配置的 API Key：

```bash
API_KEY="your-api-key-1"  # 修改为你的实际 API Key
```

**注意：** 如果 API Key 包含特殊字符（如 `$`），需要使用转义：
- `$` → `\$`
- `` ` `` → `` \` ``
- `"` → `\"`

### 3. 运行测试

#### 单个测试

```bash
# 健康检查
./test_health.sh

# 发送验证码邮件
./test_verification_code.sh

# 发送欢迎注册邮件
./test_welcome.sh

# 发送密码重置邮件
./test_password_reset.sh
```

#### 运行所有测试

```bash
./test_all.sh
```

## 测试脚本说明

### test_health.sh
测试健康检查端点，不需要 API Key。

### test_verification_code.sh
测试发送验证码邮件，使用 `verification_code` 模板。

**必需参数：**
- `Code`: 验证码（如 "123456"）
- `ExpireMinutes`: 有效期（分钟）

### test_welcome.sh
测试发送欢迎注册邮件，使用 `welcome` 模板。

**必需参数：**
- `Username`: 用户名
- `ActivationLink`: 激活链接（可选）

### test_password_reset.sh
测试发送密码重置邮件，使用 `password_reset` 模板。

**必需参数：**
- `ResetLink`: 重置链接
- `ExpireHours`: 有效期（小时）

## 自定义测试

你可以直接使用 curl 命令进行自定义测试：

```bash
curl -X POST http://localhost:8080/api/v1/mail/send \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-api-key-1" \
  --max-time 30 \
  --connect-timeout 10 \
  -d '{
    "to": ["user@example.com"],
    "subject": "测试邮件",
    "template": "verification_code",
    "system_name": "我的系统",
    "data": {
      "Code": "123456",
      "ExpireMinutes": "10"
    }
  }'
```

## 注意事项

1. 确保邮件服务已启动（默认端口 8080）
2. 确保 API Key 配置正确
3. 确保收件人邮箱地址有效
4. 检查 SMTP 配置是否正确
