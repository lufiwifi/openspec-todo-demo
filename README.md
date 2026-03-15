# OpenAPI Todo List API Demo

基于 OpenAPI 3.0 规范开发的待办事项管理 API，使用 Go + Gin 框架实现。

## 项目结构

```
openspec-demo/
├── todo-api.yaml          # OpenAPI 规范定义
├── server/                # 生成的服务端代码
│   ├── main.go           # 入口文件
│   ├── go/               # API 实现代码
│   │   ├── api_todos.go      # API 处理器
│   │   ├── store.go          # 内存存储层
│   │   ├── model_*.go        # 数据模型（自动生成）
│   │   └── routers.go        # 路由定义
│   └── go.mod            # Go 模块依赖
├── test_api.sh           # API 测试脚本
└── README.md             # 项目说明
```

## API 功能

- ✅ 创建待办事项 (POST /api/v1/todos)
- ✅ 获取待办事项列表，支持分页和筛选 (GET /api/v1/todos)
- ✅ 获取单个待办事项 (GET /api/v1/todos/:id)
- ✅ 更新待办事项 (PUT /api/v1/todos/:id)
- ✅ 删除待办事项 (DELETE /api/v1/todos/:id)
- ✅ 快捷标记完成 (PATCH /api/v1/todos/:id/complete)

## 快速开始

### 1. 安装依赖

```bash
cd server
go mod tidy
```

### 2. 编译并运行

```bash
go build -o todo-server main.go
./todo-server
```

服务器将在 `http://localhost:8080` 启动。

### 3. 测试 API

```bash
# 创建待办事项
curl -X POST http://localhost:8080/api/v1/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"学习 OpenAPI","priority":"high"}'

# 获取列表
curl http://localhost:8080/api/v1/todos

# 获取单个
curl http://localhost:8080/api/v1/todos/todo_001

# 更新
curl -X PUT http://localhost:8080/api/v1/todos/todo_001 \
  -H "Content-Type: application/json" \
  -d '{"completed":true}'

# 标记完成
curl -X PATCH http://localhost:8080/api/v1/todos/todo_001/complete

# 删除
curl -X DELETE http://localhost:8080/api/v1/todos/todo_001
```

## 使用 OpenAPI Generator 的命令

本项目使用 [OpenAPI Generator](https://openapi-generator.tech/) 从 OpenAPI 规范生成代码。

### 安装 OpenAPI Generator CLI

```bash
# 使用 npm 安装
npm install -g @openapitools/openapi-generator-cli

# 或者使用 Docker
docker pull openapitools/openapi-generator-cli
```

### 生成服务端代码

```bash
# 生成 Go Gin 服务端代码
openapi-generator-cli generate \
  -i todo-api.yaml \
  -g go-gin-server \
  -o server

# 参数说明：
# -i, --input-spec    OpenAPI 规范文件路径
# -g, --generator-name  代码生成器名称
# -o, --output        输出目录
```

### 其他常用命令

```bash
# 查看所有支持的生成器
openapi-generator-cli list

# 验证 OpenAPI 规范
openapi-generator-cli validate -i todo-api.yaml

# 生成客户端代码（例如 Python）
openapi-generator-cli generate \
  -i todo-api.yaml \
  -g python \
  -o client/python

# 生成 HTML 文档
openapi-generator-cli generate \
  -i todo-api.yaml \
  -g html2 \
  -o docs
```

## 技术栈

- **OpenAPI 3.0.3** - API 规范定义
- **Go 1.19+** - 后端语言
- **Gin** - Web 框架
- **OpenAPI Generator** - 代码生成工具

## 测试截图

![API测试](api-test.png)

## 许可证

MIT
