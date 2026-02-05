// Package repository 定义领域仓储接口
// 仓储是领域对象和持久化存储之间的抽象层
// 仓储接口定义在领域层，具体实现在基础设施层
//
// 仓储的作用：
// 1. 封装数据访问细节
// 2. 提供类似集合的访问接口
// 3. 实现持久化无关性
// 4. 便于单元测试（可以注入 mock 实现）
package repository

import (
	"ddd-example/internal/domain/aggregate"
	"ddd-example/internal/domain/valueobject"
)

// UserRepository 用户仓储接口
// 定义用户聚合的持久化操作
//
// 为什么在领域层定义仓储接口？
// 1. 遵循依赖倒置原则（DIP）：领域层不应该依赖基础设施层
// 2. 让领域层定义需要的数据访问抽象
// 3. 基础设施层负责实现这些接口
// 4. 这样可以随时替换持久化实现而不影响领域逻辑
//
// 设计原则：
// 1. 接口应该小而专注
// 2. 每个方法只做一件事
// 3. 使用领域对象（聚合）作为参数
// 4. 返回领域对象，而不是数据传输对象
type UserRepository interface {
	// Save 保存用户聚合
	// 创建新用户或更新现有用户
	//
	// 参数：
	//   - user: 用户聚合对象
	//
	// 返回：
	//   - error: 保存失败时返回错误
	//
	// 业务规则：
	// - 如果用户 ID 不存在，则创建新用户
	// - 如果用户 ID 已存在，则更新现有用户
	// - 保存前应该验证用户数据的业务规则
	Save(user *aggregate.UserAggregate) error

	// FindByID 根据 ID 查找用户
	//
	// 参数：
	//   - id: 用户唯一标识
	//
	// 返回：
	//   - *aggregate.UserAggregate: 用户聚合对象
	//   - error: 用户不存在或查询失败时返回错误
	//
	// 注意：
	// - 如果用户不存在，应该返回特定的错误（例如 ErrUserNotFound）
	// - 返回的应该是完整的聚合，而不是部分数据
	FindByID(id string) (*aggregate.UserAggregate, error)

// FindByEmail 根据邮箱查找用户
//
// 参数：
//   - email: 邮箱值对象
//
// 返回：
//   - *aggregate.UserAggregate: 用户聚合对象
//   - error: 用户不存在或查询失败时返回错误
//
// 业务场景：
// - 用户登录时通过邮箱查找用户
// - 验证邮箱唯一性时使用
FindByEmail(email *valueobject.Email) (*aggregate.UserAggregate, error)

// FindByPhone 根据手机号查找用户
//
// 参数：
//   - phone: 手机号值对象
//
// 返回：
//   - *aggregate.UserAggregate: 用户聚合对象
//   - error: 用户不存在或查询失败时返回错误
//
// 业务场景：
// - 用户登录时通过手机号查找用户
// - 验证手机号唯一性时使用
FindByPhone(phone *valueobject.Phone) (*aggregate.UserAggregate, error)

	// FindAll 查找所有用户
	//
	// 返回：
	//   - []*aggregate.UserAggregate: 用户聚合列表
	//   - error: 查询失败时返回错误
	//
	// 注意：
	// - 在生产环境中应该考虑分页
	// - 用户量大时应该谨慎使用此方法
	FindAll() ([]*aggregate.UserAggregate, error)

	// Delete 删除用户
	//
	// 参数：
	//   - id: 用户唯一标识
	//
	// 返回：
	//   - error: 删除失败时返回错误
	//
	// 业务规则：
	// - 软删除：标记为删除状态而不是物理删除
	// - 或者在应用层实现级联删除逻辑
	// - 应该考虑删除前的业务验证
	Delete(id string) error

	// Exists 检查用户是否存在
	//
	// 参数：
	//   - id: 用户唯一标识
	//
	// 返回：
	//   - bool: 用户存在返回 true
	//   - error: 检查失败时返回错误
	//
	// 业务场景：
	// - 创建用户前检查 ID 是否已存在
	// - 更新用户前检查用户是否存在
	Exists(id string) (bool, error)

// ExistsByEmail 检查邮箱是否存在
//
// 参数：
//   - email: 邮箱值对象
//
// 返回：
//   - bool: 邮箱存在返回 true
//   - error: 检查失败时返回错误
//
// 业务场景：
// - 创建用户前检查邮箱唯一性
// - 修改邮箱时检查新邮箱是否已被使用
ExistsByEmail(email *valueobject.Email) (bool, error)

// ExistsByPhone 检查手机号是否存在
//
// 参数：
//   - phone: 手机号值对象
//
// 返回：
//   - bool: 手机号存在返回 true
//   - error: 检查失败时返回错误
//
// 业务场景：
// - 创建用户前检查手机号唯一性
// - 修改手机号时检查新手机号是否已被使用
ExistsByPhone(phone *valueobject.Phone) (bool, error)
}
