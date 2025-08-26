package repository

import (
	"fmt"
	"time"

	"xorm.io/xorm"
	"phd-job-platform/internal/domain/entity"
	"phd-job-platform/internal/domain/repository"
	"phd-job-platform/internal/infrastructure/database/model"
)

type verificationTokenRepositoryImpl struct {
	db *xorm.Engine
}

// NewVerificationTokenRepository creates a new verification token repository implementation
func NewVerificationTokenRepository(db *xorm.Engine) repository.VerificationTokenRepository {
	return &verificationTokenRepositoryImpl{
		db: db,
	}
}

func (r *verificationTokenRepositoryImpl) Create(token *entity.VerificationToken) error {
	if err := token.Validate(); err != nil {
		return fmt.Errorf("invalid token: %w", err)
	}

	model := model.NewVerificationTokenModelFromEntity(token)
	_, err := r.db.Insert(model)
	if err != nil {
		return fmt.Errorf("failed to create verification token: %w", err)
	}

	token.ID = model.ID
	return nil
}

func (r *verificationTokenRepositoryImpl) FindByToken(tokenStr string) (*entity.VerificationToken, error) {
	var model model.VerificationTokenModel
	has, err := r.db.Where("token = ?", tokenStr).Get(&model)
	if err != nil {
		return nil, fmt.Errorf("failed to find token: %w", err)
	}
	if !has {
		return nil, fmt.Errorf("token not found")
	}

	return model.ToEntity(), nil
}

func (r *verificationTokenRepositoryImpl) FindByUserIDAndType(userID int64, tokenType entity.TokenType) (*entity.VerificationToken, error) {
	var model model.VerificationTokenModel
	has, err := r.db.Where("user_id = ? AND type = ? AND used_at IS NULL", userID, string(tokenType)).
		OrderBy("created_at DESC").Get(&model)
	if err != nil {
		return nil, fmt.Errorf("failed to find token: %w", err)
	}
	if !has {
		return nil, fmt.Errorf("token not found")
	}

	return model.ToEntity(), nil
}

func (r *verificationTokenRepositoryImpl) FindByUserIDTypeAndTarget(userID int64, tokenType entity.TokenType, target string) (*entity.VerificationToken, error) {
	var model model.VerificationTokenModel
	has, err := r.db.Where("user_id = ? AND type = ? AND target = ? AND used_at IS NULL", 
		userID, string(tokenType), target).
		OrderBy("created_at DESC").Get(&model)
	if err != nil {
		return nil, fmt.Errorf("failed to find token: %w", err)
	}
	if !has {
		return nil, fmt.Errorf("token not found")
	}

	return model.ToEntity(), nil
}

func (r *verificationTokenRepositoryImpl) MarkAsUsed(tokenID int64) error {
	now := time.Now()
	_, err := r.db.Where("id = ?", tokenID).Cols("used_at", "updated_at").
		Update(&model.VerificationTokenModel{
			UsedAt:    &now,
			UpdatedAt: now,
		})
	if err != nil {
		return fmt.Errorf("failed to mark token as used: %w", err)
	}
	return nil
}

func (r *verificationTokenRepositoryImpl) DeleteExpiredTokens() error {
	now := time.Now()
	_, err := r.db.Where("expires_at < ?", now).Delete(&model.VerificationTokenModel{})
	if err != nil {
		return fmt.Errorf("failed to delete expired tokens: %w", err)
	}
	return nil
}

func (r *verificationTokenRepositoryImpl) DeleteByUserIDAndType(userID int64, tokenType entity.TokenType) error {
	_, err := r.db.Where("user_id = ? AND type = ?", userID, string(tokenType)).
		Delete(&model.VerificationTokenModel{})
	if err != nil {
		return fmt.Errorf("failed to delete tokens: %w", err)
	}
	return nil
}

func (r *verificationTokenRepositoryImpl) Update(token *entity.VerificationToken) error {
	if err := token.Validate(); err != nil {
		return fmt.Errorf("invalid token: %w", err)
	}

	model := model.NewVerificationTokenModelFromEntity(token)
	model.UpdatedAt = time.Now()
	
	affected, err := r.db.Where("id = ?", token.ID).Update(model)
	if err != nil {
		return fmt.Errorf("failed to update token: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("token not found")
	}
	return nil
}

func (r *verificationTokenRepositoryImpl) Delete(tokenID int64) error {
	affected, err := r.db.Where("id = ?", tokenID).Delete(&model.VerificationTokenModel{})
	if err != nil {
		return fmt.Errorf("failed to delete token: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("token not found")
	}
	return nil
}

func (r *verificationTokenRepositoryImpl) CountByUserIDAndTypeAndTime(userID int64, tokenType entity.TokenType, since time.Time) (int, error) {
	count, err := r.db.Where("user_id = ? AND type = ? AND created_at > ?", 
		userID, string(tokenType), since).Count(&model.VerificationTokenModel{})
	if err != nil {
		return 0, fmt.Errorf("failed to count tokens: %w", err)
	}
	return int(count), nil
}