package controller

import (
	"strconv"

	"phd-job-platform/internal/application/dto"
	"phd-job-platform/internal/application/service"

	"github.com/gofiber/fiber/v2"
)

// CompanyController handles company-related HTTP requests
type CompanyController struct {
	companyService *service.CompanyService
}

// NewCompanyController creates a new company controller instance
func NewCompanyController(companyService *service.CompanyService) *CompanyController {
	return &CompanyController{
		companyService: companyService,
	}
}

// CreateCompany handles POST /api/v1/companies
func (c *CompanyController) CreateCompany(ctx *fiber.Ctx) error {
	var req dto.CreateCompanyRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	// Get user ID from context (set by auth middleware)
	userID, ok := ctx.Locals("user_id").(int64)
	if !ok {
		return ctx.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "Unauthorized",
		})
	}

	req.UserID = userID

	company, err := c.companyService.CreateCompany(&req)
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return ctx.Status(201).JSON(fiber.Map{
		"success": true,
		"data":    company,
	})
}

// GetMyCompany handles GET /api/v1/companies/me
func (c *CompanyController) GetMyCompany(ctx *fiber.Ctx) error {
	// Get user ID from context (set by auth middleware)
	userID, ok := ctx.Locals("user_id").(int64)
	if !ok {
		return ctx.Status(401).JSON(fiber.Map{
			"success": false,
			"message": "Unauthorized",
			"error": fiber.Map{
				"code":    "UNAUTHORIZED",
				"message": "User ID not found in context",
			},
		})
	}

	company, err := c.companyService.GetCompanyByUserID(userID)
	if err != nil {
		// Check if it's a "not found" error - return 200 with null data instead of 404
		if err.Error() == "no company profile found for user" {
			return ctx.JSON(fiber.Map{
				"success": true,
				"message": "Company profile not found. Please create your company profile first.",
				"data":    nil,
				"error": fiber.Map{
					"code":    "COMPANY_PROFILE_NOT_FOUND",
					"message": "Company profile not found",
				},
			})
		}

		return ctx.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Failed to get company information",
			"error": fiber.Map{
				"code":    "INTERNAL_SERVER_ERROR",
				"message": err.Error(),
			},
		})
	}

	return ctx.JSON(fiber.Map{
		"success": true,
		"message": "Company information retrieved successfully",
		"data":    company,
	})
}

// GetCompany handles GET /api/v1/companies/:id
func (c *CompanyController) GetCompany(ctx *fiber.Ctx) error {
	companyID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid company ID",
		})
	}

	company, err := c.companyService.GetCompanyByID(companyID)
	if err != nil {
		return ctx.Status(404).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return ctx.JSON(fiber.Map{
		"success": true,
		"data":    company,
	})
}

// UpdateCompany handles PUT /api/v1/companies/me
func (c *CompanyController) UpdateCompany(ctx *fiber.Ctx) error {
	var req dto.UpdateCompanyRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	// Get user ID from context (set by auth middleware)
	userID, ok := ctx.Locals("user_id").(int64)
	if !ok {
		return ctx.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "Unauthorized",
		})
	}

	company, err := c.companyService.UpdateCompany(userID, &req)
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return ctx.JSON(fiber.Map{
		"success": true,
		"data":    company,
	})
}

// ListCompanies handles GET /api/v1/companies
func (c *CompanyController) ListCompanies(ctx *fiber.Ctx) error {
	var req dto.ListCompaniesRequest

	// Parse query parameters
	if offset := ctx.Query("offset"); offset != "" {
		if val, err := strconv.Atoi(offset); err == nil {
			req.Offset = val
		}
	}

	if limit := ctx.Query("limit"); limit != "" {
		if val, err := strconv.Atoi(limit); err == nil && val > 0 && val <= 100 {
			req.Limit = val
		}
	}

	// Set default values
	if req.Limit == 0 {
		req.Limit = 20
	}

	companies, err := c.companyService.ListCompanies(&req)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return ctx.JSON(fiber.Map{
		"success": true,
		"data":    companies,
	})
}
