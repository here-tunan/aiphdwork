package controller

import (
	"phd-job-platform/internal/application/dto"
	"phd-job-platform/internal/application/service"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// JobseekerController handles HTTP requests for jobseeker management
type JobseekerController struct {
	jobseekerService *service.JobseekerService
}

// NewJobseekerController creates a new JobseekerController
func NewJobseekerController(jobseekerService *service.JobseekerService) *JobseekerController {
	return &JobseekerController{
		jobseekerService: jobseekerService,
	}
}

// CreateJobseeker handles POST /jobseekers
func (ctrl *JobseekerController) CreateJobseeker(c *fiber.Ctx) error {
	// Get user from JWT middleware
	userID, ok := c.Locals("user_id").(int64)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "User not authenticated",
		})
	}

	// Parse request body
	var req dto.CreateJobseekerRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
			"error":   err.Error(),
		})
	}

	// Create jobseeker
	jobseeker, err := ctrl.jobseekerService.CreateJobseeker(userID, &req)
	if err != nil {
		status := fiber.StatusInternalServerError
		if err.Error() == "jobseeker profile already exists" {
			status = fiber.StatusConflict
		} else if err.Error() == "user is not a jobseeker" {
			status = fiber.StatusForbidden
		}

		return c.Status(status).JSON(fiber.Map{
			"success": false,
			"message": "Failed to create jobseeker profile",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    jobseeker,
		"message": "Jobseeker profile created successfully",
	})
}

// GetMyJobseeker handles GET /jobseekers/me
func (ctrl *JobseekerController) GetMyJobseeker(c *fiber.Ctx) error {
	// Get user from JWT middleware
	userID, ok := c.Locals("user_id").(int64)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "User not authenticated",
		})
	}

	// Get jobseeker profile
	jobseeker, err := ctrl.jobseekerService.GetJobseekerByUserID(userID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Jobseeker profile not found",
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    jobseeker,
	})
}

// GetJobseeker handles GET /jobseekers/:id
func (ctrl *JobseekerController) GetJobseeker(c *fiber.Ctx) error {
	// Parse jobseeker ID
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid jobseeker ID",
			"error":   "ID must be a number",
		})
	}

	// Get jobseeker
	jobseeker, err := ctrl.jobseekerService.GetJobseekerByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Jobseeker not found",
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    jobseeker,
	})
}

// UpdateJobseeker handles PUT /jobseekers/me
func (ctrl *JobseekerController) UpdateJobseeker(c *fiber.Ctx) error {
	// Get user from JWT middleware
	userID, ok := c.Locals("user_id").(int64)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "User not authenticated",
		})
	}

	// Parse request body
	var req dto.UpdateJobseekerRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
			"error":   err.Error(),
		})
	}

	// Update jobseeker
	jobseeker, err := ctrl.jobseekerService.UpdateJobseeker(userID, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to update jobseeker profile",
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    jobseeker,
		"message": "Jobseeker profile updated successfully",
	})
}

// DeleteJobseeker handles DELETE /jobseekers/me
func (ctrl *JobseekerController) DeleteJobseeker(c *fiber.Ctx) error {
	// Get user from JWT middleware
	userID, ok := c.Locals("user_id").(int64)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "User not authenticated",
		})
	}

	// Delete jobseeker
	if err := ctrl.jobseekerService.DeleteJobseeker(userID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to delete jobseeker profile",
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Jobseeker profile deleted successfully",
	})
}

// ListJobseekers handles GET /jobseekers
func (ctrl *JobseekerController) ListJobseekers(c *fiber.Ctx) error {
	// Parse query parameters
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))

	// List jobseekers
	response, err := ctrl.jobseekerService.ListJobseekers(offset, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to retrieve jobseekers",
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    response,
	})
}
