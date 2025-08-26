package repository

import (
	"time"

	"phd-job-platform/internal/domain/entity"
)

// VerificationTokenRepository defines the data access interface for verification tokens
type VerificationTokenRepository interface {
	// 创建验证Token
	Create(token *entity.VerificationToken) error
	
	// 通过Token字符串查找
	FindByToken(token string) (*entity.VerificationToken, error)
	
	// 通过用户ID和类型查找未使用的Token
	FindByUserIDAndType(userID int64, tokenType entity.TokenType) (*entity.VerificationToken, error)
	
	// 通过用户ID、类型和目标查找未使用的Token
	FindByUserIDTypeAndTarget(userID int64, tokenType entity.TokenType, target string) (*entity.VerificationToken, error)
	
	// 更新Token使用状态
	MarkAsUsed(tokenID int64) error
	
	// 删除过期的Token
	DeleteExpiredTokens() error
	
	// 删除用户的特定类型Token（用于重新发送验证）
	DeleteByUserIDAndType(userID int64, tokenType entity.TokenType) error
	
	// 通过ID更新
	Update(token *entity.VerificationToken) error
	
	// 通过ID删除
	Delete(tokenID int64) error
	
	// 获取用户指定时间内的Token数量（防止频繁发送）
	CountByUserIDAndTypeAndTime(userID int64, tokenType entity.TokenType, since time.Time) (int, error)
}