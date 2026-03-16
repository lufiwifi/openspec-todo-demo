package openapi

import (
	"fmt"
	"sync"
	"time"
)

// TodoStore 内存中的待办事项存储
type TodoStore struct {
	mu        sync.RWMutex
	todos     map[string]Todo   // key: todoID
	userTodos map[string][]string // key: userID, value: []todoID
	nextID    int64
}

// NewTodoStore 创建一个新的 TodoStore
func NewTodoStore() *TodoStore {
	return &TodoStore{
		todos:     make(map[string]Todo),
		userTodos: make(map[string][]string),
		nextID:    1,
	}
}

// Create 创建待办事项（关联用户）
func (s *TodoStore) Create(todo Todo, userID string) Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	todo.Id = fmt.Sprintf("todo_%03d", s.nextID)
	s.nextID++

	todo.UserID = userID

	now := time.Now().UTC()
	todo.CreatedAt = now
	todo.UpdatedAt = now

	s.todos[todo.Id] = todo
	s.userTodos[userID] = append(s.userTodos[userID], todo.Id)

	return todo
}

// Get 获取单个待办事项（验证用户权限）
func (s *TodoStore) Get(id string, userID string) (Todo, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	todo, exists := s.todos[id]
	if !exists {
		return Todo{}, false
	}

	// 验证权限
	if todo.UserID != userID {
		return Todo{}, false
	}

	return todo, true
}

// List 获取用户的待办事项列表
func (s *TodoStore) List(userID string, page, limit int, completed *bool) ([]Todo, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 获取用户的所有 todo ID
	todoIDs, exists := s.userTodos[userID]
	if !exists {
		return []Todo{}, 0
	}

	var result []Todo
	for _, id := range todoIDs {
		todo := s.todos[id]

		// 如果指定了 completed 筛选条件
		if completed != nil && todo.Completed != *completed {
			continue
		}
		result = append(result, todo)
	}

	total := len(result)

	// 分页
	start := (page - 1) * limit
	if start >= total {
		return []Todo{}, total
	}

	end := start + limit
	if end > total {
		end = total
	}

	return result[start:end], total
}

// Update 更新待办事项（验证用户权限）
func (s *TodoStore) Update(id string, userID string, updates UpdateTodoRequest) (Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	todo, exists := s.todos[id]
	if !exists {
		return Todo{}, false
	}

	// 验证权限
	if todo.UserID != userID {
		return Todo{}, false
	}

	// 只更新非零值字段
	if updates.Title != "" {
		todo.Title = updates.Title
	}
	if updates.Description != "" {
		todo.Description = updates.Description
	}
	// bool 类型直接更新
	todo.Completed = updates.Completed

	if updates.Priority != "" {
		todo.Priority = updates.Priority
	}

	// DueDate 是 time.Time 类型，零值表示未设置
	if !updates.DueDate.IsZero() {
		todo.DueDate = updates.DueDate
	}

	todo.UpdatedAt = time.Now().UTC()
	s.todos[id] = todo

	return todo, true
}

// Delete 删除待办事项（验证用户权限）
func (s *TodoStore) Delete(id string, userID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	todo, exists := s.todos[id]
	if !exists {
		return false
	}

	// 验证权限
	if todo.UserID != userID {
		return false
	}

	delete(s.todos, id)

	// 从 userTodos 中移除
	if todoIDs, ok := s.userTodos[userID]; ok {
		for i, tid := range todoIDs {
			if tid == id {
				s.userTodos[userID] = append(todoIDs[:i], todoIDs[i+1:]...)
				break
			}
		}
	}

	return true
}

// Complete 标记为已完成（验证用户权限）
func (s *TodoStore) Complete(id string, userID string) (Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	todo, exists := s.todos[id]
	if !exists {
		return Todo{}, false
	}

	// 验证权限
	if todo.UserID != userID {
		return Todo{}, false
	}

	todo.Completed = true
	todo.UpdatedAt = time.Now().UTC()
	s.todos[id] = todo

	return todo, true
}
