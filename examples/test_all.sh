#!/bin/bash

# 运行所有测试脚本

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "=========================================="
echo "邮件服务 API 测试套件"
echo "=========================================="
echo ""

# 健康检查
echo "[1/4] 健康检查测试"
bash "${SCRIPT_DIR}/test_health.sh"
echo ""

# 验证码邮件
echo "[2/4] 验证码邮件测试"
bash "${SCRIPT_DIR}/test_verification_code.sh"
echo ""

# 欢迎邮件
echo "[3/4] 欢迎注册邮件测试"
bash "${SCRIPT_DIR}/test_welcome.sh"
echo ""

# 密码重置邮件
echo "[4/4] 密码重置邮件测试"
bash "${SCRIPT_DIR}/test_password_reset.sh"
echo ""

echo "=========================================="
echo "所有测试完成"
echo "=========================================="
