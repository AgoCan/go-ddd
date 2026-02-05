// Package memory 提供内存存储实现
// 这是一个简单的基于内存的数据存储实现
// 在实际项目中，可以替换为 MySQL、PostgreSQL 等数据库实现
//
// 为什么使用内存存储？
// 1. 快速原型开发：无需配置数据库
// 2. 单元测试：测试快速且不依赖外部服务
// 3. 演示和学习：便于理解和测试 DDD 架构
//
// 注意：
// - 内存存储的数据在程序重启后会丢失
// - 不适用于生产环境
// - 生产环境应该使用真正的数据库
package memory

import (
	"errors"
	"ddd-example/internal/domain/aggregate"
	"sync"
)

// 定义内存存储相关的错误
var (
	// ErrUserAlreadyExists 用户已存在
	ErrUserAlreadyExists = errors.New("user already exists")
	// ErrUserNotFound 用户不存在
	ErrUserNotFound = errors.New("user not found")
)

// MemoryStorage 内存存储
// 使用 map 实现简单的内存存储
// 使用读写锁保证并发安全
type MemoryStorage struct {
	// users 用户存储 map
	// key: 用户 ID
	// value: 用户聚合对象
	users map[string]*aggregate.UserAggregate

	// byEmail 邮箱索引
	// key: 邮箱地址
	// value: 用户 ID
	byEmail map[string]string

	// byPhone 手机号索引
	// key: 手机号
	// value: 用户 ID
	byPhone map[string]string

	// mu 读写锁
	// 保护对 maps 的并发访问
	mu sync.RWMutex
}

// NewMemoryStorage 创建新的内存存储
//
// 返回：
//   - *MemoryStorage: 内存存储实例
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		users:   make(map[string]*aggregate.UserAggregate),
		byEmail: make(map[string]string),
		byPhone: make(map[string]string),
	}
}

// Save 保存用户
// 如果用户已存在则更新，否则创建
//
// 参数：
//   - user: 用户聚合对象
//
// 返回：
//   - error: 保存失败时返回错误
//
// 并发安全：
// - 使用写锁保证并发安全
// - 整个操作是原子的
func (ms *MemoryStorage) Save(user *aggregate.UserAggregate) error {
	// 获取写锁
	ms.mu.Lock()
	defer ms.mu.Unlock()

	userID := user.GetID()

	// 检查用户是否已存在
	if _, exists := ms.users[userID]; !exists {
		// 新建用户，检查邮箱和手机号是否已被使用
		emailValue := user.GetEmail().Value()
		phoneValue := user.GetPhone().Value()

		if _, emailExists := ms.byEmail[emailValue]; emailExists {
			return ErrUserAlreadyExists
		}
		if _, phoneExists := ms.byPhone[phoneValue]; phoneExists {
			return ErrUserAlreadyExists
		}
	} else {
		// 更新现有用户，检查邮箱和手机号是否被其他用户使用
		emailValue := user.GetEmail().Value()
		phoneValue := user.GetPhone().Value()

		// 检查邮箱
		if existingID, emailExists := ms.byEmail[emailValue]; emailExists && existingID != userID {
			return ErrUserAlreadyExists
		}

		// 检查手机号
		if existingID, phoneExists := ms.byPhone[phoneValue]; phoneExists && existingID != userID {
			return ErrUserAlreadyExists
		}
	}

	// 保存用户
	ms.users[userID] = user
	ms.byEmail[user.GetEmail().Value()] = userID
	ms.byPhone[user.GetPhone().Value()] = userID

	return nil
}

// FindByID 根据 ID 查找用户
//
// 参数：
//   - id: 用户 ID
//
// 返回：
//   - *aggregate.UserAggregate: 用户聚合对象
//   - error: 用户不存在时返回错误
//
// 并发安全：
// - 使用读锁，允许多个并发读取
func (ms *MemoryStorage) FindByID(id string) (*aggregate.UserAggregate, error) {
	// 获取读锁
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	// 查找用户
	user, exists := ms.users[id]
	if !exists {
		return nil, ErrUserNotFound
	}

	return user, nil
}

// FindByEmail 根据邮箱查找用户
//
// 参数：
//   - email: 邮箱地址
//
// 返回：
//   - *aggregate.UserAggregate: 用户聚合对象
//   - error: 用户不存在时返回错误
//
// 并发安全：
// - 使用读锁，允许多个并发读取
func (ms *MemoryStorage) FindByEmail(email string) (*aggregate.UserAggregate, error) {
	// 获取读锁
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	// 通过邮箱索引查找用户 ID
	userID, exists := ms.byEmail[email]
	if !exists {
		return nil, ErrUserNotFound
	}

	// 返回用户对象
	return ms.users[userID], nil
}

// FindByPhone 根据手机号查找用户
//
// 参数：
//   - phone: 手机号
//
// 返回：
//   - *aggregate.UserAggregate: 用户聚合对象
//   - error: 用户不存在时返回错误
//
// 并发安全：
// - 使用读锁，允许多个并发读取
func (ms *MemoryStorage) FindByPhone(phone string) (*aggregate.UserAggregate, error) {
	// 获取读锁
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	// 通过手机号索引查找用户 ID
	userID, exists := ms.byPhone[phone]
	if !exists {
		return nil, ErrUserNotFound
	}

	// 返回用户对象
	return ms.users[userID], nil
}

// FindAll 查找所有用户
//
// 返回：
//   - []*aggregate.UserAggregate: 用户聚合列表
//   - error: 查询失败时返回错误
//
// 并发安全：
// - 使用读锁，允许多个并发读取
func (ms *MemoryStorage) FindAll() ([]*aggregate.UserAggregate, error) {
	// 获取读锁
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	// 将 map 转换为 slice
	users := make([]*aggregate.UserAggregate, 0, len(ms.users))
	for _, user := range ms.users {
		users = append(users, user)
	}

	return users, nil
}

// Delete 删除用户
//
// 参数：
//   - id: 用户 ID
//
// 返回：
//   - error: 删除失败时返回错误
//
// 并发安全：
// - 使用写锁保证并发安全
// - 整个操作是原子的
func (ms *MemoryStorage) Delete(id string) error {
	// 获取写锁
	ms.mu.Lock()
	defer ms.mu.Unlock()

	// 查找用户
	user, exists := ms.users[id]
	if !exists {
		return ErrUserNotFound
	}

	// 删除索引
	delete(ms.byEmail, user.GetEmail().Value())
	delete(ms.byPhone, user.GetPhone().Value())

	// 删除用户
	delete(ms.users, id)

	return nil
}

// Exists 检查用户是否存在
//
// 参数：
//   - id: 用户 ID
//
// 返回：
//   - bool: 用户存在返回 true
//   - error: 检查失败时返回错误
//
// 并发安全：
// - 使用读锁，允许多个并发读取
func (ms *MemoryStorage) Exists(id string) (bool, error) {
	// 获取读锁
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	_, exists := ms.users[id]
	return exists, nil
}

// ExistsByEmail 检查邮箱是否存在
//
// 参数：
//   - email: 邮箱地址
//
// 返回：
//   - bool: 邮箱存在返回 true
//   - error: 检查失败时返回错误
//
// 并发安全：
// - 使用读锁，允许多个并发读取
func (ms *MemoryStorage) ExistsByEmail(email string) (bool, error) {
	// 获取读锁
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	_, exists := ms.byEmail[email]
	return exists, nil
}

// ExistsByPhone 检查手机号是否存在
//
// 参数：
//   - phone: 手机号
//
// 返回：
//   - bool: 手机号存在返回 true
//   - error: 检查失败时返回错误
//
// 并发安全：
// - 使用读锁，允许多个并发读取
func (ms *MemoryStorage) ExistsByPhone(phone string) (bool, error) {
	// 获取读锁
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	_, exists := ms.byPhone[phone]
	return exists, nil
}

// Clear 清空所有数据
// 主要用于测试，清空内存存储
//
// 并发安全：
// - 使用写锁保证并发安全
func (ms *MemoryStorage) Clear() {
	// 获取写锁
	ms.mu.Lock()
	defer ms.mu.Unlock()

	// 清空所有数据
	ms.users = make(map[string]*aggregate.UserAggregate)
	ms.byEmail = make(map[string]string)
	ms.byPhone = make(map[string]string)
}
