package controller

import (
	"strconv"

	"phd-job-platform/internal/application/dto"
	"phd-job-platform/internal/application/service"

	"github.com/gofiber/fiber/v2"
)

// JobController handles job-related HTTP requests
type JobController struct {
	jobService *service.JobService
}

// NewJobController creates a new job controller instance
func NewJobController(jobService *service.JobService) *JobController {
	return &JobController{
		jobService: jobService,
	}
}

// CreateJob handles POST /api/v1/jobs
func (c *JobController) CreateJob(ctx *fiber.Ctx) error {
	var req dto.CreateJobRequest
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

	job, err := c.jobService.CreateJob(userID, &req)
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return ctx.Status(201).JSON(fiber.Map{
		"success": true,
		"data":    job,
	})
}

// GetJob handles GET /api/v1/jobs/:id
func (c *JobController) GetJob(ctx *fiber.Ctx) error {
	jobID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid job ID",
		})
	}

	// Check if detailed view is requested (includes company info)
	detailed := ctx.Query("detailed") == "true"

	if detailed {
		job, err := c.jobService.GetJobWithCompanyByID(jobID)
		if err != nil {
			return ctx.Status(404).JSON(fiber.Map{
				"success": false,
				"error":   err.Error(),
			})
		}

		return ctx.JSON(fiber.Map{
			"success": true,
			"data":    job,
		})
	}

	job, err := c.jobService.GetJobByID(jobID)
	if err != nil {
		return ctx.Status(404).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return ctx.JSON(fiber.Map{
		"success": true,
		"data":    job,
	})
}

// UpdateJob handles PUT /api/v1/jobs/:id
func (c *JobController) UpdateJob(ctx *fiber.Ctx) error {
	jobID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid job ID",
		})
	}

	var req dto.UpdateJobRequest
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

	job, err := c.jobService.UpdateJob(userID, jobID, &req)
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return ctx.JSON(fiber.Map{
		"success": true,
		"data":    job,
	})
}

// DeleteJob handles DELETE /api/v1/jobs/:id
func (c *JobController) DeleteJob(ctx *fiber.Ctx) error {
	jobID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid job ID",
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

	err = c.jobService.DeleteJob(userID, jobID)
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return ctx.JSON(fiber.Map{
		"success": true,
		"message": "Job deleted successfully",
	})
}

// ListJobs handles GET /api/v1/jobs
func (c *JobController) ListJobs(ctx *fiber.Ctx) error {
	var req dto.ListJobsRequest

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

	if companyID := ctx.Query("company_id"); companyID != "" {
		if val, err := strconv.ParseInt(companyID, 10, 64); err == nil {
			req.CompanyID = &val
		}
	}

	if jobType := ctx.Query("type"); jobType != "" {
		req.Type = jobType
	}

	if level := ctx.Query("level"); level != "" {
		req.Level = level
	}

	if remote := ctx.Query("remote"); remote != "" {
		if val, err := strconv.ParseBool(remote); err == nil {
			req.Remote = &val
		}
	}

	if isActive := ctx.Query("is_active"); isActive != "" {
		if val, err := strconv.ParseBool(isActive); err == nil {
			req.IsActive = &val
		}
	}

	// Set default values
	if req.Limit == 0 {
		req.Limit = 20
	}

	// Check if public view is requested (active jobs with company info)
	public := ctx.Query("public") == "true"

	if public {
		// Force active jobs only for public view
		isActive := true
		req.IsActive = &isActive

		jobs, err := c.jobService.ListActiveJobs(&req)
		if err != nil {
			return ctx.Status(500).JSON(fiber.Map{
				"success": false,
				"error":   err.Error(),
			})
		}

		return ctx.JSON(fiber.Map{
			"success": true,
			"data":    jobs,
		})
	}

	jobs, err := c.jobService.ListJobs(&req)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return ctx.JSON(fiber.Map{
		"success": true,
		"data":    jobs,
	})
}

// ListMyJobs handles GET /api/v1/jobs/me
func (c *JobController) ListMyJobs(ctx *fiber.Ctx) error {
	var req dto.ListJobsRequest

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

	if jobType := ctx.Query("type"); jobType != "" {
		req.Type = jobType
	}

	if level := ctx.Query("level"); level != "" {
		req.Level = level
	}

	if remote := ctx.Query("remote"); remote != "" {
		if val, err := strconv.ParseBool(remote); err == nil {
			req.Remote = &val
		}
	}

	if isActive := ctx.Query("is_active"); isActive != "" {
		if val, err := strconv.ParseBool(isActive); err == nil {
			req.IsActive = &val
		}
	}

	// Set default values
	if req.Limit == 0 {
		req.Limit = 20
	}

	// Get user ID from context (set by auth middleware)
	userID, ok := ctx.Locals("user_id").(int64)
	if !ok {
		return ctx.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "Unauthorized",
		})
	}

	jobs, err := c.jobService.ListJobsByCompany(userID, &req)
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return ctx.JSON(fiber.Map{
		"success": true,
		"data":    jobs,
	})
}

// GetJobStats handles GET /api/v1/jobs/stats
func (c *JobController) GetJobStats(ctx *fiber.Ctx) error {
	// Get user ID from context (set by auth middleware)
	userID, ok := ctx.Locals("user_id").(int64)
	if !ok {
		return ctx.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "Unauthorized",
		})
	}

	stats, err := c.jobService.GetJobStats(userID)
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return ctx.JSON(fiber.Map{
		"success": true,
		"data":    stats,
	})
}
