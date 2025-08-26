package value_object

import (
	"errors"
	"strings"
	"unicode"
)

// Password 密码值对象
type Password struct {
	value string
}

// NewPassword 创建新的密码值对象
func NewPassword(password string) (*Password, error) {
	password = strings.TrimSpace(password)
	
	if err := validatePassword(password); err != nil {
		return nil, err
	}
	
	return &Password{value: password}, nil
}

// Value 返回密码值
func (p *Password) Value() string {
	return p.value
}

// String 实现 Stringer 接口，出于安全考虑，不返回实际密码
func (p *Password) String() string {
	return "****"
}

// validatePassword 验证密码强度
func validatePassword(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters long")
	}
	
	if len(password) > 128 {
		return errors.New("password must be less than 128 characters long")
	}
	
	// 至少包含一个字母
	hasLetter := false
	for _, char := range password {
		if unicode.IsLetter(char) {
			hasLetter = true
			break
		}
	}
	
	if !hasLetter {
		return errors.New("password must contain at least one letter")
	}
	
	return nil
}