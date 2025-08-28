package service

import (
	"fmt"
	"time"

	"phd-job-platform/internal/domain/entity"
	"phd-job-platform/internal/domain/repository"
	"phd-job-platform/internal/domain/value_object"
	"phd-job-platform/internal/infrastructure/config"
	"phd-job-platform/internal/infrastructure/email"
)

// VerificationService handles token-based verification workflows
type VerificationService struct {
	tokenRepo    repository.VerificationTokenRepository
	userRepo     repository.UserRepository
	emailService *email.EmailService
	config       *config.EmailConfig
}

// NewVerificationService creates a new verification service instance
func NewVerificationService(
	tokenRepo repository.VerificationTokenRepository,
	userRepo repository.UserRepository,
	emailService *email.EmailService,
	emailConfig *config.EmailConfig,
) *VerificationService {
	return &VerificationService{
		tokenRepo:    tokenRepo,
		userRepo:     userRepo,
		emailService: emailService,
		config:       emailConfig,
	}
}

// SendEmailVerification sends an email verification message to the user
func (s *VerificationService) SendEmailVerification(userID int64, email string) error {
	// 检查短时间内发送频率（防止恶意请求）
	since := time.Now().Add(-1 * time.Minute) // 1分钟内
	count, err := s.tokenRepo.CountByUserIDAndTypeAndTime(userID, entity.TokenTypeEmailVerification, since)
	if err != nil {
		return fmt.Errorf("failed to check token frequency: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("verification email was sent recently, please wait a moment")
	}

	// 删除之前未使用的邮箱验证Token
	err = s.tokenRepo.DeleteByUserIDAndType(userID, entity.TokenTypeEmailVerification)
	if err != nil {
		return fmt.Errorf("failed to cleanup old tokens: %w", err)
	}

	// 创建新的验证Token
	token, err := entity.NewEmailVerificationToken(userID, email)
	if err != nil {
		return fmt.Errorf("failed to create verification token: %w", err)
	}

	// 保存Token到数据库
	err = s.tokenRepo.Create(token)
	if err != nil {
		return fmt.Errorf("failed to save verification token: %w", err)
	}

	// 获取用户信息
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	// 构造验证链接
	verifyURL := fmt.Sprintf("%s/auth/verify-email?token=%s", s.config.FrontendURL, token.Token)

	// 发送验证邮件
	err = s.emailService.SendVerificationEmail(email, user.Email().String(), verifyURL)
	if err != nil {
		return fmt.Errorf("failed to send verification email: %w", err)
	}

	return nil
}

// SendPhoneVerification sends a phone verification code to the user
func (s *VerificationService) SendPhoneVerification(userID int64, phone string) error {
	// 检查发送频率
	since := time.Now().Add(-1 * time.Minute)
	count, err := s.tokenRepo.CountByUserIDAndTypeAndTime(userID, entity.TokenTypePhoneVerification, since)
	if err != nil {
		return fmt.Errorf("failed to check token frequency: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("verification code was sent recently, please wait a moment")
	}

	// 删除之前的验证码
	err = s.tokenRepo.DeleteByUserIDAndType(userID, entity.TokenTypePhoneVerification)
	if err != nil {
		return fmt.Errorf("failed to cleanup old tokens: %w", err)
	}

	// 创建短信验证码Token（6位数字）
	token, err := entity.NewPhoneVerificationToken(userID, phone)
	if err != nil {
		return fmt.Errorf("failed to create verification token: %w", err)
	}

	// 保存Token
	err = s.tokenRepo.Create(token)
	if err != nil {
		return fmt.Errorf("failed to save verification token: %w", err)
	}

	// TODO: 集成短信服务发送验证码
	// 暂时返回成功，等待短信服务集成
	return nil
}

// VerifyEmailToken validates an email verification token and returns the user
func (s *VerificationService) VerifyEmailToken(tokenStr string) (*entity.User, error) {
	// 查找Token
	token, err := s.tokenRepo.FindByToken(tokenStr)
	if err != nil {
		return nil, fmt.Errorf("invalid verification token")
	}

	// 验证Token有效性
	if !token.IsValid() {
		if token.IsExpired() {
			return nil, fmt.Errorf("verification token has expired")
		}
		if token.IsUsed() {
			return nil, fmt.Errorf("verification token has already been used")
		}
	}

	// 确认是邮箱验证类型
	if token.Type != entity.TokenTypeEmailVerification {
		return nil, fmt.Errorf("invalid token type for email verification")
	}

	// 获取用户
	user, err := s.userRepo.GetByID(token.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// 标记Token为已使用
	err = token.MarkAsUsed()
	if err != nil {
		return nil, fmt.Errorf("failed to mark token as used: %w", err)
	}

	// 更新Token状态
	err = s.tokenRepo.Update(token)
	if err != nil {
		return nil, fmt.Errorf("failed to update token: %w", err)
	}

	// 更新用户的邮箱验证状态
	err = user.VerifyEmail()
	if err != nil {
		return nil, fmt.Errorf("failed to verify user email: %w", err)
	}

	// 保存用户的邮箱验证状态到数据库
	err = s.userRepo.Update(user)
	if err != nil {
		return nil, fmt.Errorf("failed to update user verification status: %w", err)
	}

	return user, nil
}

// VerifyPhoneToken validates a phone verification code
func (s *VerificationService) VerifyPhoneToken(userID int64, phone, tokenStr string) error {
	// 查找匹配的Token
	token, err := s.tokenRepo.FindByUserIDTypeAndTarget(userID, entity.TokenTypePhoneVerification, phone)
	if err != nil {
		return fmt.Errorf("invalid verification code")
	}

	// 验证Token值
	if token.Token != tokenStr {
		return fmt.Errorf("invalid verification code")
	}

	// 验证Token有效性
	if !token.IsValid() {
		if token.IsExpired() {
			return fmt.Errorf("verification code has expired")
		}
		if token.IsUsed() {
			return fmt.Errorf("verification code has already been used")
		}
	}

	// 标记Token为已使用
	err = token.MarkAsUsed()
	if err != nil {
		return fmt.Errorf("failed to mark token as used: %w", err)
	}

	// 更新Token状态
	err = s.tokenRepo.Update(token)
	if err != nil {
		return fmt.Errorf("failed to update token: %w", err)
	}

	return nil
}

// SendPasswordResetToken sends a password reset token to the user's email
func (s *VerificationService) SendPasswordResetToken(emailStr string) error {
	// 创建Email值对象
	emailVO, err := value_object.NewEmail(emailStr)
	if err != nil {
		return fmt.Errorf("invalid email address: %w", err)
	}

	// 通过邮箱查找用户
	user, err := s.userRepo.GetByEmail(emailVO)
	if err != nil {
		// 为了安全，不暴露用户是否存在
		return nil
	}

	// 检查发送频率
	since := time.Now().Add(-5 * time.Minute) // 5分钟内只能发送一次
	count, err := s.tokenRepo.CountByUserIDAndTypeAndTime(user.ID(), entity.TokenTypePasswordReset, since)
	if err != nil {
		return fmt.Errorf("failed to check token frequency: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("password reset email was sent recently, please wait a moment")
	}

	// 删除之前的重置Token
	err = s.tokenRepo.DeleteByUserIDAndType(user.ID(), entity.TokenTypePasswordReset)
	if err != nil {
		return fmt.Errorf("failed to cleanup old tokens: %w", err)
	}

	// 创建密码重置Token
	token, err := entity.NewPasswordResetToken(user.ID(), emailStr)
	if err != nil {
		return fmt.Errorf("failed to create reset token: %w", err)
	}

	// 保存Token
	err = s.tokenRepo.Create(token)
	if err != nil {
		return fmt.Errorf("failed to save reset token: %w", err)
	}

	// 构造重置链接
	resetURL := fmt.Sprintf("%s/auth/reset-password?token=%s", s.config.FrontendURL, token.Token)

	// 发送密码重置邮件
	err = s.emailService.SendPasswordResetEmail(emailStr, user.Email().String(), resetURL)
	if err != nil {
		return fmt.Errorf("failed to send password reset email: %w", err)
	}

	return nil
}

// VerifyPasswordResetToken validates a password reset token and returns the user
func (s *VerificationService) VerifyPasswordResetToken(tokenStr string) (*entity.User, error) {
	// 查找Token
	token, err := s.tokenRepo.FindByToken(tokenStr)
	if err != nil {
		return nil, fmt.Errorf("invalid reset token")
	}

	// 验证Token有效性
	if !token.IsValid() {
		if token.IsExpired() {
			return nil, fmt.Errorf("reset token has expired")
		}
		if token.IsUsed() {
			return nil, fmt.Errorf("reset token has already been used")
		}
	}

	// 确认是密码重置类型
	if token.Type != entity.TokenTypePasswordReset {
		return nil, fmt.Errorf("invalid token type for password reset")
	}

	// 获取用户
	user, err := s.userRepo.GetByID(token.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	return user, nil
}

// ConsumePasswordResetToken marks a password reset token as used
func (s *VerificationService) ConsumePasswordResetToken(tokenStr string) error {
	// 查找Token
	token, err := s.tokenRepo.FindByToken(tokenStr)
	if err != nil {
		return fmt.Errorf("invalid reset token")
	}

	// 标记Token为已使用
	err = token.MarkAsUsed()
	if err != nil {
		return fmt.Errorf("failed to mark token as used: %w", err)
	}

	// 更新Token状态
	err = s.tokenRepo.Update(token)
	if err != nil {
		return fmt.Errorf("failed to update token: %w", err)
	}

	return nil
}

// CleanupExpiredTokens removes expired tokens from the database
func (s *VerificationService) CleanupExpiredTokens() error {
	return s.tokenRepo.DeleteExpiredTokens()
}
