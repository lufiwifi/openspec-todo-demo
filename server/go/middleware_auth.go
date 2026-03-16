package openapi

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// ContextKey 用于 Gin Context 的键
type ContextKey string

const (
	// ContextKeyUserID 用户 ID 键
	ContextKeyUserID ContextKey = "userID"
	// ContextKeyUsername 用户名键
	ContextKeyUsername ContextKey = "username"
)

// JWTConfigFromEnv 从环境变量获取 JWT 配置
func JWTConfigFromEnv() JWTConfig {
	config := DefaultJWTConfig
	// 这里可以从环境变量读取，简化处理使用默认值
	// secret := os.Getenv("JWT_SECRET")
	// if secret != "" {
	//     config.Secret = secret
	// }
	return config
}

// AuthMiddleware JWT 认证中间件
func AuthMiddleware(jwtConfig JWTConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 提取 Authorization 头
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Code:    http.StatusUnauthorized,
				Message: "缺少 Authorization 头",
			})
			c.Abort()
			return
		}

		// 解析 Bearer Token
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && strings.ToLower(parts[0]) == "bearer") {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Code:    http.StatusUnauthorized,
				Message: "Authorization 格式错误，应为 Bearer {token}",
			})
			c.Abort()
			return
		}

		// 验证 Token
		claims, err := ValidateToken(parts[1], jwtConfig)
		if err != nil {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Code:    http.StatusUnauthorized,
				Message: "无效的 Token: " + err.Error(),
			})
			c.Abort()
			return
		}

		// 将用户信息存入 Context
		c.Set(string(ContextKeyUserID), claims.UserID)
		c.Set(string(ContextKeyUsername), claims.Username)

		c.Next()
	}
}

// GetCurrentUserID 从 Context 获取当前用户 ID
func GetCurrentUserID(c *gin.Context) (string, bool) {
	userID, exists := c.Get(string(ContextKeyUserID))
	if !exists {
		return "", false
	}
	return userID.(string), true
}

// GetCurrentUsername 从 Context 获取当前用户名
func GetCurrentUsername(c *gin.Context) (string, bool) {
	username, exists := c.Get(string(ContextKeyUsername))
	if !exists {
		return "", false
	}
	return username.(string), true
}

// GetCurrentUser 从 Context 获取当前用户信息
func GetCurrentUser(c *gin.Context) (userID string, username string, exists bool) {
	userID, exists = GetCurrentUserID(c)
	if !exists {
		return "", "", false
	}
	username, _ = GetCurrentUsername(c)
	return userID, username, true
}
