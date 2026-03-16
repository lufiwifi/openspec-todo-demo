# Design: User Authentication System

## Architecture Overview

```
┌─────────────────┐
│   HTTP Client   │
└────────┬────────┘
         │
         ▼
┌─────────────────┐     ┌─────────────────┐
│  Auth Middleware │────▶│  JWT Validation │
└────────┬────────┘     └─────────────────┘
         │
         ▼
┌─────────────────┐     ┌─────────────────┐
│  Auth Handler   │────▶│  User Store     │
└────────┬────────┘     └────────┬────────┘
         │                       │
         ▼                       ▼
┌─────────────────┐     ┌─────────────────┐
│  Bcrypt Hash    │     │  Memory Storage │
└─────────────────┘     └─────────────────┘
```

## Key Design Decisions

### 1. 存储选择
- **方案**: 继续使用内存存储（map）
- **理由**: 保持简单，专注于认证流程本身
- **替代方案**: 后续可迁移到数据库（SQLite/PostgreSQL）

### 2. 密码加密
- **方案**: bcrypt (golang.org/x/crypto/bcrypt)
- **成本因子**: 10 (平衡安全性和性能)
- **理由**: 行业标准，Go 标准库支持

### 3. JWT 实现
- **库**: github.com/golang-jwt/jwt/v5
- **签名算法**: HS256 (HMAC + SHA256)
- **密钥管理**: 环境变量 `JWT_SECRET`
- **理由**: 最广泛使用的 JWT 库，文档完善

### 4. 中间件设计
```go
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 1. 提取 Authorization 头
        // 2. 解析 Bearer Token
        // 3. 验证 JWT
        // 4. 将用户信息存入 Context
        // 5. 继续处理请求 或 返回 401
    }
}
```

### 5. 数据结构

#### UserStore（新增）
```go
type UserStore struct {
    mu       sync.RWMutex
    users    map[string]User        // key: userID
    username map[string]string      // key: username, value: userID
    email    map[string]string      // key: email, value: userID
}
```

#### TodoStore 修改
```go
type TodoStore struct {
    // 原有字段
    
    // 新增：按用户索引
    userTodos map[string][]string   // key: userID, value: []todoID
}
```

## Security Considerations

1. **密码安全**
   - 使用 bcrypt 存储，不保存明文
   - 密码最小长度 6 位

2. **JWT 安全**
   - 使用强密钥（32+ 字符）
   - 设置合理的过期时间（24h）
   - Token 不存储敏感信息

3. **API 安全**
   - 所有敏感操作需要认证
   - 用户只能访问自己的数据
   - 错误信息不泄露系统信息

## API Routes

```
公开路由（无需认证）：
  POST /api/v1/auth/register
  POST /api/v1/auth/login

受保护路由（需要认证）：
  GET  /api/v1/auth/me
  GET  /api/v1/todos
  POST /api/v1/todos
  ... (所有 Todo 接口)
```
