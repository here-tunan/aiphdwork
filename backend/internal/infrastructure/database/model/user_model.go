package model

import (
	"time"
)

// User 用户数据模型
type User struct {
	ID              int64     `xorm:"pk autoincr 'id'" json:"id"`
	Email           string    `xorm:"varchar(255) notnull unique 'email'" json:"email"`
	PasswordHash    string    `xorm:"varchar(60) notnull 'password_hash'" json:"-"` // bcrypt hash长度
	Role            string    `xorm:"varchar(20) notnull 'role'" json:"role"`
	AvatarURL       string    `xorm:"varchar(500) null 'avatar_url'" json:"avatar_url"`
	EmailVerifiedAt *time.Time `xorm:"datetime null 'email_verified_at'" json:"email_verified_at"`
	LoginAttempts   int       `xorm:"int default(0) 'login_attempts'" json:"login_attempts"`
	LastLoginAt     time.Time `xorm:"datetime null 'last_login_at'" json:"last_login_at"`
	CreatedAt       time.Time `xorm:"datetime created 'created_at'" json:"created_at"`
	UpdatedAt       time.Time `xorm:"datetime updated 'updated_at'" json:"updated_at"`
}

// TableName 返回表名
func (User) TableName() string {
	return "users"
}