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
	companyRepo     repository.CompanyRepository
	jobseekerRepo   repository.JobseekerRepository
	passwordService *auth.PasswordService
	jwtService      *auth.JWTService
}

// NewAuthService creates a new authentication service instance
func NewAuthService(
	userRepo repository.UserRepository,
	companyRepo repository.CompanyRepository,
	jobseekerRepo repository.JobseekerRepository,
	passwordService *auth.PasswordService,
	jwtService *auth.JWTService,
) *AuthService {
	return &AuthService{
		userRepo:        userRepo,
		companyRepo:     companyRepo,
		jobseekerRepo:   jobseekerRepo,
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

	// Create role-specific records
	if err := s.createRoleSpecificRecord(user.ID(), req); err != nil {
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

// ResetPassword resets a user's password
func (s *AuthService) ResetPassword(userID int64, newPassword string) error {
	// Validate password strength
	if err := s.passwordService.ValidatePasswordStrength(newPassword); err != nil {
		return err
	}

	// Get user
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}

	// Hash new password
	hashedPassword, err := s.passwordService.HashPassword(newPassword)
	if err != nil {
		return err
	}

	// Update password
	user.UpdatePassword(hashedPassword)

	// Reset login attempts
	user.ResetLoginAttempts()

	// Save to database
	return s.userRepo.Update(user)
}

// createRoleSpecificRecord creates company or jobseeker records based on user role
func (s *AuthService) createRoleSpecificRecord(userID int64, req *dto.RegisterRequest) error {
	switch req.Role {
	case "company":
		// Create company record if company information provided
		if req.CompanyName != "" {
			company, err := entity.NewCompany(
				userID,
				req.CompanyName,
				req.CompanyDescription,
				req.ContactPerson,
				req.ContactPhone,
			)
			if err != nil {
				return err
			}
			return s.companyRepo.Create(company)
		}
	case "jobseeker":
		// Always create a basic jobseeker record for jobseeker role
		name := req.JobseekerName
		if name == "" {
			// Use email username as fallback name
			name = "求职者" // Default name
		}

		jobseeker, err := entity.NewJobseeker(
			userID,
			name,
			req.JobseekerPhone,
			req.EducationLevel,
			req.Bio,
		)
		if err != nil {
			return err
		}
		return s.jobseekerRepo.Create(jobseeker)
	}
	return nil
}
