// Package repository 实现领域层定义的仓储接口
// 这是基础设施层，负责实现领域层定义的抽象接口
//
// 仓储实现的作用：
// 1. 实现领域层定义的仓储接口
// 2. 处理具体的数据持久化逻辑
// 3. 管理数据访问的细节
// 4. 提供事务支持（可选）
package repository

import (
	"errors"

	"ddd-example/internal/domain/aggregate"
	"ddd-example/internal/domain/repository"
	"ddd-example/internal/domain/valueobject"
	"ddd-example/internal/infrastructure/persistence/memory"
)

// 定义仓储实现相关的错误
var (
	// ErrUserAlreadyExists 用户已存在
	ErrUserAlreadyExists = errors.New("user already exists")
	// ErrUserNotFound 用户不存在
	ErrUserNotFound = errors.New("user not found")
)

// UserRepositoryImpl 用户仓储实现
// 实现领域层定义的 UserRepository 接口
// 使用内存存储作为持久化实现
//
// 为什么需要仓储实现？
// 1. 遵循依赖倒置原则：基础设施层实现领域层的接口
// 2. 解耦持久化实现：可以随时替换存储实现
// 3. 便于测试：可以注入 mock 仓储进行单元测试
type UserRepositoryImpl struct {
	// storage 内存存储
	// 这是具体的数据持久化实现
	// 可以替换为 MySQL、PostgreSQL 等实现
	storage *memory.MemoryStorage
}

// NewUserRepository 创建新的用户仓储实现
//
// 参数：
//   - storage: 内存存储实例
//
// 返回：
//   - repository.UserRepository: 用户仓储接口
//
// 构造函数模式：
// - 使用构造函数创建仓储实例
// - 注入具体的存储实现
// - 返回接口类型，而不是具体类型
func NewUserRepository(storage *memory.MemoryStorage) repository.UserRepository {
	return &UserRepositoryImpl{
		storage: storage,
	}
}

// Save 保存用户
// 实现 UserRepository 接口的 Save 方法
//
// 参数：
//   - user: 用户聚合对象
//
// 返回：
//   - error: 保存失败时返回错误
//
// 实现细节：
// - 委托给内存存储执行保存操作
// - 转换错误类型
func (r *UserRepositoryImpl) Save(user *aggregate.UserAggregate) error {
	// 委托给内存存储保存
	err := r.storage.Save(user)
	if err != nil {
		if errors.Is(err, memory.ErrUserAlreadyExists) {
			return ErrUserAlreadyExists
		}
		return err
	}

	return nil
}

// FindByID 根据 ID 查找用户
// 实现 UserRepository 接口的 FindByID 方法
//
// 参数：
//   - id: 用户 ID
//
// 返回：
//   - *aggregate.UserAggregate: 用户聚合对象
//   - error: 用户不存在或查询失败时返回错误
func (r *UserRepositoryImpl) FindByID(id string) (*aggregate.UserAggregate, error) {
	// 委托给内存存储查询
	user, err := r.storage.FindByID(id)
	if err != nil {
		if errors.Is(err, memory.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return user, nil
}

// FindByEmail 根据邮箱查找用户
// 实现 UserRepository 接口的 FindByEmail 方法
//
// 参数：
//   - email: 邮箱地址
//
// 返回：
//   - *aggregate.UserAggregate: 用户聚合对象
//   - error: 用户不存在或查询失败时返回错误
func (r *UserRepositoryImpl) FindByEmail(email *valueobject.Email) (*aggregate.UserAggregate, error) {
	// 委托给内存存储查询
	user, err := r.storage.FindByEmail(email.Value())
	if err != nil {
		if errors.Is(err, memory.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return user, nil
}

// FindByPhone 根据手机号查找用户
// 实现 UserRepository 接口的 FindByPhone 方法
//
// 参数：
//   - phone: 手机号
//
// 返回：
//   - *aggregate.UserAggregate: 用户聚合对象
//   - error: 用户不存在或查询失败时返回错误
func (r *UserRepositoryImpl) FindByPhone(phone *valueobject.Phone) (*aggregate.UserAggregate, error) {
	// 委托给内存存储查询
	user, err := r.storage.FindByPhone(phone.Value())
	if err != nil {
		if errors.Is(err, memory.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return user, nil
}

// FindAll 查找所有用户
// 实现 UserRepository 接口的 FindAll 方法
//
// 返回：
//   - []*aggregate.UserAggregate: 用户聚合列表
//   - error: 查询失败时返回错误
func (r *UserRepositoryImpl) FindAll() ([]*aggregate.UserAggregate, error) {
	// 委托给内存存储查询
	return r.storage.FindAll()
}

// Delete 删除用户
// 实现 UserRepository 接口的 Delete 方法
//
// 参数：
//   - id: 用户 ID
//
// 返回：
//   - error: 删除失败时返回错误
func (r *UserRepositoryImpl) Delete(id string) error {
	// 委托给内存存储删除
	err := r.storage.Delete(id)
	if err != nil {
		if errors.Is(err, memory.ErrUserNotFound) {
			return ErrUserNotFound
		}
		return err
	}

	return nil
}

// Exists 检查用户是否存在
// 实现 UserRepository 接口的 Exists 方法
//
// 参数：
//   - id: 用户 ID
//
// 返回：
//   - bool: 用户存在返回 true
//   - error: 检查失败时返回错误
func (r *UserRepositoryImpl) Exists(id string) (bool, error) {
	// 委托给内存存储检查
	return r.storage.Exists(id)
}

// ExistsByEmail 检查邮箱是否存在
// 实现 UserRepository 接口的 ExistsByEmail 方法
//
// 参数：
//   - email: 邮箱地址
//
// 返回：
//   - bool: 邮箱存在返回 true
//   - error: 检查失败时返回错误
func (r *UserRepositoryImpl) ExistsByEmail(email *valueobject.Email) (bool, error) {
	// 委托给内存存储检查
	return r.storage.ExistsByEmail(email.Value())
}

// ExistsByPhone 检查手机号是否存在
// 实现 UserRepository 接口的 ExistsByPhone 方法
//
// 参数：
//   - phone: 手机号
//
// 返回：
//   - bool: 手机号存在返回 true
//   - error: 检查失败时返回错误
func (r *UserRepositoryImpl) ExistsByPhone(phone *valueobject.Phone) (bool, error) {
	// 委托给内存存储检查
	return r.storage.ExistsByPhone(phone.Value())
}
