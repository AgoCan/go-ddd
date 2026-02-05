// Package dto 定义数据传输对象
// DTO（Data Transfer Object）用于在不同层之间传输数据
// DTO 是纯粹的数据容器，不包含业务逻辑
//
// 为什么需要 DTO？
// 1. 解耦：解耦不同层的数据结构
// 2. 控制：控制暴露给外部的数据字段
// 3. 转换：将领域对象转换为适合传输的格式
// 4. 性能：只传输必要的数据，避免暴露内部结构
package dto

import (
	"time"
)

// CreateUserDTO 创建用户请求 DTO
// 定义创建用户时需要的数据结构
//
// 设计要点：
// 1. 使用 json tag 指定 JSON 字段名
// 2. 使用 binding tag 指定验证规则
// 3. 不包含 ID、创建时间等由系统生成的字段
// 4. 使用简单类型（string）而不是领域类型（Email、Phone）
type CreateUserDTO struct {
	// Name 用户名
	// binding:"required" 表示此字段为必填
	Name string `json:"name" binding:"required"`

	// Email 邮箱地址
	// binding:"required,email" 表示必填且必须是邮箱格式
	Email string `json:"email" binding:"required,email"`

	// Phone 手机号
	// binding:"required" 表示必填
	Phone string `json:"phone" binding:"required"`
}

// UpdateUserDTO 更新用户请求 DTO
// 定义更新用户时需要的数据结构
//
// 设计要点：
// 1. 所有字段都是可选的（部分更新）
// 2. 使用 omitempty tag 忽略空值字段
// 3. 不包含不能更新的字段（如 ID、创建时间）
type UpdateUserDTO struct {
	// Name 用户名（可选）
	Name string `json:"name,omitempty"`

	// Email 邮箱地址（可选）
	// 如果提供，会进行邮箱格式验证
	Email string `json:"email,omitempty"`

	// Phone 手机号（可选）
	Phone string `json:"phone,omitempty"`
}

// UserDTO 用户响应 DTO
// 定义返回给客户端的用户数据结构
//
// 设计要点：
// 1. 包含客户端需要的所有字段
// 2. 使用时间字符串而不是 time.Time 类型
// 3. 字段使用 JSON tag 指定输出格式
// 4. 不包含敏感信息（如果有）
type UserDTO struct {
	// ID 用户唯一标识
	ID string `json:"id"`

	// Name 用户名
	Name string `json:"name"`

	// Email 邮箱地址
	Email string `json:"email"`

	// Phone 手机号
	Phone string `json:"phone"`

	// CreatedAt 创建时间（RFC3339 格式）
	CreatedAt string `json:"created_at"`

	// UpdatedAt 更新时间（RFC3339 格式）
	UpdatedAt string `json:"updated_at"`
}

// NewUserDTO 从领域对象创建用户 DTO
// 这是领域对象到 DTO 的转换函数
//
// 参数：
//   - id: 用户 ID
//   - name: 用户名
//   - email: 邮箱地址
//   - phone: 手机号
//   - createdAt: 创建时间
//   - updatedAt: 更新时间
//
// 返回：
//   - *UserDTO: 用户 DTO 对象
//
// 转换逻辑：
// 1. 将时间转换为 RFC3339 格式的字符串
// 2. 值对象（Email、Phone）提取其值
// 3. 返回标准化的 DTO 对象
func NewUserDTO(id, name, email, phone string, createdAt, updatedAt time.Time) *UserDTO {
	return &UserDTO{
		ID:        id,
		Name:      name,
		Email:     email,
		Phone:     phone,
		CreatedAt: createdAt.Format(time.RFC3339),
		UpdatedAt: updatedAt.Format(time.RFC3339),
	}
}

// UserListDTO 用户列表响应 DTO
// 定义返回用户列表时的数据结构
type UserListDTO struct {
	// Users 用户列表
	Users []*UserDTO `json:"users"`

	// Total 总数
	Total int `json:"total"`
}

// NewUserListDTO 创建用户列表 DTO
//
// 参数：
//   - users: 用户 DTO 列表
//
// 返回：
//   - *UserListDTO: 用户列表 DTO 对象
func NewUserListDTO(users []*UserDTO) *UserListDTO {
	return &UserListDTO{
		Users: users,
		Total: len(users),
	}
}

// ErrorResponse 错误响应 DTO
// 定义统一的错误响应格式
type ErrorResponse struct {
	// Error 错误信息
	Error string `json:"error"`

	// Message 详细错误描述（可选）
	Message string `json:"message,omitempty"`

	// Code 错误码（可选）
	Code string `json:"code,omitempty"`
}

// NewErrorResponse 创建错误响应 DTO
//
// 参数：
//   - err: 错误信息
//   - message: 详细描述（可选）
//   - code: 错误码（可选）
//
// 返回：
//   - *ErrorResponse: 错误响应 DTO 对象
func NewErrorResponse(err string, message, code string) *ErrorResponse {
	return &ErrorResponse{
		Error:   err,
		Message: message,
		Code:    code,
	}
}
