package value_object

import (
	"errors"
	"regexp"
	"strings"
)

// Email 邮箱值对象
type Email struct {
	value string
}

// NewEmail 创建新的邮箱值对象
func NewEmail(email string) (*Email, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	
	if email == "" {
		return nil, errors.New("email cannot be empty")
	}
	
	if !isValidEmail(email) {
		return nil, errors.New("invalid email format")
	}
	
	return &Email{value: email}, nil
}

// Value 返回邮箱值
func (e *Email) Value() string {
	return e.value
}

// String 实现 Stringer 接口
func (e *Email) String() string {
	return e.value
}

// Equals 检查两个邮箱是否相等
func (e *Email) Equals(other *Email) bool {
	if other == nil {
		return false
	}
	return e.value == other.value
}

// isValidEmail 验证邮箱格式
func isValidEmail(email string) bool {
	// 基本的邮箱格式验证
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}