#!/bin/bash

# 发送验证码邮件测试脚本

API_KEY="your-api-key-1"
BASE_URL="http://localhost:8080"

echo "=== 测试发送验证码邮件 ==="

curl -X POST "${BASE_URL}/api/v1/mail/send" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: ${API_KEY}" \
  --max-time 30 \
  --connect-timeout 10 \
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

echo -e "\n"
