package controller

import (
	"errors"

	"phd-job-platform/internal/application/dto"
	"phd-job-platform/internal/application/service"
	"phd-job-platform/internal/infrastructure/storage"
	"phd-job-platform/internal/interfaces/http/middleware"
	"phd-job-platform/internal/interfaces/http/response"

	"github.com/gofiber/fiber/v2"
)

// AuthController handles authentication HTTP requests
type AuthController struct {
	authService         *service.AuthService
	verificationService *service.VerificationService
	ossService          *storage.OSSService
}

// NewAuthController creates a new authentication controller
func NewAuthController(authService *service.AuthService, verificationService *service.VerificationService, ossService *storage.OSSService) *AuthController {
	return &AuthController{
		authService:         authService,
		verificationService: verificationService,
		ossService:          ossService,
	}
}

// Register handles user registration requests
func (ac *AuthController) Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest

	// Parse request body
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request format")
	}

	// Call authentication service
	result, err := ac.authService.Register(&req)
	if err != nil {
		if errors.Is(err, service.ErrEmailAlreadyExists) {
			return response.Error(c, fiber.StatusConflict, "EMAIL_ALREADY_EXISTS", "Email already exists")
		}
		return response.BadRequest(c, err.Error())
	}

	// Send verification email after successful registration (if verification service is available)
	if ac.verificationService != nil {
		if err := ac.verificationService.SendEmailVerification(result.User.ID, req.Email); err != nil {
			// Log the error but don't fail the registration
			// The user is already created, they can request verification later
			c.Locals("email_error", err.Error())
		}
	}

	return response.Success(c, result, "User registered successfully")
}

// Login handles user login requests
func (ac *AuthController) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest

	// Parse request body
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request format")
	}

	// Call authentication service
	result, err := ac.authService.Login(&req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			return response.Unauthorized(c, "Invalid email or password")
		}
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, result, "Login successful")
}

// GetProfile returns current user profile information
func (ac *AuthController) GetProfile(c *fiber.Ctx) error {
	// Extract user ID from JWT token (set by auth middleware)
	userID, _, _, ok := middleware.GetUserFromContext(c)
	if !ok {
		return response.Unauthorized(c, "Invalid authentication")
	}

	// Get user information
	user, err := ac.authService.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			return response.NotFound(c, "User not found")
		}
		return response.InternalServerError(c, "Failed to get user information")
	}

	return response.Success(c, user, "User profile retrieved successfully")
}

// SendEmailVerification sends a verification email to the user
func (ac *AuthController) SendEmailVerification(c *fiber.Ctx) error {
	// Extract user ID from JWT token
	userID, email, _, ok := middleware.GetUserFromContext(c)
	if !ok {
		return response.Unauthorized(c, "Invalid authentication")
	}

	// Send verification email
	err := ac.verificationService.SendEmailVerification(userID, email)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, nil, "Verification email sent successfully")
}

// VerifyEmail verifies a user's email using a verification token
func (ac *AuthController) VerifyEmail(c *fiber.Ctx) error {
	token := c.Query("token")
	if token == "" {
		return response.BadRequest(c, "Verification token is required")
	}

	// Verify token and get user
	user, err := ac.verificationService.VerifyEmailToken(token)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, map[string]interface{}{
		"user_id": user.ID(),
		"email":   user.Email().String(),
	}, "Email verified successfully")
}

// SendPasswordResetEmail sends a password reset email
func (ac *AuthController) SendPasswordResetEmail(c *fiber.Ctx) error {
	var req struct {
		Email string `json:"email" validate:"required,email"`
	}

	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request format")
	}

	// Send password reset email
	err := ac.verificationService.SendPasswordResetToken(req.Email)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, nil, "Password reset email sent successfully")
}

// ResetPassword resets a user's password using a reset token
func (ac *AuthController) ResetPassword(c *fiber.Ctx) error {
	var req struct {
		Token       string `json:"token" validate:"required"`
		NewPassword string `json:"new_password" validate:"required,min=8"`
	}

	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request format")
	}

	// Verify reset token and get user
	user, err := ac.verificationService.VerifyPasswordResetToken(req.Token)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	// Reset password using auth service
	err = ac.authService.ResetPassword(user.ID(), req.NewPassword)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	// Consume the reset token
	err = ac.verificationService.ConsumePasswordResetToken(req.Token)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, nil, "Password reset successfully")
}

// UploadAvatar handles user avatar upload
func (ac *AuthController) UploadAvatar(c *fiber.Ctx) error {
	// Extract user ID from JWT token
	userID, _, _, ok := middleware.GetUserFromContext(c)
	if !ok {
		return response.Unauthorized(c, "Invalid authentication")
	}

	// Parse multipart form
	file, err := c.FormFile("avatar")
	if err != nil {
		return response.BadRequest(c, "No avatar file provided")
	}

	// Open file
	src, err := file.Open()
	if err != nil {
		return response.BadRequest(c, "Failed to open file")
	}
	defer src.Close()

	// Upload to OSS
	result, err := ac.ossService.UploadAvatar(src, file, userID)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, result, "Avatar uploaded successfully")
}

// UploadCompanyLogo handles company logo upload
func (ac *AuthController) UploadCompanyLogo(c *fiber.Ctx) error {
	// Extract user ID from JWT token (for authorization)
	userID, _, role, ok := middleware.GetUserFromContext(c)
	if !ok {
		return response.Unauthorized(c, "Invalid authentication")
	}

	// Only company users can upload logos
	if role != "company" {
		return response.Forbidden(c, "Only company users can upload logos")
	}

	// Get company ID from form or URL param
	companyIDStr := c.FormValue("company_id")
	if companyIDStr == "" {
		companyIDStr = c.Params("company_id")
	}
	if companyIDStr == "" {
		return response.BadRequest(c, "Company ID is required")
	}

	// Parse multipart form
	file, err := c.FormFile("logo")
	if err != nil {
		return response.BadRequest(c, "No logo file provided")
	}

	// Open file
	src, err := file.Open()
	if err != nil {
		return response.BadRequest(c, "Failed to open file")
	}
	defer src.Close()

	// Convert company ID to int64
	var companyID int64 = userID // For now, use userID as companyID

	// Upload to OSS
	result, err := ac.ossService.UploadLogo(src, file, companyID)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, result, "Company logo uploaded successfully")
}
