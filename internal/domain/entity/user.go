// Package entity 定义领域实体
// 实体是具有唯一标识的对象，在其生命周期中状态会发生变化
// 实体的关键特征：
// 1. 有唯一标识（ID）
// 2. 状态可变
// 3. 有生命周期
// 4. 业务行为封装在实体内部
package entity

import (
	"errors"
	"time"

	"ddd-example/internal/domain/valueobject"
)

// 定义用户实体相关的错误
var (
	// ErrEmptyUserName 用户名不能为空
	ErrEmptyUserName = errors.New("user name cannot be empty")
	// ErrInvalidUser 用户信息无效
	ErrInvalidUser = errors.New("invalid user")
)

// User 用户实体
// 表示系统中的一个用户，是领域模型的核心实体之一
//
// 实体设计原则：
// 1. 封装业务行为：不仅是数据容器，还包含业务逻辑
// 2. 保护不变性：通过方法而非直接访问来修改状态
// 3. 维护一致性：确保状态变化不会破坏业务规则
type User struct {
	// ID 用户的唯一标识
	// 使用字符串类型，可以存储 UUID 等格式
	// 在实际项目中，可能使用 domain.UserID 这样的值对象类型
	ID string

	// Name 用户名
	// 不能为空，需要在创建和更新时验证
	Name string

	// Email 邮箱
	// 使用邮箱值对象，自动验证格式
	Email *valueobject.Email

	// Phone 手机号
	// 使用手机号值对象，自动验证格式
	Phone *valueobject.Phone

	// CreatedAt 创建时间
	// 记录用户创建的时间戳
	CreatedAt time.Time

	// UpdatedAt 更新时间
	// 记录用户最后更新的时间戳
	UpdatedAt time.Time
}

// NewUser 创建新的用户实体
// 这是用户实体的构造函数，用于创建有效的用户对象
//
// 参数：
//   - id: 用户唯一标识
//   - name: 用户名
//   - email: 邮箱值对象
//   - phone: 手机号值对象
//
// 返回：
//   - *User: 用户实体指针
//   - error: 验证失败时返回错误
//
// 业务规则：
//   - ID 不能为空
//   - 用户名不能为空
//   - 邮箱和手机号必须有效（通过值对象保证）
func NewUser(id, name string, email *valueobject.Email, phone *valueobject.Phone) (*User, error) {
	// 验证 ID 不能为空
	if id == "" {
		return nil, ErrInvalidUser
	}

	// 验证用户名不能为空
	if name == "" {
		return nil, ErrEmptyUserName
	}

	// 验证邮箱和手机号不能为空
	if email == nil || phone == nil {
		return nil, ErrInvalidUser
	}

	// 获取当前时间
	now := time.Now()

	// 创建并返回用户实体
	return &User{
		ID:        id,
		Name:      name,
		Email:     email,
		Phone:     phone,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// Update 更新用户信息
// 更新用户的基本信息，并自动更新 UpdatedAt 时间戳
//
// 参数：
//   - name: 新的用户名
//   - email: 新的邮箱值对象
//   - phone: 新的手机号值对象
//
// 返回：
//   - error: 验证失败时返回错误
//
// 业务规则：
//   - 用户名不能为空
//   - 邮箱和手机号必须有效
func (u *User) Update(name string, email *valueobject.Email, phone *valueobject.Phone) error {
	// 验证用户名不能为空
	if name == "" {
		return ErrEmptyUserName
	}

	// 验证邮箱和手机号不能为空
	if email == nil || phone == nil {
		return ErrInvalidUser
	}

	// 更新用户信息
	u.Name = name
	u.Email = email
	u.Phone = phone
	u.UpdatedAt = time.Now()

	return nil
}

// UpdateName 仅更新用户名
// 这是一个细粒度的更新方法，用于只修改用户名的情况
//
// 参数：
//   - name: 新的用户名
//
// 返回：
//   - error: 用户名为空时返回错误
func (u *User) UpdateName(name string) error {
	// 验证用户名不能为空
	if name == "" {
		return ErrEmptyUserName
	}

	// 更新用户名和时间戳
	u.Name = name
	u.UpdatedAt = time.Now()

	return nil
}

// UpdateEmail 仅更新邮箱
//
// 参数：
//   - email: 新的邮箱值对象
func (u *User) UpdateEmail(email *valueobject.Email) {
	u.Email = email
	u.UpdatedAt = time.Now()
}

// UpdatePhone 仅更新手机号
//
// 参数：
//   - phone: 新的手机号值对象
func (u *User) UpdatePhone(phone *valueobject.Phone) {
	u.Phone = phone
	u.UpdatedAt = time.Now()
}

// Equals 判断两个用户是否相等
// 实体通过 ID 判断相等，而不是通过属性值
// 这是实体和值对象的关键区别
//
// 参数：
//   - other: 另一个用户实体
//
// 返回：
//   - bool: 如果 ID 相同则返回 true
func (u *User) Equals(other *User) bool {
	if u == nil || other == nil {
		return false
	}
	return u.ID == other.ID
}

// IsNew 判断用户是否是新创建的
// 通过检查 CreatedAt 和 UpdatedAt 是否相等来判断
// 在某些场景下，可能需要区分新建和更新的用户
//
// 返回：
//   - bool: 如果是新创建的用户返回 true
func (u *User) IsNew() bool {
	return u.CreatedAt.Equal(u.UpdatedAt)
}
