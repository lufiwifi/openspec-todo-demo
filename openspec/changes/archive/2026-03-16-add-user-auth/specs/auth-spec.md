# Specification: User Authentication System

## 1. User Model

```go
type User struct {
    ID        string    `json:"id"`
    Username  string    `json:"username"`
    Email     string    `json:"email"`
    Password  string    `json:"-"` // 不返回给客户端
    CreatedAt time.Time `json:"createdAt"`
    UpdatedAt time.Time `json:"updatedAt"`
}
```

## 2. API Endpoints

### 2.1 用户注册
- **POST** `/api/v1/auth/register`
- **Request Body**:
  ```json
  {
    "username": "string (3-20字符, 必填)",
    "email": "string (有效邮箱, 必填)",
    "password": "string (6-50字符, 必填)"
  }
  ```
- **Response 201**:
  ```json
  {
    "code": 0,
    "message": "success",
    "data": {
      "id": "user_001",
      "username": "john",
      "email": "john@example.com",
      "createdAt": "2026-03-16T08:00:00Z"
    }
  }
  ```
- **Errors**: 400 (参数错误), 409 (用户名/邮箱已存在)

### 2.2 用户登录
- **POST** `/api/v1/auth/login`
- **Request Body**:
  ```json
  {
    "username": "string (必填)",
    "password": "string (必填)"
  }
  ```
- **Response 200**:
  ```json
  {
    "code": 0,
    "message": "success",
    "data": {
      "user": {
        "id": "user_001",
        "username": "john",
        "email": "john@example.com"
      },
      "token": "eyJhbGciOiJIUzI1NiIs...",
      "expiresAt": "2026-03-17T08:00:00Z"
    }
  }
  ```
- **Errors**: 400 (参数错误), 401 (用户名或密码错误)

### 2.3 获取当前用户信息
- **GET** `/api/v1/auth/me`
- **Headers**: `Authorization: Bearer <token>`
- **Response 200**:
  ```json
  {
    "code": 0,
    "message": "success",
    "data": {
      "id": "user_001",
      "username": "john",
      "email": "john@example.com",
      "createdAt": "2026-03-16T08:00:00Z"
    }
  }
  ```
- **Errors**: 401 (未授权/Token 无效)

## 3. Todo API 变更

所有现有的 Todo 接口都需要身份验证：

- **GET** `/api/v1/todos` → 只返回当前用户的待办事项
- **POST** `/api/v1/todos` → 创建的待办事项关联当前用户
- **GET** `/api/v1/todos/:id` → 只能访问自己的待办事项
- **PUT** `/api/v1/todos/:id` → 只能更新自己的待办事项
- **DELETE** `/api/v1/todos/:id` → 只能删除自己的待办事项

Todo 模型需要添加 UserID 字段：
```go
type Todo struct {
    // ... 原有字段
    UserID string `json:"userId"` // 关联用户
}
```

## 4. JWT Token 规范

- **算法**: HS256
- **密钥**: 从环境变量 `JWT_SECRET` 读取
- **有效期**: 24 小时
- **载荷内容**:
  ```json
  {
    "sub": "user_001",      // 用户ID
    "username": "john",     // 用户名
    "iat": 1710576000,      // 签发时间
    "exp": 1710662400       // 过期时间
  }
  ```

## 5. 认证中间件

- 从 `Authorization: Bearer <token>` 头中提取 Token
- 验证 Token 有效性
- 将用户信息（userID, username）存入 Gin Context
- 验证失败返回 401 Unauthorized
