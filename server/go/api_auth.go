package openapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthAPI 认证 API 处理器
type AuthAPI struct {
	userStore  *UserStore
	jwtConfig  JWTConfig
}

// NewAuthAPI 创建 AuthAPI 实例
func NewAuthAPI(userStore *UserStore, jwtConfig JWTConfig) *AuthAPI {
	return &AuthAPI{
		userStore:  userStore,
		jwtConfig:  jwtConfig,
	}
}

// Register 用户注册
// POST /api/v1/auth/register
func (api *AuthAPI) Register(c *gin.Context) {
	var request RegisterRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 检查用户名是否已存在
	if api.userStore.ExistsUsername(request.Username) {
		c.JSON(http.StatusConflict, ErrorResponse{
			Code:    http.StatusConflict,
			Message: "用户名已存在",
		})
		return
	}

	// 检查邮箱是否已存在
	if api.userStore.ExistsEmail(request.Email) {
		c.JSON(http.StatusConflict, ErrorResponse{
			Code:    http.StatusConflict,
			Message: "邮箱已存在",
		})
		return
	}

	// 哈希密码
	hashedPassword, err := HashPassword(request.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "密码加密失败",
		})
		return
	}

	// 创建用户
	user := User{
		Username: request.Username,
		Email:    request.Email,
	}

	created, err := api.userStore.Create(user, hashedPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "创建用户失败: " + err.Error(),
		})
		return
	}

	// 返回响应（不包含密码）
	c.JSON(http.StatusCreated, UserResponse{
		Code:    0,
		Message: "success",
		Data:    created,
	})
}

// Login 用户登录
// POST /api/v1/auth/login
func (api *AuthAPI) Login(c *gin.Context) {
	var request LoginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 查找用户
	user, exists := api.userStore.GetByUsername(request.Username)
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Code:    http.StatusUnauthorized,
			Message: "用户名或密码错误",
		})
		return
	}

	// 验证密码
	if !CheckPassword(request.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Code:    http.StatusUnauthorized,
			Message: "用户名或密码错误",
		})
		return
	}

	// 生成 JWT Token
	token, expiresAt, err := GenerateToken(user, api.jwtConfig)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "生成 Token 失败",
		})
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, AuthResponseWrapper{
		Code:    0,
		Message: "success",
		Data: AuthResponse{
			User: User{
				Id:        user.Id,
				Username:  user.Username,
				Email:     user.Email,
				CreatedAt: user.CreatedAt,
				UpdatedAt: user.UpdatedAt,
			},
			Token:     token,
			ExpiresAt: expiresAt,
		},
	})
}

// GetMe 获取当前用户信息
// GET /api/v1/auth/me
func (api *AuthAPI) GetMe(c *gin.Context) {
	userID, exists := GetCurrentUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Code:    http.StatusUnauthorized,
			Message: "未授权",
		})
		return
	}

	user, exists := api.userStore.GetByID(userID)
	if !exists {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Code:    http.StatusNotFound,
			Message: "用户不存在",
		})
		return
	}

	c.JSON(http.StatusOK, UserResponse{
		Code:    0,
		Message: "success",
		Data:    user,
	})
}
