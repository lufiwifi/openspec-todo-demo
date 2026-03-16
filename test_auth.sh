#!/bin/bash

BASE_URL="http://127.0.0.1:8080/api/v1"

echo "=== OpenSpec 用户认证系统测试 ==="
echo ""

sleep 1

echo "1. 访问受保护接口（无 Token）- 应该返回 401"
curl -s "$BASE_URL/todos"
echo ""

echo "2. 注册用户"
REGISTER=$(curl -s -X POST "$BASE_URL/auth/register" \
  -H "Content-Type: application/json" \
  -d '{"username":"john","email":"john@example.com","password":"123456"}')
echo "$REGISTER"

echo ""
echo "3. 登录"
LOGIN=$(curl -s -X POST "$BASE_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"username":"john","password":"123456"}')
echo "$LOGIN"

# 提取 Token
TOKEN=$(echo "$LOGIN" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
echo ""
echo "Token: ${TOKEN:0:50}..."

echo ""
echo "4. 获取当前用户信息"
curl -s "$BASE_URL/auth/me" -H "Authorization: Bearer $TOKEN"

echo ""
echo "5. 创建待办事项"
TODO=$(curl -s -X POST "$BASE_URL/todos" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"title":"学习 OpenSpec","priority":"high"}')
echo "$TODO"

echo ""
echo "6. 获取待办列表"
curl -s "$BASE_URL/todos" -H "Authorization: Bearer $TOKEN"

echo ""
echo "=== 测试完成 ==="
