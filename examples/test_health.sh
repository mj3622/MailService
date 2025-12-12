#!/bin/bash

# 健康检查测试脚本

BASE_URL="http://localhost:8080"

echo "=== 测试健康检查端点 ==="

curl -X GET "${BASE_URL}/health"

echo -e "\n"
