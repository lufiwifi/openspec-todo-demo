#!/bin/bash

echo "=== OpenAPI Todo API 测试脚本 ==="
echo ""

BASE_URL="http://127.0.0.1:8080/api/v1"

echo "1. 获取待办事项列表（空）"
curl -s "$BASE_URL/todos"
echo ""
echo ""

echo "2. 创建待办事项"
TODO1=$(curl -s -X POST "$BASE_URL/todos" \
  -H "Content-Type: application/json" \
  -d '{"title":"学习 OpenAPI 规范","description":"阅读官方文档并完成示例","priority":"high"}')
echo "$TODO1"
echo ""

# 提取 ID
ID1=$(echo "$TODO1" | grep -o '"id":"[^"]*"' | cut -d'"' -f4)
echo "创建的任务ID: $ID1"
echo ""

echo "3. 再创建一个待办事项"
TODO2=$(curl -s -X POST "$BASE_URL/todos" \
  -H "Content-Type: application/json" \
  -d '{"title":"编写 Go 代码","description":"基于 OpenAPI 规范生成代码","priority":"medium"}')
echo "$TODO2"
echo ""

echo "4. 获取待办事项列表"
curl -s "$BASE_URL/todos"
echo ""
echo ""

echo "5. 获取单个待办事项"
curl -s "$BASE_URL/todos/$ID1"
echo ""
echo ""

echo "6. 更新待办事项"
curl -s -X PUT "$BASE_URL/todos/$ID1" \
  -H "Content-Type: application/json" \
  -d '{"title":"学习 OpenAPI 规范 - 已更新","completed":true}'
echo ""
echo ""

echo "7. 标记为完成（快捷接口）"
curl -s -X PATCH "$BASE_URL/todos/$ID1/complete"
echo ""
echo ""

echo "8. 筛选已完成的待办事项"
curl -s "$BASE_URL/todos?completed=true"
echo ""
echo ""

echo "9. 删除待办事项"
curl -s -X DELETE "$BASE_URL/todos/$ID1" -w "HTTP状态: %{http_code}\n"
echo ""

echo "10. 获取最终的待办事项列表"
curl -s "$BASE_URL/todos"
echo ""
echo ""

echo "=== 测试完成 ==="
