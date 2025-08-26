package entity

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// TokenType represents different types of verification tokens
type TokenType string

// Token type constants for different verification scenarios
const (
	TokenTypeEmailVerification TokenType = "email_verification"
	TokenTypePhoneVerification TokenType = "phone_verification"
	TokenTypePasswordReset     TokenType = "password_reset"
	TokenTypeAccountActivation TokenType = "account_activation"
)

// VerificationToken represents a verification token for email, phone, or password reset
type VerificationToken struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	Token       string    `json:"token"`
	Type        TokenType `json:"type"`
	Target      string    `json:"target"`      // 验证目标：邮箱地址或手机号
	ExpiresAt   time.Time `json:"expires_at"`
	UsedAt      *time.Time `json:"used_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NewVerificationToken creates a new verification token with specified type and expiration
func NewVerificationToken(userID int64, tokenType TokenType, target string, expireDuration time.Duration) (*VerificationToken, error) {
	token, err := generateSecureToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	now := time.Now()
	return &VerificationToken{
		UserID:    userID,
		Token:     token,
		Type:      tokenType,
		Target:    target,
		ExpiresAt: now.Add(expireDuration),
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// NewEmailVerificationToken creates a new email verification token with 24-hour expiration
func NewEmailVerificationToken(userID int64, email string) (*VerificationToken, error) {
	return NewVerificationToken(userID, TokenTypeEmailVerification, email, 24*time.Hour)
}

// NewPhoneVerificationToken creates a new phone verification token with 10-minute expiration
func NewPhoneVerificationToken(userID int64, phone string) (*VerificationToken, error) {
	return NewVerificationToken(userID, TokenTypePhoneVerification, phone, 10*time.Minute)
}

// NewPasswordResetToken creates a new password reset token with 1-hour expiration
func NewPasswordResetToken(userID int64, target string) (*VerificationToken, error) {
	return NewVerificationToken(userID, TokenTypePasswordReset, target, 1*time.Hour)
}

// NewAccountActivationToken creates a new account activation token with 72-hour expiration
func NewAccountActivationToken(userID int64, target string) (*VerificationToken, error) {
	return NewVerificationToken(userID, TokenTypeAccountActivation, target, 72*time.Hour)
}

// IsExpired returns true if the token has passed its expiration time
func (t *VerificationToken) IsExpired() bool {
	return time.Now().After(t.ExpiresAt)
}

// IsUsed returns true if the token has already been consumed
func (t *VerificationToken) IsUsed() bool {
	return t.UsedAt != nil
}

// MarkAsUsed marks the token as consumed, preventing further use
func (t *VerificationToken) MarkAsUsed() error {
	if t.IsUsed() {
		return fmt.Errorf("token is already used")
	}
	
	if t.IsExpired() {
		return fmt.Errorf("token is expired")
	}

	now := time.Now()
	t.UsedAt = &now
	t.UpdatedAt = now
	return nil
}

// IsValid returns true if the token is neither expired nor used
func (t *VerificationToken) IsValid() bool {
	return !t.IsExpired() && !t.IsUsed()
}

// Validate performs comprehensive validation of the token's data
func (t *VerificationToken) Validate() error {
	if t.UserID <= 0 {
		return fmt.Errorf("invalid user ID")
	}
	
	if t.Token == "" {
		return fmt.Errorf("token cannot be empty")
	}
	
	if len(t.Token) < 32 {
		return fmt.Errorf("token is too short")
	}
	
	validTypes := []TokenType{
		TokenTypeEmailVerification,
		TokenTypePhoneVerification,
		TokenTypePasswordReset,
		TokenTypeAccountActivation,
	}
	
	isValid := false
	for _, validType := range validTypes {
		if t.Type == validType {
			isValid = true
			break
		}
	}
	
	if !isValid {
		return fmt.Errorf("invalid token type: %s", t.Type)
	}
	
	if t.ExpiresAt.IsZero() {
		return fmt.Errorf("expires_at cannot be empty")
	}
	
	if t.CreatedAt.IsZero() {
		return fmt.Errorf("created_at cannot be empty")
	}
	
	return nil
}

// GetRemainingTime returns the duration until the token expires
func (t *VerificationToken) GetRemainingTime() time.Duration {
	if t.IsExpired() {
		return 0
	}
	return time.Until(t.ExpiresAt)
}

func generateSecureToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}