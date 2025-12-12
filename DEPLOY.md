# 部署文档

本文档说明如何将邮件服务部署到生产环境。

## 目录

- [本地打包](#本地打包)
- [服务器部署](#服务器部署)
- [Docker 部署](#docker-部署)
- [Kubernetes 部署](#kubernetes-部署)
- [监控和维护](#监控和维护)

## 本地打包

### macOS/Linux 打包

```bash
# 构建 Linux x86_64 版本
make build-linux

# 构建 Linux ARM64 版本
make build-linux-arm64

# 创建部署包
make deploy
```

### Windows 打包

```bash
# 构建 Linux x86_64 版本
set GOOS=linux
set GOARCH=amd64
go build -o bin/mailservice-linux-amd64.exe main.go
```

## 服务器部署

### 1. 准备部署文件

```bash
# 创建部署目录
mkdir -p deploy
cd deploy

# 复制文件
cp ../bin/mailservice-linux-amd64 ./mailservice
cp -r ../config ./config
cp -r ../templates ./templates

# 编辑配置
nano config/config.yaml
```

### 2. 上传到服务器

```bash
# 使用 SCP
scp -r deploy/ user@your-server:/opt/mailservice/

# 或使用 rsync（推荐）
rsync -avz deploy/ user@your-server:/opt/mailservice/
```

### 3. 服务器端配置

```bash
# SSH 登录服务器
ssh user@your-server

# 进入部署目录
cd /opt/mailservice

# 设置权限
chmod +x mailservice
chmod 600 config/config.yaml
```

### 4. 使用 systemd 管理服务

创建 `/etc/systemd/system/mailservice.service`：

```ini
[Unit]
Description=Mail Service
After=network.target

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/mailservice
ExecStart=/opt/mailservice/mailservice -config /opt/mailservice/config/config.yaml
Restart=always
RestartSec=5
StandardOutput=journal
StandardError=journal

# 环境变量
Environment="CONFIG_PATH=/opt/mailservice/config/config.yaml"

[Install]
WantedBy=multi-user.target
```

启动服务：

```bash
sudo systemctl daemon-reload
sudo systemctl start mailservice
sudo systemctl enable mailservice
sudo systemctl status mailservice
```

### 5. 使用 Nginx 反向代理

创建 Nginx 配置 `/etc/nginx/sites-available/mailservice`：

```nginx
server {
    listen 80;
    server_name mail.yourdomain.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

启用配置：

```bash
sudo ln -s /etc/nginx/sites-available/mailservice /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

### 6. 配置 SSL/TLS

使用 Let's Encrypt：

```bash
sudo apt install certbot python3-certbot-nginx
sudo certbot --nginx -d mail.yourdomain.com
```

## Docker 部署

### 1. 创建 Dockerfile

```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o mailservice main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/mailservice .
COPY --from=builder /app/config ./config
COPY --from=builder /app/templates ./templates

EXPOSE 8080
CMD ["./mailservice", "-config", "config/config.yaml"]
```

### 2. 构建镜像

```bash
docker build -t mailservice:latest .
```

### 3. 运行容器

```bash
docker run -d \
  --name mailservice \
  -p 8080:8080 \
  -v $(pwd)/config:/root/config \
  -v $(pwd)/templates:/root/templates \
  mailservice:latest
```

### 4. 使用 Docker Compose

创建 `docker-compose.yml`：

```yaml
version: '3.8'

services:
  mailservice:
    build: .
    ports:
      - "8080:8080"
    volumes:
      - ./config:/root/config
      - ./templates:/root/templates
    restart: unless-stopped
    environment:
      - CONFIG_PATH=/root/config/config.yaml
```

启动：

```bash
docker-compose up -d
```

## Kubernetes 部署

### 1. 创建 Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: mailservice
spec:
  replicas: 3
  selector:
    matchLabels:
      app: mailservice
  template:
    metadata:
      labels:
        app: mailservice
    spec:
      containers:
      - name: mailservice
        image: mailservice:latest
        ports:
        - containerPort: 8080
        volumeMounts:
        - name: config
          mountPath: /root/config
        - name: templates
          mountPath: /root/templates
      volumes:
      - name: config
        configMap:
          name: mailservice-config
      - name: templates
        configMap:
          name: mailservice-templates
```

### 2. 创建 Service

```yaml
apiVersion: v1
kind: Service
metadata:
  name: mailservice
spec:
  selector:
    app: mailservice
  ports:
  - port: 80
    targetPort: 8080
  type: LoadBalancer
```

### 3. 创建 ConfigMap

```bash
kubectl create configmap mailservice-config \
  --from-file=config/config.yaml

kubectl create configmap mailservice-templates \
  --from-file=templates/
```

## 监控和维护

### 日志管理

#### systemd 日志

```bash
# 查看日志
sudo journalctl -u mailservice -f

# 查看最近 100 行
sudo journalctl -u mailservice -n 100

# 查看特定时间段的日志
sudo journalctl -u mailservice --since "2023-12-01" --until "2023-12-02"
```

#### 日志轮转

创建 `/etc/logrotate.d/mailservice`：

```
/var/log/mailservice/*.log {
    daily
    rotate 7
    compress
    delaycompress
    missingok
    notifempty
    create 0640 www-data www-data
    sharedscripts
}
```

### 性能监控

#### 使用 Prometheus

添加指标端点：

```go
import "github.com/prometheus/client_golang/prometheus"

var (
    emailsSent = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "emails_sent_total",
            Help: "Total number of emails sent",
        },
        []string{"status"},
    )
)
```

#### 健康检查

```bash
# 定期检查
watch -n 5 'curl -s http://localhost:8080/health'
```

### 备份

```bash
# 备份配置
tar -czf mailservice-backup-$(date +%Y%m%d).tar.gz \
  /opt/mailservice/config \
  /opt/mailservice/templates
```

### 更新服务

```bash
# 1. 停止服务
sudo systemctl stop mailservice

# 2. 备份
cp /opt/mailservice/mailservice /opt/mailservice/mailservice.backup

# 3. 上传新版本
scp bin/mailservice-linux-amd64 user@server:/opt/mailservice/mailservice

# 4. 设置权限
chmod +x /opt/mailservice/mailservice

# 5. 启动服务
sudo systemctl start mailservice

# 6. 检查状态
sudo systemctl status mailservice
```

## 安全建议

1. **防火墙配置**
   ```bash
   sudo ufw allow 80/tcp
   sudo ufw allow 443/tcp
   sudo ufw deny 8080/tcp  # 不直接暴露内部端口
   ```

2. **文件权限**
   ```bash
   chmod 600 config/config.yaml
   chown www-data:www-data /opt/mailservice
   ```

3. **API Key 管理**
   - 使用密钥管理服务（如 HashiCorp Vault）
   - 定期轮换 API Key
   - 为不同环境使用不同的 API Key

4. **网络安全**
   - 使用 HTTPS
   - 限制访问 IP（使用 Nginx 或防火墙）
   - 考虑使用 VPN 或内网访问

## 故障排查

### 服务无法启动

```bash
# 检查配置文件
/opt/mailservice/mailservice -config /opt/mailservice/config/config.yaml

# 检查端口占用
sudo lsof -i :8080
```

### 邮件发送失败

1. 检查 SMTP 配置
2. 测试 SMTP 连接：
   ```bash
   telnet smtp.example.com 587
   ```
3. 查看详细日志
4. 检查防火墙规则

### 性能问题

1. 检查系统资源：
   ```bash
   top
   free -h
   ```
2. 检查连接数：
   ```bash
   netstat -an | grep :8080 | wc -l
   ```
3. 优化配置（增加 worker 数量等）

## 高可用部署

### 使用负载均衡器

```nginx
upstream mailservice {
    least_conn;
    server 192.168.1.10:8080;
    server 192.168.1.11:8080;
    server 192.168.1.12:8080;
}

server {
    location / {
        proxy_pass http://mailservice;
    }
}
```

### 使用 Keepalived

配置虚拟 IP，实现故障转移。

## 更多信息

- [使用文档](USAGE.md) - 详细的使用说明
- [扩展文档](EXTEND.md) - 如何扩展功能

