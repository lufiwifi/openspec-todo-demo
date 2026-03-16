package openapi

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// UserStore 用户存储（内存实现）
type UserStore struct {
	mu       sync.RWMutex
	users    map[string]User   // key: userID
	username map[string]string // key: username, value: userID
	email    map[string]string // key: email, value: userID
	nextID   int64
}

// NewUserStore 创建新的 UserStore
func NewUserStore() *UserStore {
	return &UserStore{
		users:    make(map[string]User),
		username: make(map[string]string),
		email:    make(map[string]string),
		nextID:   1,
	}
}

// Create 创建用户
func (s *UserStore) Create(user User, password string) (User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 检查用户名是否已存在
	if _, exists := s.username[user.Username]; exists {
		return User{}, errors.New("username already exists")
	}

	// 检查邮箱是否已存在
	if _, exists := s.email[user.Email]; exists {
		return User{}, errors.New("email already exists")
	}

	// 生成 ID
	user.Id = fmt.Sprintf("user_%03d", s.nextID)
	s.nextID++

	// 设置密码（外部应已哈希）
	user.Password = password

	// 设置时间
	now := time.Now().UTC()
	user.CreatedAt = now
	user.UpdatedAt = now

	// 存储
	s.users[user.Id] = user
	s.username[user.Username] = user.Id
	s.email[user.Email] = user.Id

	return user, nil
}

// GetByID 通过 ID 获取用户
func (s *UserStore) GetByID(id string) (User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[id]
	return user, exists
}

// GetByUsername 通过用户名获取用户
func (s *UserStore) GetByUsername(username string) (User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	userID, exists := s.username[username]
	if !exists {
		return User{}, false
	}

	user, exists := s.users[userID]
	return user, exists
}

// GetByEmail 通过邮箱获取用户
func (s *UserStore) GetByEmail(email string) (User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	userID, exists := s.email[email]
	if !exists {
		return User{}, false
	}

	user, exists := s.users[userID]
	return user, exists
}

// ExistsUsername 检查用户名是否存在
func (s *UserStore) ExistsUsername(username string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	_, exists := s.username[username]
	return exists
}

// ExistsEmail 检查邮箱是否存在
func (s *UserStore) ExistsEmail(email string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	_, exists := s.email[email]
	return exists
}
