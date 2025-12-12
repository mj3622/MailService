# 扩展文档

本文档介绍如何扩展和自定义邮件发送服务。

## 目录

- [添加新模板](#添加新模板)
- [添加新 API 端点](#添加新-api-端点)
- [自定义认证方式](#自定义认证方式)
- [扩展邮件功能](#扩展邮件功能)
- [添加中间件](#添加中间件)
- [集成消息队列](#集成消息队列)

## 添加新模板

### 1. 创建模板文件

在 `templates/` 目录下创建新的 HTML 文件，例如 `order_notification.html`：

```html
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>订单通知</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            line-height: 1.6;
            color: #333;
        }
        .container {
            max-width: 600px;
            margin: 0 auto;
            padding: 20px;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>{{.SystemName}} - 订单通知</h1>
        <p>亲爱的 {{.CustomerName}}，</p>
        <p>您的订单 #{{.OrderNumber}} 已确认。</p>
        <p>订单金额：¥{{.Amount}}</p>
        <p>预计送达时间：{{.DeliveryTime}}</p>
    </div>
</body>
</html>
```

### 2. 使用新模板

```json
{
  "to": ["customer@example.com"],
  "subject": "订单确认",
  "template": "order_notification",
  "system_name": "电商平台",
  "data": {
    "CustomerName": "张三",
    "OrderNumber": "ORD-20231212-001",
    "Amount": "299.00",
    "DeliveryTime": "2023-12-15"
  }
}
```

### 3. 可选：创建文本版本

创建 `order_notification.txt` 作为纯文本版本：

```
{{.SystemName}} - 订单通知

亲爱的 {{.CustomerName}}，

您的订单 #{{.OrderNumber}} 已确认。

订单金额：¥{{.Amount}}
预计送达时间：{{.DeliveryTime}}
```

## 添加新 API 端点

### 1. 在 HTTP 服务器中添加处理函数

编辑 `internal/server/http_server.go`：

```go
func (s *HTTPServer) sendBulkMail(c *gin.Context) {
    var req struct {
        Emails []SendMailRequest `json:"emails" binding:"required"`
    }
    
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
        return
    }

    successCount := 0
    failureCount := 0
    errors := []string{}

    for _, emailReq := range req.Emails {
        mailReq := &mail.SendRequest{
            To:          emailReq.To,
            Subject:     emailReq.Subject,
            Template:    emailReq.Template,
            Data:        emailReq.Data,
            SystemName:  emailReq.SystemName,
        }

        if err := s.mailSender.Send(mailReq); err != nil {
            failureCount++
            errors = append(errors, err.Error())
        } else {
            successCount++
        }
    }

    c.JSON(http.StatusOK, gin.H{
        "success_count": successCount,
        "failure_count": failureCount,
        "errors":        errors,
    })
}
```

### 2. 注册路由

在 `Start` 方法中添加路由：

```go
api.POST("/mail/send", s.sendMail)
api.POST("/mail/send-bulk", s.sendBulkMail)  // 新端点
```

## 自定义认证方式

### 1. 实现自定义认证中间件

创建 `internal/auth/custom_auth.go`：

```go
package auth

import (
    "github.com/gin-gonic/gin"
)

func CustomAuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 实现自定义认证逻辑
        token := c.GetHeader("Authorization")
        if token == "" {
            c.JSON(401, gin.H{"error": "未授权"})
            c.Abort()
            return
        }

        // 验证 token
        // ...

        c.Next()
    }
}
```

### 2. 使用自定义认证

在 `internal/server/http_server.go` 中：

```go
// 替换或组合使用
api.Use(s.auth.HTTPMiddleware())
api.Use(auth.CustomAuthMiddleware())
```

## 扩展邮件功能

### 1. 添加邮件优先级

修改 `internal/mail/sender.go`：

```go
type SendRequest struct {
    // ... 现有字段
    Priority string `json:"priority,omitempty"` // 新增字段
}

func (s *Sender) Send(req *SendRequest) error {
    // ... 现有代码
    
    // 设置优先级
    if req.Priority != "" {
        e.Headers.Set("X-Priority", req.Priority)
    }
    
    // ... 发送邮件
}
```

### 2. 添加自定义邮件头

```go
func (s *Sender) Send(req *SendRequest) error {
    // ... 现有代码
    
    // 添加自定义头
    e.Headers.Set("X-Custom-Header", "value")
    
    // ... 发送邮件
}
```

### 3. 支持邮件队列

创建 `internal/queue/email_queue.go`：

```go
package queue

import (
    "mailservice/internal/mail"
)

type EmailQueue struct {
    jobs chan *mail.SendRequest
}

func NewEmailQueue(workers int) *EmailQueue {
    q := &EmailQueue{
        jobs: make(chan *mail.SendRequest, 100),
    }
    
    // 启动工作协程
    for i := 0; i < workers; i++ {
        go q.worker()
    }
    
    return q
}

func (q *EmailQueue) Enqueue(req *mail.SendRequest) {
    q.jobs <- req
}

func (q *EmailQueue) worker() {
    for req := range q.jobs {
        // 处理邮件发送
        // ...
    }
}
```

## 添加中间件

### 1. 请求日志中间件

```go
func RequestLogMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        
        c.Next()
        
        latency := time.Since(start)
        log.Printf("%s %s %d %v",
            c.Request.Method,
            c.Request.URL.Path,
            c.Writer.Status(),
            latency,
        )
    }
}
```

### 2. 限流中间件

```go
import "golang.org/x/time/rate"

func RateLimitMiddleware() gin.HandlerFunc {
    limiter := rate.NewLimiter(rate.Every(time.Second), 10)
    
    return func(c *gin.Context) {
        if !limiter.Allow() {
            c.JSON(429, gin.H{"error": "请求过于频繁"})
            c.Abort()
            return
        }
        c.Next()
    }
}
```

### 3. 使用中间件

```go
router.Use(RequestLogMiddleware())
router.Use(RateLimitMiddleware())
```

## 集成消息队列

### 使用 Redis 队列

```go
import "github.com/go-redis/redis/v8"

type RedisQueue struct {
    client *redis.Client
}

func NewRedisQueue(addr string) *RedisQueue {
    return &RedisQueue{
        client: redis.NewClient(&redis.Options{
            Addr: addr,
        }),
    }
}

func (q *RedisQueue) EnqueueEmail(req *mail.SendRequest) error {
    data, _ := json.Marshal(req)
    return q.client.LPush(context.Background(), "email_queue", data).Err()
}
```

### 使用 RabbitMQ

```go
import "github.com/streadway/amqp"

func PublishToRabbitMQ(req *mail.SendRequest) error {
    conn, _ := amqp.Dial("amqp://guest:guest@localhost:5672/")
    defer conn.Close()
    
    ch, _ := conn.Channel()
    defer ch.Close()
    
    body, _ := json.Marshal(req)
    
    return ch.Publish(
        "emails",
        "",
        false,
        false,
        amqp.Publishing{
            ContentType: "application/json",
            Body:        body,
        },
    )
}
```

## 添加数据库支持

### 1. 邮件发送记录

```go
type EmailRecord struct {
    ID        int64
    To        string
    Subject   string
    Template  string
    SystemName string
    Status    string
    CreatedAt time.Time
}

func SaveEmailRecord(record *EmailRecord) error {
    // 保存到数据库
    // ...
}
```

### 2. 统计功能

```go
func GetEmailStats(systemName string, start, end time.Time) (*Stats, error) {
    // 查询统计数据
    // ...
}
```

## 添加 Webhook 支持

```go
func (s *HTTPServer) sendMailWithWebhook(c *gin.Context) {
    // 发送邮件
    err := s.mailSender.Send(mailReq)
    
    // 发送 Webhook 通知
    if req.WebhookURL != "" {
        go sendWebhook(req.WebhookURL, err == nil)
    }
    
    // 返回响应
}
```

## 性能优化

### 1. 连接池

```go
type SMTPPool struct {
    pool chan *smtp.Client
}

func NewSMTPPool(size int) *SMTPPool {
    return &SMTPPool{
        pool: make(chan *smtp.Client, size),
    }
}
```

### 2. 模板缓存

模板管理器已经实现了模板缓存，无需额外配置。

### 3. 批量发送优化

```go
func (s *Sender) SendBatch(requests []*SendRequest) error {
    // 批量连接 SMTP
    // 批量发送
    // ...
}
```

## 测试

### 单元测试

```go
func TestSendEmail(t *testing.T) {
    sender := mail.NewSender(cfg, templateMgr)
    req := &mail.SendRequest{
        // ...
    }
    
    err := sender.Send(req)
    assert.NoError(t, err)
}
```

### 集成测试

```go
func TestEmailAPI(t *testing.T) {
    // 启动测试服务器
    // 发送测试请求
    // 验证响应
}
```

## 更多扩展建议

1. **监控集成**：集成 Prometheus、Grafana 等监控工具
2. **日志系统**：集成 ELK、Loki 等日志系统
3. **配置中心**：使用 Consul、etcd 等配置中心
4. **服务发现**：集成服务发现机制
5. **分布式追踪**：集成 Jaeger、Zipkin 等追踪系统

## 贡献

欢迎提交扩展功能的 Pull Request！

