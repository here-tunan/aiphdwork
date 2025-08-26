package controller

import (
	"errors"
	
	"phd-job-platform/internal/application/dto"
	"phd-job-platform/internal/application/service"
	"phd-job-platform/internal/infrastructure/auth"
	"phd-job-platform/internal/interfaces/http/response"

	"github.com/gofiber/fiber/v2"
)

// AuthController handles authentication HTTP requests
type AuthController struct {
	authService *service.AuthService
}

// NewAuthController creates a new authentication controller
func NewAuthController(authService *service.AuthService) *AuthController {
	return &AuthController{
		authService: authService,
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
	userID, _, _, ok := auth.GetUserFromContext(c)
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