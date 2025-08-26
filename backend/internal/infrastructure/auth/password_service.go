package auth

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// PasswordService handles password encryption and verification
type PasswordService struct {
	cost int // bcrypt cost factor
}

// NewPasswordService creates a new password service instance
func NewPasswordService() *PasswordService {
	return &PasswordService{
		cost: 12, // bcrypt cost factor, ~0.25s verification time
	}
}

// HashPassword hashes a plain text password using bcrypt
func (p *PasswordService) HashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), p.cost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

// VerifyPassword verifies a password against its hash
func (p *PasswordService) VerifyPassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

// ValidatePasswordStrength validates password strength requirements
func (p *PasswordService) ValidatePasswordStrength(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters long")
	}
	return nil
}