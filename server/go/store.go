package openapi

import (
	"fmt"
	"sync"
	"time"
)

// TodoStore 内存中的待办事项存储
type TodoStore struct {
	mu     sync.RWMutex
	todos  map[string]Todo
	nextID int64
}

// NewTodoStore 创建一个新的 TodoStore
func NewTodoStore() *TodoStore {
	return &TodoStore{
		todos:  make(map[string]Todo),
		nextID: 1,
	}
}

// Create 创建待办事项
func (s *TodoStore) Create(todo Todo) Todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	todo.Id = fmt.Sprintf("todo_%03d", s.nextID)
	s.nextID++
	
	now := time.Now().UTC()
	todo.CreatedAt = now
	todo.UpdatedAt = now
	
	s.todos[todo.Id] = todo
	return todo
}

// Get 获取单个待办事项
func (s *TodoStore) Get(id string) (Todo, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	todo, exists := s.todos[id]
	return todo, exists
}

// List 获取待办事项列表
func (s *TodoStore) List(page, limit int, completed *bool) ([]Todo, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	var result []Todo
	for _, todo := range s.todos {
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

// Update 更新待办事项
func (s *TodoStore) Update(id string, updates UpdateTodoRequest) (Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	todo, exists := s.todos[id]
	if !exists {
		return Todo{}, false
	}
	
	// 只更新非零值字段
	if updates.Title != "" {
		todo.Title = updates.Title
	}
	if updates.Description != "" {
		todo.Description = updates.Description
	}
	// bool 类型使用指针来判断是否设置了值
	// 但由于生成的代码中 Completed 不是指针，我们需要在 API 层处理
	// 这里假设只要是更新请求就更新 completed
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

// Delete 删除待办事项
func (s *TodoStore) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	_, exists := s.todos[id]
	if exists {
		delete(s.todos, id)
		return true
	}
	return false
}

// Complete 标记为已完成
func (s *TodoStore) Complete(id string) (Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	todo, exists := s.todos[id]
	if !exists {
		return Todo{}, false
	}
	
	todo.Completed = true
	todo.UpdatedAt = time.Now().UTC()
	s.todos[id] = todo
	
	return todo, true
}
