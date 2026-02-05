// Package service 定义领域服务
// 领域服务用于处理不属于任何特定实体或值对象的业务逻辑
// 当一个业务操作涉及多个领域对象，或者操作不属于任何特定对象时，使用领域服务
//
// 领域服务的特点：
// 1. 无状态：不保存会话状态
// 2. 可重用：可以在不同的应用服务中使用
// 3. 纯业务逻辑：不涉及基础设施细节
// 4. 操作多个领域对象：通常涉及多个实体或值对象
package service

import (
	"errors"

	"ddd-example/internal/domain/valueobject"
)

// 定义用户领域服务相关的错误
var (
	// ErrDuplicateEmail 邮箱已存在
	ErrDuplicateEmail = errors.New("email already exists")
	// ErrDuplicatePhone 手机号已存在
	ErrDuplicatePhone = errors.New("phone already exists")
)

// UserDomainService 用户领域服务
// 提供用户相关的业务逻辑操作
//
// 为什么需要领域服务？
// 1. 某些业务逻辑不属于任何特定的实体或值对象
// 2. 涉及多个领域对象的操作
// 3. 需要跨聚合的业务规则
//
// 用户领域服务的职责：
// 1. 验证用户数据的业务规则
// 2. 检查邮箱和手机号的唯一性
// 3. 执行跨聚合的业务操作
type UserDomainService struct {
	// emailExistsFunc 检查邮箱是否存在的函数
	// 使用函数类型而不是依赖具体的仓储实现
	// 这样可以在不依赖基础设施层的情况下进行单元测试
	emailExistsFunc func(email *valueobject.Email) (bool, error)

	// phoneExistsFunc 检查手机号是否存在的函数
	// 同样使用函数类型，保持灵活性和可测试性
	phoneExistsFunc func(phone *valueobject.Phone) (bool, error)
}

// NewUserDomainService 创建新的用户领域服务
//
// 参数：
//   - emailExistsFunc: 检查邮箱是否存在的函数
//   - phoneExistsFunc: 检查手机号是否存在的函数
//
// 返回：
//   - *UserDomainService: 用户领域服务实例
//
// 设计说明：
// 使用函数注入而不是依赖具体的仓储接口，
// 这样可以让领域服务保持纯粹，不依赖任何基础设施实现
// 在应用层组装时，会将仓储的具体实现注入进来
func NewUserDomainService(
	emailExistsFunc func(email *valueobject.Email) (bool, error),
	phoneExistsFunc func(phone *valueobject.Phone) (bool, error),
) *UserDomainService {
	return &UserDomainService{
		emailExistsFunc: emailExistsFunc,
		phoneExistsFunc: phoneExistsFunc,
	}
}

// ValidateUser 验证用户数据的有效性
// 检查用户创建或更新时的业务规则
//
// 参数：
//   - email: 邮箱值对象
//   - phone: 手机号值对象
//
// 返回：
//   - error: 验证失败时返回错误
//
// 验证规则：
// 1. 邮箱必须唯一
// 2. 手机号必须唯一
// 3. 邮箱和手机号格式正确（通过值对象保证）
//
// 为什么不检查用户名？
// - 用户名的唯一性检查通常在应用层处理
// - 这里只检查领域相关的业务规则
func (s *UserDomainService) ValidateUser(email *valueobject.Email, phone *valueobject.Phone) error {
	// 如果提供了检查邮箱的函数，则检查邮箱唯一性
	if s.emailExistsFunc != nil {
		exists, err := s.emailExistsFunc(email)
		if err != nil {
			return err
		}
		if exists {
			return ErrDuplicateEmail
		}
	}

	// 如果提供了检查手机号的函数，则检查手机号唯一性
	if s.phoneExistsFunc != nil {
		exists, err := s.phoneExistsFunc(phone)
		if err != nil {
			return err
		}
		if exists {
			return ErrDuplicatePhone
		}
	}

	// 验证通过
	return nil
}

// ValidateEmail 验证邮箱唯一性
// 单独验证邮箱的业务规则
//
// 参数：
//   - email: 邮箱值对象
//
// 返回：
//   - error: 验证失败时返回错误
func (s *UserDomainService) ValidateEmail(email *valueobject.Email) error {
	if s.emailExistsFunc == nil {
		return nil
	}

	exists, err := s.emailExistsFunc(email)
	if err != nil {
		return err
	}
	if exists {
		return ErrDuplicateEmail
	}

	return nil
}

// ValidatePhone 验证手机号唯一性
// 单独验证手机号的业务规则
//
// 参数：
//   - phone: 手机号值对象
//
// 返回：
//   - error: 验证失败时返回错误
func (s *UserDomainService) ValidatePhone(phone *valueobject.Phone) error {
	if s.phoneExistsFunc == nil {
		return nil
	}

	exists, err := s.phoneExistsFunc(phone)
	if err != nil {
		return err
	}
	if exists {
		return ErrDuplicatePhone
	}

	return nil
}
