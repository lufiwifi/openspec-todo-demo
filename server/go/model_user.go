package openapi

import (
	"time"
)

// User 用户模型
type User struct {
	// 用户唯一标识
	Id string `json:"id"`

	// 用户名
	Username string `json:"username"`

	// 邮箱
	Email string `json:"email"`

	// 密码（bcrypt 哈希，不返回给客户端）
	Password string `json:"-"`

	// 创建时间
	CreatedAt time.Time `json:"createdAt"`

	// 更新时间
	UpdatedAt time.Time `json:"updatedAt"`
}
