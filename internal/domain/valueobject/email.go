// Package valueobject 定义领域值对象
// 值对象是不可变的对象，通过属性值标识身份，而不是通过 ID
// 值对象用于封装概念、验证逻辑和业务规则
package valueobject

import (
	"errors"
	"regexp"
)

// 定义邮箱相关的错误
var (
	// ErrInvalidEmail 邮箱格式无效
	ErrInvalidEmail = errors.New("invalid email format")
)

// Email 邮箱值对象
// 封装邮箱的验证逻辑和格式规范化
// 设计要点：
// 1. 不可变性：创建后不能修改
// 2. 自验证：创建时自动验证格式
// 3. 无身份标识：通过属性值比较，不依赖 ID
type Email struct {
	value string // 邮箱地址
}

// NewEmail 创建新的邮箱值对象
// 参数：value - 邮箱地址字符串
// 返回：Email 对象和可能的错误
//
// 验证规则：
// - 不能为空
// - 必须包含 @ 符号
// - @ 符号前后必须有内容
// - 必须符合标准邮箱格式
func NewEmail(value string) (*Email, error) {
	// 检查是否为空
	if value == "" {
		return nil, ErrInvalidEmail
	}

	// 使用正则表达式验证邮箱格式
	// 正则说明：
	// ^[a-zA-Z0-9._%+-]+    - 邮箱用户名部分：允许字母、数字、点、下划线、百分号、加号、减号
	// @                      - 必须包含 @ 符号
	// [a-zA-Z0-9.-]+         - 域名部分：允许字母、数字、点、减号
	// \.[a-zA-Z]{2,}$        - 顶级域名：点后跟至少2个字母
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

	if !emailRegex.MatchString(value) {
		return nil, ErrInvalidEmail
	}

	// 创建并返回邮箱对象
	return &Email{
		value: value,
	}, nil
}

// Value 返回邮箱地址字符串
// 这是一个 getter 方法，因为是值对象，不允许修改内部值
// 这样保证了不可变性
func (e *Email) Value() string {
	return e.value
}

// Equals 判断两个邮箱是否相等
// 值对象通过属性值比较，不通过 ID 比较
// 这样可以确保相同的邮箱值被视为同一个对象
func (e *Email) Equals(other *Email) bool {
	if e == nil || other == nil {
		return false
	}
	return e.value == other.value
}

// String 返回邮箱的字符串表示
// 用于日志输出和调试
func (e *Email) String() string {
	return e.value
}
