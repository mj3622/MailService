#!/bin/bash

# 发送欢迎注册邮件测试脚本

API_KEY="your-api-key-1"
BASE_URL="http://localhost:8080"

echo "=== 测试发送欢迎注册邮件 ==="

curl -X POST "${BASE_URL}/api/v1/mail/send" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: ${API_KEY}" \
  --max-time 30 \
  --connect-timeout 10 \
  -d '{
    "to": ["user@example.com"],
    "subject": "欢迎注册",
    "template": "welcome",
    "system_name": "我的系统",
    "data": {
      "Username": "张三",
      "ActivationLink": "https://example.com/activate?token=abc123"
    }
  }'

echo -e "\n"
