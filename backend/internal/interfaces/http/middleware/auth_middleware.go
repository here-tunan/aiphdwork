package middleware

import (
	"phd-job-platform/internal/infrastructure/auth"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// JWTMiddleware creates JWT authentication middleware
func JWTMiddleware(jwtService *auth.JWTService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get Authorization header
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"message": "Authorization header is required",
			})
		}

		// Extract token from "Bearer <token>" format
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"message": "Invalid authorization header format",
			})
		}

		tokenString := tokenParts[1]

		// Validate token
		claims, err := jwtService.ValidateToken(tokenString)
		if err != nil {
			var message string
			switch err {
			case auth.ErrTokenExpired:
				message = "Token has expired"
			case auth.ErrInvalidToken:
				message = "Invalid token"
			default:
				message = "Token validation failed"
			}

			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"message": message,
			})
		}

		// Store user information in context for later use
		c.Locals("user_id", claims.UserID)
		c.Locals("user_email", claims.Email)
		c.Locals("user_role", claims.Role)

		return c.Next()
	}
}

// GetUserFromContext extracts user information from Fiber context
func GetUserFromContext(c *fiber.Ctx) (userID int64, email, role string, ok bool) {
	userIDVal := c.Locals("user_id")
	emailVal := c.Locals("user_email")
	roleVal := c.Locals("user_role")

	if userIDVal == nil || emailVal == nil || roleVal == nil {
		return 0, "", "", false
	}

	userID, ok1 := userIDVal.(int64)
	email, ok2 := emailVal.(string)
	role, ok3 := roleVal.(string)

	if !ok1 || !ok2 || !ok3 {
		return 0, "", "", false
	}

	return userID, email, role, true
}
