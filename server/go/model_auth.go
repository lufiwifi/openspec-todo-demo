package openapi

import (
	"time"
)

// RegisterRequest 用户注册请求
type RegisterRequest struct {
	// 用户名（3-20字符）
	Username string `json:"username" binding:"required,min=3,max=20"`

	// 邮箱
	Email string `json:"email" binding:"required,email"`

	// 密码（6-50字符）
	Password string `json:"password" binding:"required,min=6,max=50"`
}

// LoginRequest 用户登录请求
type LoginRequest struct {
	// 用户名
	Username string `json:"username" binding:"required"`

	// 密码
	Password string `json:"password" binding:"required"`
}

// AuthResponse 认证响应数据
type AuthResponse struct {
	// 用户信息
	User User `json:"user"`

	// JWT Token
	Token string `json:"token"`

	// Token 过期时间
	ExpiresAt time.Time `json:"expiresAt"`
}

// UserResponse 用户响应
type UserResponse struct {
	Code    int32  `json:"code"`
	Message string `json:"message"`
	Data    User   `json:"data"`
}

// AuthResponseWrapper 认证响应包装
type AuthResponseWrapper struct {
	Code    int32        `json:"code"`
	Message string       `json:"message"`
	Data    AuthResponse `json:"data"`
}
