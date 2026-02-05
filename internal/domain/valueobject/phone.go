// Package valueobject 定义领域值对象
package valueobject

import (
	"errors"
	"regexp"
)

// 定义手机号相关的错误
var (
	// ErrInvalidPhone 手机号格式无效
	ErrInvalidPhone = errors.New("invalid phone format")
)

// Phone 手机号值对象
// 封装手机号的验证逻辑和格式规范化
// 设计要点：
// 1. 不可变性：创建后不能修改
// 2. 自验证：创建时自动验证格式
// 3. 无身份标识：通过属性值比较
type Phone struct {
	value string // 手机号码
}

// NewPhone 创建新的手机号值对象
// 参数：value - 手机号字符串
// 返回：Phone 对象和可能的错误
//
// 验证规则：
// - 不能为空
// - 必须是 11 位数字
// - 必须以 1 开头
// - 第二位必须是 3-9 之间的数字（中国手机号规则）
func NewPhone(value string) (*Phone, error) {
	// 检查是否为空
	if value == "" {
		return nil, ErrInvalidPhone
	}

	// 使用正则表达式验证手机号格式
	// 正则说明：
	// ^1               - 必须以 1 开头
	// [3-9]            - 第二位必须是 3-9
	// \d{9}$           - 后面跟着 9 位数字
	phoneRegex := regexp.MustCompile(`^1[3-9]\d{9}$`)

	if !phoneRegex.MatchString(value) {
		return nil, ErrInvalidPhone
	}

	// 创建并返回手机号对象
	return &Phone{
		value: value,
	}, nil
}

// Value 返回手机号字符串
// 这是一个 getter 方法，因为不允许修改内部值
// 这样保证了不可变性
func (p *Phone) Value() string {
	return p.value
}

// Equals 判断两个手机号是否相等
// 值对象通过属性值比较
func (p *Phone) Equals(other *Phone) bool {
	if p == nil || other == nil {
		return false
	}
	return p.value == other.value
}

// String 返回手机号的字符串表示
// 用于日志输出和调试
func (p *Phone) String() string {
	return p.value
}
