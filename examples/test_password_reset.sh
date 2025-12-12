#!/bin/bash

# 发送密码重置邮件测试脚本

API_KEY="your-api-key-1"
BASE_URL="http://localhost:8080"

echo "=== 测试发送密码重置邮件 ==="

curl -X POST "${BASE_URL}/api/v1/mail/send" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: ${API_KEY}" \
  --max-time 30 \
  --connect-timeout 10 \
  -d '{
    "to": ["user@example.com"],
    "subject": "密码重置",
    "template": "password_reset",
    "system_name": "我的系统",
    "data": {
      "ResetLink": "https://example.com/reset?token=xyz789",
      "ExpireHours": "24"
    }
  }'

echo -e "\n"
