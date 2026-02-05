// Package aggregate 定义领域聚合
// 聚合是相关实体和值对象的集合，通过聚合根统一管理
// 聚合是领域模型中数据一致性的边界
//
// 聚合设计原则：
// 1. 聚合根是聚合的唯一入口点
// 2. 外部对象只能通过聚合根访问聚合内部的对象
// 3. 聚合内部维护强一致性
// 4. 聚合之间通过 ID 引用，保持松耦合
package aggregate

import (
	"time"

	"ddd-example/internal/domain/entity"
	"ddd-example/internal/domain/valueobject"
)

// UserAggregate 用户聚合根
// 用户聚合包含用户实体及其相关的值对象
// 作为聚合根，它是用户聚合的唯一入口点
//
// 为什么需要聚合根？
// 1. 维护一致性边界：确保聚合内部的对象状态一致
// 2. 简化外部访问：外部只需要与聚合根交互
// 3. 控制并发：通过对聚合根加锁来控制并发访问
// 4. 封装业务规则：将相关的业务逻辑集中在一个地方
type UserAggregate struct {
	// user 用户实体
	// 聚合根可以是一个实体，也可以包含多个实体
	// 在这个例子中，User 实体就是聚合根
	user *entity.User
}

// NewUserAggregate 创建新的用户聚合
// 这是用户聚合的构造函数，创建聚合根和相关对象
//
// 参数：
//   - id: 用户唯一标识
//   - name: 用户名
//   - email: 邮箱值对象
//   - phone: 手机号值对象
//
// 返回：
//   - *UserAggregate: 用户聚合对象
//   - error: 创建失败时返回错误
func NewUserAggregate(id, name string, email *valueobject.Email, phone *valueobject.Phone) (*UserAggregate, error) {
	// 创建用户实体
	user, err := entity.NewUser(id, name, email, phone)
	if err != nil {
		return nil, err
	}

	// 创建并返回用户聚合
	return &UserAggregate{
		user: user,
	}, nil
}

// User 获取用户实体
// 作为聚合的唯一入口点，外部通过这个方法访问用户实体
//
// 返回：
//   - *entity.User: 用户实体指针
func (ua *UserAggregate) User() *entity.User {
	return ua.user
}

// Update 更新用户聚合
// 这是聚合根的更新方法，它会协调聚合内部的所有对象进行更新
// 通过聚合根来更新，可以确保一致性
//
// 参数：
//   - name: 新的用户名
//   - email: 新的邮箱值对象
//   - phone: 新的手机号值对象
//
// 返回：
//   - error: 更新失败时返回错误
func (ua *UserAggregate) Update(name string, email *valueobject.Email, phone *valueobject.Phone) error {
	// 委托给用户实体执行更新
	return ua.user.Update(name, email, phone)
}

// ChangeName 修改用户名
// 这是聚合根提供的业务方法，封装了修改用户名的业务逻辑
//
// 参数：
//   - name: 新的用户名
//
// 返回：
//   - error: 修改失败时返回错误
func (ua *UserAggregate) ChangeName(name string) error {
	return ua.user.UpdateName(name)
}

// ChangeEmail 修改邮箱
//
// 参数：
//   - email: 新的邮箱值对象
func (ua *UserAggregate) ChangeEmail(email *valueobject.Email) {
	ua.user.UpdateEmail(email)
}

// ChangePhone 修改手机号
//
// 参数：
//   - phone: 新的手机号值对象
func (ua *UserAggregate) ChangePhone(phone *valueobject.Phone) {
	ua.user.UpdatePhone(phone)
}

// GetID 获取用户 ID
// 提供访问用户 ID 的便捷方法
//
// 返回：
//   - string: 用户 ID
func (ua *UserAggregate) GetID() string {
	return ua.user.ID
}

// GetName 获取用户名
//
// 返回：
//   - string: 用户名
func (ua *UserAggregate) GetName() string {
	return ua.user.Name
}

// GetEmail 获取邮箱
//
// 返回：
//   - *valueobject.Email: 邮箱值对象
func (ua *UserAggregate) GetEmail() *valueobject.Email {
	return ua.user.Email
}

// GetPhone 获取手机号
//
// 返回：
//   - *valueobject.Phone: 手机号值对象
func (ua *UserAggregate) GetPhone() *valueobject.Phone {
	return ua.user.Phone
}

// GetCreatedAt 获取创建时间
//
// 返回：
//   - time.Time: 创建时间
func (ua *UserAggregate) GetCreatedAt() time.Time {
	return ua.user.CreatedAt
}

// GetUpdatedAt 获取更新时间
//
// 返回：
//   - time.Time: 更新时间
func (ua *UserAggregate) GetUpdatedAt() time.Time {
	return ua.user.UpdatedAt
}

// Equals 判断两个用户聚合是否相等
// 通过聚合根的 ID 判断
//
// 参数：
//   - other: 另一个用户聚合
//
// 返回：
//   - bool: 如果 ID 相同则返回 true
func (ua *UserAggregate) Equals(other *UserAggregate) bool {
	if ua == nil || other == nil {
		return false
	}
	return ua.user.Equals(other.user)
}

// IsNew 判断用户是否是新创建的
//
// 返回：
//   - bool: 如果是新创建的用户返回 true
func (ua *UserAggregate) IsNew() bool {
	return ua.user.IsNew()
}
