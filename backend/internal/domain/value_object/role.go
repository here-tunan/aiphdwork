package value_object

import (
	"errors"
	"strings"
)

// Role 用户角色值对象
type Role struct {
	value string
}

// 预定义的角色常量
const (
	RoleCompany    = "company"
	RoleJobseeker  = "jobseeker"
	RoleAdmin      = "admin" // 后续版本使用
)

// 有效角色列表
var validRoles = map[string]bool{
	RoleCompany:   true,
	RoleJobseeker: true,
	RoleAdmin:     true,
}

// NewRole 创建新的角色值对象
func NewRole(role string) (*Role, error) {
	role = strings.TrimSpace(strings.ToLower(role))
	
	if role == "" {
		return nil, errors.New("role cannot be empty")
	}
	
	if !validRoles[role] {
		return nil, errors.New("invalid role: must be company, jobseeker, or admin")
	}
	
	return &Role{value: role}, nil
}

// Value 返回角色值
func (r *Role) Value() string {
	return r.value
}

// String 实现 Stringer 接口
func (r *Role) String() string {
	return r.value
}

// Equals 检查两个角色是否相等
func (r *Role) Equals(other *Role) bool {
	if other == nil {
		return false
	}
	return r.value == other.value
}

// IsCompany 检查是否为企业角色
func (r *Role) IsCompany() bool {
	return r.value == RoleCompany
}

// IsJobseeker 检查是否为求职者角色
func (r *Role) IsJobseeker() bool {
	return r.value == RoleJobseeker
}

// IsAdmin 检查是否为管理员角色
func (r *Role) IsAdmin() bool {
	return r.value == RoleAdmin
}

// GetValidRoles 返回所有有效角色列表
func GetValidRoles() []string {
	roles := make([]string, 0, len(validRoles))
	for role := range validRoles {
		roles = append(roles, role)
	}
	return roles
}