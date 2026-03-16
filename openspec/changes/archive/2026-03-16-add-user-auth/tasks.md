# Tasks: User Authentication System

## Phase 1: 基础认证模块

### 1.1 用户模型和存储层
- [ ] 创建 `model_user.go` - 定义 User 结构体
- [ ] 创建 `store_user.go` - 实现 UserStore
  - [ ] `Create(user User) (User, error)` - 创建用户，检查用户名/邮箱唯一性
  - [ ] `GetByID(id string) (User, bool)` - 通过 ID 获取用户
  - [ ] `GetByUsername(username string) (User, bool)` - 通过用户名获取用户
  - [ ] `GetByEmail(email string) (User, bool)` - 通过邮箱获取用户

### 1.2 密码工具
- [ ] 创建 `utils/password.go`
  - [ ] `HashPassword(password string) (string, error)` - bcrypt 加密
  - [ ] `CheckPassword(password, hash string) bool` - 密码验证

### 1.3 JWT 工具
- [ ] 创建 `utils/jwt.go`
  - [ ] `GenerateToken(user User) (string, time.Time, error)` - 生成 Token
  - [ ] `ValidateToken(tokenString string) (*Claims, error)` - 验证 Token

## Phase 2: API 处理器

### 2.1 认证处理器
- [ ] 创建 `api_auth.go` - AuthAPI 结构体
- [ ] 实现 `Register(c *gin.Context)` - 注册接口
- [ ] 实现 `Login(c *gin.Context)` - 登录接口
- [ ] 实现 `GetMe(c *gin.Context)` - 获取当前用户信息

### 2.2 认证中间件
- [ ] 创建 `middleware/auth.go`
- [ ] 实现 `AuthMiddleware()` - JWT 验证中间件
- [ ] 实现 `GetCurrentUser(c *gin.Context)` - 从 Context 获取用户信息

## Phase 3: Todo API 改造

### 3.1 模型更新
- [ ] 修改 `model_todo.go` - 添加 UserID 字段
- [ ] 修改 `CreateTodoRequest` - 移除 UserID（从 Token 获取）

### 3.2 存储层更新
- [ ] 修改 `store.go` - TodoStore 添加 userTodos 索引
- [ ] 更新 `Create` 方法 - 关联当前用户
- [ ] 更新 `List` 方法 - 只查询当前用户的待办
- [ ] 更新 `Get` 方法 - 验证待办属于当前用户
- [ ] 更新 `Update` 方法 - 验证待办属于当前用户
- [ ] 更新 `Delete` 方法 - 验证待办属于当前用户
- [ ] 更新 `Complete` 方法 - 验证待办属于当前用户

### 3.3 处理器更新
- [ ] 修改 `api_todos.go` - 从 Context 获取当前用户 ID
- [ ] 更新所有方法 - 使用当前用户 ID 操作数据

## Phase 4: 路由和集成

### 4.1 路由配置
- [ ] 修改 `routers.go` - 添加认证路由组
- [ ] 公开路由：/auth/register, /auth/login
- [ ] 受保护路由：所有其他接口使用 AuthMiddleware

### 4.2 主程序更新
- [ ] 修改 `main.go` - 初始化 UserStore，传入 JWT 密钥

### 4.3 环境变量
- [ ] 添加 `.env.example` - JWT_SECRET 示例
- [ ] 更新 README - 说明环境变量配置

## Phase 5: 测试

### 5.1 单元测试
- [ ] 测试密码哈希和验证
- [ ] 测试 JWT 生成和验证
- [ ] 测试用户存储 CRUD

### 5.2 API 测试
- [ ] 测试注册流程（成功/失败场景）
- [ ] 测试登录流程（成功/失败场景）
- [ ] 测试受保护接口（带/不带 Token）
- [ ] 测试数据隔离（用户 A 不能访问用户 B 的数据）
- [ ] 更新 `test_api.sh` - 添加认证测试用例

## 验收标准

- [ ] 所有任务完成
- [ ] 所有测试通过
- [ ] 代码审查通过
- [ ] 文档已更新
