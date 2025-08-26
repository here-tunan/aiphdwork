package service

import (
	"errors"

	"phd-job-platform/internal/application/dto"
	"phd-job-platform/internal/domain/entity"
	"phd-job-platform/internal/domain/repository"
	"phd-job-platform/internal/domain/value_object"
	"phd-job-platform/internal/infrastructure/auth"
)

// Authentication error definitions
var (
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid email or password") 
	ErrUserNotFound       = errors.New("user not found")
)

// AuthService handles authentication business logic
type AuthService struct {
	userRepo        repository.UserRepository
	passwordService *auth.PasswordService
	jwtService      *auth.JWTService
}

// NewAuthService creates a new authentication service instance
func NewAuthService(
	userRepo repository.UserRepository,
	passwordService *auth.PasswordService,
	jwtService *auth.JWTService,
) *AuthService {
	return &AuthService{
		userRepo:        userRepo,
		passwordService: passwordService,
		jwtService:      jwtService,
	}
}

// Register creates a new user account
func (s *AuthService) Register(req *dto.RegisterRequest) (*dto.AuthResponse, error) {
	// Validate password strength
	if err := s.passwordService.ValidatePasswordStrength(req.Password); err != nil {
		return nil, err
	}

	// Create value objects
	email, err := value_object.NewEmail(req.Email)
	if err != nil {
		return nil, err
	}

	role, err := value_object.NewRole(req.Role)
	if err != nil {
		return nil, err
	}

	// Check if email already exists
	existingUser, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, ErrEmailAlreadyExists
	}

	// Hash password
	hashedPassword, err := s.passwordService.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// Create new user entity
	user, err := entity.NewUser(email, hashedPassword, role)
	if err != nil {
		return nil, err
	}

	// Save user to database
	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	// Generate JWT token
	token, err := s.jwtService.GenerateToken(user.ID(), user.Email().Value(), user.Role().Value())
	if err != nil {
		return nil, err
	}

	// Return response
	return &dto.AuthResponse{
		Token: token,
		User: dto.UserInfo{
			ID:    user.ID(),
			Email: user.Email().Value(),
			Role:  user.Role().Value(),
		},
	}, nil
}

// Login authenticates a user and returns JWT token
func (s *AuthService) Login(req *dto.LoginRequest) (*dto.AuthResponse, error) {
	// Create email value object
	email, err := value_object.NewEmail(req.Email)
	if err != nil {
		return nil, err
	}

	// Find user by email
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}

	// Check if user is active
	if !user.IsActive() {
		return nil, errors.New("account is deactivated")
	}

	// Check if account is locked due to too many failed attempts
	if user.IsLocked() {
		return nil, errors.New("account is temporarily locked due to too many failed login attempts")
	}

	// Verify password
	if err := s.passwordService.VerifyPassword(user.PasswordHash(), req.Password); err != nil {
		// Increment failed login attempts
		user.IncrementLoginAttempts()
		s.userRepo.Update(user) // Ignore error for now
		return nil, ErrInvalidCredentials
	}

	// Reset login attempts on successful login
	user.ResetLoginAttempts()
	user.UpdateLastLogin()

	// Update user in database
	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	// Generate JWT token
	token, err := s.jwtService.GenerateToken(user.ID(), user.Email().Value(), user.Role().Value())
	if err != nil {
		return nil, err
	}

	// Return response
	return &dto.AuthResponse{
		Token: token,
		User: dto.UserInfo{
			ID:    user.ID(),
			Email: user.Email().Value(),
			Role:  user.Role().Value(),
		},
	}, nil
}

// GetUserByID retrieves user information by ID
func (s *AuthService) GetUserByID(userID int64) (*dto.UserInfo, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	return &dto.UserInfo{
		ID:    user.ID(),
		Email: user.Email().Value(),
		Role:  user.Role().Value(),
	}, nil
}
