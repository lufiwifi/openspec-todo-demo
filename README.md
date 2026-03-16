# OpenSpec Demo - Todo API with User Authentication

基于 [OpenSpec](https://github.com/Fission-AI/OpenSpec) 规范驱动开发的 Todo List API，包含完整的用户认证系统。

## 项目亮点

✅ **OpenSpec 工作流完整演示**：proposal → specs → design → tasks → implementation → archive  
✅ **用户认证系统**：JWT Token、bcrypt 加密、受保护路由  
✅ **数据隔离**：每个用户只能访问自己的待办事项  
✅ **完整的 API**：注册、登录、CRUD、筛选、分页

## 快速开始

```bash
cd server
go mod tidy
go build -o todo-server main.go
./todo-server
```

服务器在 `http://localhost:8080` 启动。

## API 端点

### 认证（公开）
- `POST /api/v1/auth/register` - 用户注册
- `POST /api/v1/auth/login` - 用户登录

### 用户（需认证）
- `GET /api/v1/auth/me` - 获取当前用户信息

### 待办事项（需认证）
- `GET /api/v1/todos` - 获取列表（支持分页、筛选）
- `POST /api/v1/todos` - 创建
- `GET /api/v1/todos/:id` - 获取单个
- `PUT /api/v1/todos/:id` - 更新
- `DELETE /api/v1/todos/:id` - 删除
- `PATCH /api/v1/todos/:id/complete` - 快捷标记完成

## 测试示例

```bash
# 1. 注册
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"john","password":"123456"}' | \
  grep -o '"token":"[^"]*"' | cut -d'"' -f4)

# 2. 使用 Token 访问受保护接口
curl http://localhost:8080/api/v1/todos \
  -H "Authorization: Bearer $TOKEN"
```

## OpenSpec 工作流演示

本项目完整演示了 OpenSpec 的规范驱动开发流程：

```
1. 起草提案 (opsx:propose)
   └── openspec/changes/add-user-auth/proposal.md

2. 规范定义 (specs/)
   └── openspec/changes/add-user-auth/specs/auth-spec.md

3. 技术设计 (design.md)
   └── openspec/changes/add-user-auth/design.md

4. 任务清单 (tasks.md)
   └── openspec/changes/add-user-auth/tasks.md

5. AI 实施 (opsx:apply)
   └── 根据 tasks.md 逐步实现代码

6. 归档 (opsx:archive)
   └── openspec/changes/archive/2026-03-16-add-user-auth/
```

查看 `openspec/changes/archive/2026-03-16-add-user-auth/` 了解完整的变更历史。

## 项目结构

```
openspec-demo/
├── openspec/                      # OpenSpec 目录
│   ├── changes/archive/           # 已归档的变更
│   │   └── 2026-03-16-add-user-auth/
│   │       ├── proposal.md        # 提案
│   │       ├── specs/             # 规范
│   │       ├── design.md          # 设计
│   │       └── tasks.md           # 任务清单
│   └── ...
├── server/                        # Go 服务端
│   ├── main.go
│   ├── go/
│   │   ├── api_auth.go           # 认证 API
│   │   ├── api_todos.go          # Todo API
│   │   ├── middleware_auth.go    # JWT 中间件
│   │   ├── store_user.go         # 用户存储
│   │   ├── store.go              # Todo 存储
│   │   ├── utils_jwt.go          # JWT 工具
│   │   └── utils_password.go     # 密码工具
│   └── todo-server               # 可执行文件
└── README.md
```

## 技术栈

- **Go 1.19+** + **Gin** 框架
- **JWT** 身份验证 (github.com/golang-jwt/jwt/v5)
- **bcrypt** 密码加密 (golang.org/x/crypto/bcrypt)
- **OpenSpec** 规范驱动开发

## 许可证

MIT
