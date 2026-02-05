// Package service 定义应用服务
// 应用服务负责编排业务流程，协调领域对象完成用例
//
// 应用服务的职责：
// 1. 编排业务流程：将多个领域操作组合成完整的业务流程
// 2. 事务控制：管理事务边界
// 3. 异常处理：捕获和处理异常
// 4. 调用基础设施：通过仓储接口操作持久化
// 5. 层间转换：在 DTO 和领域对象之间转换
//
// 应用服务不包含业务逻辑，业务逻辑应该在领域层
package service

import (
	"errors"

	"github.com/google/uuid"

	"ddd-example/internal/application/dto"
	"ddd-example/internal/domain/aggregate"
	"ddd-example/internal/domain/repository"
	"ddd-example/internal/domain/service"
	"ddd-example/internal/domain/valueobject"
)

// 定义应用服务相关的错误
var (
	// ErrUserNotFound 用户不存在
	ErrUserNotFound = errors.New("user not found")
	// ErrInvalidRequest 请求参数无效
	ErrInvalidRequest = errors.New("invalid request")
)

// UserApplicationService 用户应用服务
// 实现用户相关的用例，协调领域对象完成业务流程
//
// 为什么需要应用服务？
// 1. 编排业务流程：组合多个领域操作
// 2. 事务管理：控制事务边界
// 3. 异常处理：统一处理异常
// 4. 接口适配：将外部请求转换为领域操作
type UserApplicationService struct {
	// userRepository 用户仓储接口
	// 依赖接口而不是具体实现，便于测试和替换
	userRepository repository.UserRepository

	// userDomainService 用户领域服务
	// 用于验证业务规则
	userDomainService *service.UserDomainService
}

// NewUserApplicationService 创建用户应用服务
//
// 参数：
//   - userRepository: 用户仓储接口
//   - userDomainService: 用户领域服务
//
// 返回：
//   - *UserApplicationService: 用户应用服务实例
//
// 依赖注入：
// - 使用构造函数注入依赖
// - 依赖接口而不是具体实现
// - 便于单元测试
func NewUserApplicationService(
	userRepository repository.UserRepository,
	userDomainService *service.UserDomainService,
) *UserApplicationService {
	return &UserApplicationService{
		userRepository:    userRepository,
		userDomainService: userDomainService,
	}
}

// CreateUser 创建用户
// 实现"创建用户"用例
//
// 业务流程：
// 1. 接收创建请求 DTO
// 2. 验证请求参数
// 3. 创建值对象（Email、Phone）
// 4. 验证业务规则（邮箱和手机号唯一性）
// 5. 创建用户聚合
// 6. 持久化到数据库
// 7. 返回用户 DTO
//
// 参数：
//   - req: 创建用户请求 DTO
//
// 返回：
//   - *dto.UserDTO: 创建成功的用户 DTO
//   - error: 创建失败时返回错误
func (s *UserApplicationService) CreateUser(req *dto.CreateUserDTO) (*dto.UserDTO, error) {
	// 步骤 1：创建邮箱值对象
	// 值对象会自动验证邮箱格式
	email, err := valueobject.NewEmail(req.Email)
	if err != nil {
		return nil, err
	}

	// 步骤 2：创建手机号值对象
	// 值对象会自动验证手机号格式
	phone, err := valueobject.NewPhone(req.Phone)
	if err != nil {
		return nil, err
	}

	// 步骤 3：生成用户 ID
	// 使用 UUID 作为用户唯一标识
	userID := uuid.New().String()

	// 步骤 4：验证业务规则
	// 检查邮箱和手机号的唯一性
	err = s.userDomainService.ValidateUser(email, phone)
	if err != nil {
		return nil, err
	}

	// 步骤 5：创建用户聚合
	// 用户聚合包含用户实体及相关对象
	userAggregate, err := aggregate.NewUserAggregate(userID, req.Name, email, phone)
	if err != nil {
		return nil, err
	}

	// 步骤 6：持久化到数据库
	// 通过仓储接口保存，解耦具体实现
	err = s.userRepository.Save(userAggregate)
	if err != nil {
		return nil, err
	}

	// 步骤 7：转换为 DTO 并返回
	return s.toUserDTO(userAggregate), nil
}

// GetUser 获取用户
// 实现"获取用户详情"用例
//
// 业务流程：
// 1. 接收用户 ID
// 2. 从仓储中查询用户
// 3. 转换为 DTO 并返回
//
// 参数：
//   - id: 用户 ID
//
// 返回：
//   - *dto.UserDTO: 用户 DTO
//   - error: 用户不存在或查询失败时返回错误
func (s *UserApplicationService) GetUser(id string) (*dto.UserDTO, error) {
	// 从仓储中查询用户
	userAggregate, err := s.userRepository.FindByID(id)
	if err != nil {
		return nil, err
	}

	// 转换为 DTO 并返回
	return s.toUserDTO(userAggregate), nil
}

// UpdateUser 更新用户
// 实现"更新用户"用例
//
// 业务流程：
// 1. 接收更新请求 DTO 和用户 ID
// 2. 从仓储中查询用户
// 3. 创建新的值对象（如果提供了邮箱或手机号）
// 4. 验证业务规则
// 5. 更新用户聚合
// 6. 持久化到数据库
// 7. 返回更新后的用户 DTO
//
// 参数：
//   - id: 用户 ID
//   - req: 更新用户请求 DTO
//
// 返回：
//   - *dto.UserDTO: 更新后的用户 DTO
//   - error: 更新失败时返回错误
func (s *UserApplicationService) UpdateUser(id string, req *dto.UpdateUserDTO) (*dto.UserDTO, error) {
	// 从仓储中查询用户
	userAggregate, err := s.userRepository.FindByID(id)
	if err != nil {
		return nil, err
	}

	// 获取当前的邮箱和手机号
	email := userAggregate.GetEmail()
	phone := userAggregate.GetPhone()

	// 如果请求中包含新的邮箱，则创建新的值对象
	if req.Email != "" {
		newEmail, err := valueobject.NewEmail(req.Email)
		if err != nil {
			return nil, err
		}
		// 如果邮箱发生变化，则需要验证新邮箱的唯一性
		if !email.Equals(newEmail) {
			err = s.userDomainService.ValidateEmail(newEmail)
			if err != nil {
				return nil, err
			}
			email = newEmail
		}
	}

	// 如果请求中包含新的手机号，则创建新的值对象
	if req.Phone != "" {
		newPhone, err := valueobject.NewPhone(req.Phone)
		if err != nil {
			return nil, err
		}
		// 如果手机号发生变化，则需要验证新手机号的唯一性
		if !phone.Equals(newPhone) {
			err = s.userDomainService.ValidatePhone(newPhone)
			if err != nil {
				return nil, err
			}
			phone = newPhone
		}
	}

	// 如果请求中包含新的用户名，则更新用户名
	name := userAggregate.GetName()
	if req.Name != "" {
		name = req.Name
	}

	// 更新用户聚合
	err = userAggregate.Update(name, email, phone)
	if err != nil {
		return nil, err
	}

	// 持久化到数据库
	err = s.userRepository.Save(userAggregate)
	if err != nil {
		return nil, err
	}

	// 转换为 DTO 并返回
	return s.toUserDTO(userAggregate), nil
}

// DeleteUser 删除用户
// 实现"删除用户"用例
//
// 业务流程：
// 1. 接收用户 ID
// 2. 检查用户是否存在
// 3. 从数据库中删除用户
// 4. 返回成功
//
// 参数：
//   - id: 用户 ID
//
// 返回：
//   - error: 删除失败时返回错误
func (s *UserApplicationService) DeleteUser(id string) error {
	// 检查用户是否存在
	exists, err := s.userRepository.Exists(id)
	if err != nil {
		return err
	}
	if !exists {
		return ErrUserNotFound
	}

	// 从数据库中删除用户
	return s.userRepository.Delete(id)
}

// ListUsers 获取用户列表
// 实现"获取用户列表"用例
//
// 业务流程：
// 1. 从仓储中查询所有用户
// 2. 转换为 DTO 列表
// 3. 返回用户列表 DTO
//
// 返回：
//   - *dto.UserListDTO: 用户列表 DTO
//   - error: 查询失败时返回错误
func (s *UserApplicationService) ListUsers() (*dto.UserListDTO, error) {
	// 从仓储中查询所有用户
	users, err := s.userRepository.FindAll()
	if err != nil {
		return nil, err
	}

	// 转换为 DTO 列表
	userDTOs := make([]*dto.UserDTO, 0, len(users))
	for _, user := range users {
		userDTOs = append(userDTOs, s.toUserDTO(user))
	}

	// 返回用户列表 DTO
	return dto.NewUserListDTO(userDTOs), nil
}

// toUserDTO 将用户聚合转换为用户 DTO
// 这是领域对象到 DTO 的转换函数
//
// 参数：
//   - user: 用户聚合对象
//
// 返回：
//   - *dto.UserDTO: 用户 DTO 对象
func (s *UserApplicationService) toUserDTO(user *aggregate.UserAggregate) *dto.UserDTO {
	return dto.NewUserDTO(
		user.GetID(),
		user.GetName(),
		user.GetEmail().Value(),
		user.GetPhone().Value(),
		user.GetCreatedAt(),
		user.GetUpdatedAt(),
	)
}
