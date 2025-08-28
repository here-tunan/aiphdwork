package entity

import (
	"time"

	"phd-job-platform/internal/domain/value_object"
)

// User 用户聚合根
type User struct {
	id              int64
	email           *value_object.Email
	passwordHash    string
	role            *value_object.Role
	avatarURL       string
	emailVerifiedAt *time.Time
	loginAttempts   int
	lastLoginAt     time.Time
	createdAt       time.Time
	updatedAt       time.Time
}

// NewUser 创建新用户
func NewUser(email *value_object.Email, passwordHash string, role *value_object.Role) (*User, error) {
	now := time.Now()

	return &User{
		email:         email,
		passwordHash:  passwordHash,
		role:          role,
		loginAttempts: 0,
		createdAt:     now,
		updatedAt:     now,
	}, nil
}

// NewUserWithID 从数据库加载用户（带ID）
func NewUserWithID(id int64, email *value_object.Email, passwordHash string, role *value_object.Role,
	avatarURL string, emailVerifiedAt *time.Time, loginAttempts int, lastLoginAt, createdAt, updatedAt time.Time) *User {
	return &User{
		id:              id,
		email:           email,
		passwordHash:    passwordHash,
		role:            role,
		avatarURL:       avatarURL,
		emailVerifiedAt: emailVerifiedAt,
		loginAttempts:   loginAttempts,
		lastLoginAt:     lastLoginAt,
		createdAt:       createdAt,
		updatedAt:       updatedAt,
	}
}

// ID 获取用户ID
func (u *User) ID() int64 {
	return u.id
}

// SetID 设置用户ID（用于数据库插入后设置生成的ID）
func (u *User) SetID(id int64) {
	u.id = id
}

// Email 获取用户邮箱
func (u *User) Email() *value_object.Email {
	return u.email
}

// PasswordHash 获取密码哈希
func (u *User) PasswordHash() string {
	return u.passwordHash
}

// Role 获取用户角色
func (u *User) Role() *value_object.Role {
	return u.role
}

// LoginAttempts 获取登录尝试次数
func (u *User) LoginAttempts() int {
	return u.loginAttempts
}

// LastLoginAt 获取最后登录时间
func (u *User) LastLoginAt() time.Time {
	return u.lastLoginAt
}

// CreatedAt 获取创建时间
func (u *User) CreatedAt() time.Time {
	return u.createdAt
}

// UpdatedAt 获取更新时间
func (u *User) UpdatedAt() time.Time {
	return u.updatedAt
}

// UpdatePassword 更新密码
func (u *User) UpdatePassword(newPasswordHash string) {
	u.passwordHash = newPasswordHash
	u.updatedAt = time.Now()
}

// UpdateEmail 更新邮箱
func (u *User) UpdateEmail(newEmail *value_object.Email) {
	u.email = newEmail
	u.updatedAt = time.Now()
}

// IncrementLoginAttempts 增加登录尝试次数
func (u *User) IncrementLoginAttempts() {
	u.loginAttempts++
	u.updatedAt = time.Now()
}

// ResetLoginAttempts 重置登录尝试次数
func (u *User) ResetLoginAttempts() {
	u.loginAttempts = 0
	u.updatedAt = time.Now()
}

// UpdateLastLogin 更新最后登录时间
func (u *User) UpdateLastLogin() {
	u.lastLoginAt = time.Now()
	u.updatedAt = time.Now()
}

// IsCompany 检查是否为企业用户
func (u *User) IsCompany() bool {
	return u.role.IsCompany()
}

// IsJobseeker 检查是否为求职者用户
func (u *User) IsJobseeker() bool {
	return u.role.IsJobseeker()
}

// IsAdmin 检查是否为管理员用户
func (u *User) IsAdmin() bool {
	return u.role.IsAdmin()
}

// IsLocked 检查账户是否被锁定（登录尝试超过限制）
func (u *User) IsLocked() bool {
	const maxLoginAttempts = 10000
	return u.loginAttempts >= maxLoginAttempts
}

// IsActive 检查用户是否激活（简化版本：总是返回true）
func (u *User) IsActive() bool {
	// 在MVP版本中，我们简化用户状态管理
	// 所有注册的用户都被认为是激活状态
	return true
}

// AvatarURL 获取头像URL
func (u *User) AvatarURL() string {
	return u.avatarURL
}

// SetAvatarURL 设置头像URL
func (u *User) SetAvatarURL(url string) {
	u.avatarURL = url
	u.updatedAt = time.Now()
}

// EmailVerifiedAt 获取邮箱验证时间
func (u *User) EmailVerifiedAt() *time.Time {
	return u.emailVerifiedAt
}

// IsEmailVerified 检查邮箱是否已验证
func (u *User) IsEmailVerified() bool {
	return u.emailVerifiedAt != nil
}

// VerifyEmail 验证邮箱
func (u *User) VerifyEmail() error {
	now := time.Now()
	u.emailVerifiedAt = &now
	u.updatedAt = time.Now()
	return nil
}
