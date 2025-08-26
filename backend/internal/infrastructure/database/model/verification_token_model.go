package model

import (
	"time"
	
	"phd-job-platform/internal/domain/entity"
)

// VerificationTokenModel represents the database model for verification tokens
type VerificationTokenModel struct {
	ID        int64      `xorm:"pk autoincr 'id'" json:"id"`
	UserID    int64      `xorm:"not null index 'user_id'" json:"user_id"`
	Token     string     `xorm:"varchar(64) not null unique index 'token'" json:"token"`
	Type      string     `xorm:"varchar(32) not null index 'type'" json:"type"`
	Target    string     `xorm:"varchar(255) not null index 'target'" json:"target"` // 邮箱或手机号
	ExpiresAt time.Time  `xorm:"not null 'expires_at'" json:"expires_at"`
	UsedAt    *time.Time `xorm:"'used_at'" json:"used_at"`
	CreatedAt time.Time  `xorm:"created" json:"created_at"`
	UpdatedAt time.Time  `xorm:"updated" json:"updated_at"`
}

// TableName returns the database table name for VerificationTokenModel
func (VerificationTokenModel) TableName() string {
	return "verification_tokens"
}

// ToEntity converts the model to domain entity
func (m *VerificationTokenModel) ToEntity() *entity.VerificationToken {
	return &entity.VerificationToken{
		ID:        m.ID,
		UserID:    m.UserID,
		Token:     m.Token,
		Type:      entity.TokenType(m.Type),
		Target:    m.Target,
		ExpiresAt: m.ExpiresAt,
		UsedAt:    m.UsedAt,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

// NewVerificationTokenModelFromEntity creates a model from domain entity
func NewVerificationTokenModelFromEntity(token *entity.VerificationToken) *VerificationTokenModel {
	return &VerificationTokenModel{
		ID:        token.ID,
		UserID:    token.UserID,
		Token:     token.Token,
		Type:      string(token.Type),
		Target:    token.Target,
		ExpiresAt: token.ExpiresAt,
		UsedAt:    token.UsedAt,
		CreatedAt: token.CreatedAt,
		UpdatedAt: token.UpdatedAt,
	}
}