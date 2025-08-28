package middleware

import (
	"phd-job-platform/internal/domain/repository"

	"github.com/gofiber/fiber/v2"
)

// CompanyRoleMiddleware creates middleware that ensures user is a company and sets company_id
func CompanyRoleMiddleware(companyRepo repository.CompanyRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// First ensure user is authenticated
		userID, _, role, ok := GetUserFromContext(c)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"message": "Authentication required",
			})
		}

		// Check if user is a company user
		if role != "company" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"message": "This endpoint is only accessible to company users",
			})
		}

		// Get company information for this user
		company, err := companyRepo.GetByUserID(userID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"message": "Failed to get company information",
			})
		}

		// If company doesn't exist, return 422 (business logic requirement not met)
		if company == nil {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
				"success": false,
				"message": "Company profile required to access this resource",
				"error": fiber.Map{
					"code":    "COMPANY_PROFILE_REQUIRED",
					"message": "Please create your company profile first to access company features",
				},
			})
		}

		// Set company_id in context for controllers to use
		c.Locals("company_id", company.ID())

		return c.Next()
	}
}
