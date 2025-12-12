# 使用文档

本文档详细介绍如何使用邮件发送服务。

## 目录

- [快速开始](#快速开始)
- [API 使用](#api-使用)
- [邮件模板](#邮件模板)
- [安全认证](#安全认证)
- [错误处理](#错误处理)
- [最佳实践](#最佳实践)

## 快速开始

### 1. 启动服务

```bash
# 使用默认配置
go run main.go

# 指定配置文件
go run main.go -config /path/to/config.yaml

# 使用环境变量
export CONFIG_PATH=/path/to/config.yaml
go run main.go
```

### 2. 测试连接

```bash
curl http://localhost:8080/health
```

应该返回：

```json
{
  "status": "healthy",
  "service": "mail-service"
}
```

## API 使用

### 发送邮件

#### 基本用法

```bash
curl -X POST http://localhost:8080/api/v1/mail/send \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-api-key-1" \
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

#### 使用查询参数传递 API Key

```bash
curl -X POST "http://localhost:8080/api/v1/mail/send?api_key=your-api-key-1" \
  -H "Content-Type: application/json" \
  -d '{...}'
```

### 请求参数说明

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `to` | array[string] | 是 | 收件人邮箱列表 |
| `subject` | string | 是 | 邮件主题 |
| `template` | string | 是 | 模板名称 |
| `system_name` | string | 是 | 系统名称（会显示在邮件中） |
| `data` | object | 是 | 模板数据 |
| `cc` | array[string] | 否 | 抄送列表 |
| `bcc` | array[string] | 否 | 密送列表 |
| `attachments` | array[string] | 否 | 附件文件路径列表 |

### 响应格式

#### 成功响应

```json
{
  "success": true,
  "message": "邮件发送成功"
}
```

#### 错误响应

```json
{
  "error": "错误信息"
}
```

常见错误：

- `401 Unauthorized`: API Key 无效或缺失
- `400 Bad Request`: 请求参数错误
- `500 Internal Server Error`: 服务器内部错误（如 SMTP 连接失败）

## 邮件模板

### 预置模板

#### 1. verification_code - 验证码邮件

**用途：** 发送验证码、一次性密码等

**必需数据字段：**
- `Code`: 验证码（字符串）
- `ExpireMinutes`: 有效期（分钟，字符串）

**示例：**

```json
{
  "to": ["user@example.com"],
  "subject": "您的验证码",
  "template": "verification_code",
  "system_name": "我的应用",
  "data": {
    "Code": "123456",
    "ExpireMinutes": "10"
  }
}
```

#### 2. welcome - 欢迎注册邮件

**用途：** 新用户注册欢迎邮件

**必需数据字段：**
- `Username`: 用户名（字符串）

**可选数据字段：**
- `ActivationLink`: 账户激活链接（字符串）

**示例：**

```json
{
  "to": ["newuser@example.com"],
  "subject": "欢迎注册",
  "template": "welcome",
  "system_name": "我的应用",
  "data": {
    "Username": "张三",
    "ActivationLink": "https://example.com/activate?token=abc123"
  }
}
```

#### 3. password_reset - 密码重置邮件

**用途：** 密码重置链接邮件

**必需数据字段：**
- `ResetLink`: 密码重置链接（字符串）
- `ExpireHours`: 链接有效期（小时，字符串）

**示例：**

```json
{
  "to": ["user@example.com"],
  "subject": "密码重置",
  "template": "password_reset",
  "system_name": "我的应用",
  "data": {
    "ResetLink": "https://example.com/reset?token=xyz789",
    "ExpireHours": "24"
  }
}
```

### 自定义模板

#### 创建新模板

1. 在 `templates/` 目录创建 HTML 文件，例如 `notification.html`

2. 在模板中使用变量：

```html
<!DOCTYPE html>
<html>
<head>
    <title>通知</title>
</head>
<body>
    <h1>{{.SystemName}} - 通知</h1>
    <p>亲爱的 {{.Username}}，</p>
    <p>{{.Message}}</p>
</body>
</html>
```

3. 使用新模板：

```json
{
  "to": ["user@example.com"],
  "subject": "系统通知",
  "template": "notification",
  "system_name": "我的系统",
  "data": {
    "Username": "张三",
    "Message": "这是一条重要通知"
  }
}
```

#### 模板变量

所有模板自动包含以下变量：

- `{{.SystemName}}`: 系统名称（从请求中的 `system_name` 字段获取）

你可以在 `data` 字段中传递其他自定义变量。

## 安全认证

### API Key 认证

所有 API 请求都需要提供有效的 API Key。

#### 方式一：请求头（推荐）

```bash
curl -H "X-API-Key: your-api-key-1" ...
```

#### 方式二：查询参数

```bash
curl "http://localhost:8080/api/v1/mail/send?api_key=your-api-key-1" ...
```

### 配置 API Key

在 `config/config.yaml` 中配置：

```yaml
security:
  api_keys:
    - "your-api-key-1"
    - "your-api-key-2"
```

**安全建议：**

1. 使用强随机字符串作为 API Key
2. 定期轮换 API Key
3. 为不同服务使用不同的 API Key
4. 不要在代码中硬编码 API Key
5. 使用环境变量或密钥管理服务

## 错误处理

### 常见错误及解决方案

#### 1. 401 Unauthorized

**原因：** API Key 无效或缺失

**解决：**
- 检查请求头中是否包含 `X-API-Key`
- 确认 API Key 与配置文件中的一致
- 检查 API Key 是否包含特殊字符（需要转义）

#### 2. 400 Bad Request

**原因：** 请求参数错误

**解决：**
- 检查 JSON 格式是否正确
- 确认所有必填字段都已提供
- 检查字段类型是否正确

#### 3. 500 Internal Server Error

**原因：** 服务器内部错误

**可能原因：**
- SMTP 服务器连接失败
- 模板不存在或渲染失败
- 邮件发送失败

**解决：**
- 检查 SMTP 配置是否正确
- 检查模板文件是否存在
- 查看服务器日志获取详细错误信息

## 最佳实践

### 1. 错误重试

对于关键邮件，建议实现重试机制：

```go
maxRetries := 3
for i := 0; i < maxRetries; i++ {
    resp, err := sendEmail(req)
    if err == nil {
        break
    }
    time.Sleep(time.Second * time.Duration(i+1))
}
```

### 2. 异步发送

对于大量邮件，建议使用消息队列异步处理：

```go
// 将邮件任务放入队列
queue.Push(emailTask)

// 后台处理
go processEmailQueue()
```

### 3. 日志记录

记录所有邮件发送操作，便于追踪和审计：

```go
log.Printf("发送邮件: to=%v, template=%s, system=%s", 
    req.To, req.Template, req.SystemName)
```

### 4. 限流保护

在生产环境中，建议添加限流保护，防止滥用：

```go
// 使用限流中间件
rateLimiter := limiter.NewRateLimiter(100, time.Minute)
router.Use(rateLimiter.Middleware())
```

### 5. 监控告警

设置监控和告警，及时发现服务异常：

- 邮件发送成功率
- API 响应时间
- 错误率
- SMTP 连接状态

## 示例代码

### Go 客户端

```go
package main

import (
    "bytes"
    "encoding/json"
    "net/http"
)

func sendEmail(apiKey, to, template, systemName string, data map[string]interface{}) error {
    payload := map[string]interface{}{
        "to":         []string{to},
        "subject":    "测试邮件",
        "template":   template,
        "system_name": systemName,
        "data":       data,
    }

    jsonData, _ := json.Marshal(payload)
    req, _ := http.NewRequest("POST", "http://localhost:8080/api/v1/mail/send", 
        bytes.NewBuffer(jsonData))
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("X-API-Key", apiKey)

    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    return nil
}
```

### Python 客户端

```python
import requests

def send_email(api_key, to, template, system_name, data):
    url = "http://localhost:8080/api/v1/mail/send"
    headers = {
        "Content-Type": "application/json",
        "X-API-Key": api_key
    }
    payload = {
        "to": [to],
        "subject": "测试邮件",
        "template": template,
        "system_name": system_name,
        "data": data
    }
    response = requests.post(url, json=payload, headers=headers)
    return response.json()
```

### JavaScript/Node.js 客户端

```javascript
async function sendEmail(apiKey, to, template, systemName, data) {
    const response = await fetch('http://localhost:8080/api/v1/mail/send', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
            'X-API-Key': apiKey
        },
        body: JSON.stringify({
            to: [to],
            subject: '测试邮件',
            template: template,
            system_name: systemName,
            data: data
        })
    });
    return await response.json();
}
```

## 更多信息

- [部署文档](DEPLOY.md) - 生产环境部署指南
- [扩展文档](EXTEND.md) - 如何扩展和自定义功能

