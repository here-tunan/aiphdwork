package controller

import (
	"phd-job-platform/internal/application/dto"
	"phd-job-platform/internal/application/service"
	"phd-job-platform/internal/interfaces/http/response"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// ApplicationController handles application-related HTTP requests
type ApplicationController struct {
	applicationService *service.ApplicationService
}

// NewApplicationController creates a new application controller
func NewApplicationController(applicationService *service.ApplicationService) *ApplicationController {
	return &ApplicationController{
		applicationService: applicationService,
	}
}

// CreateApplication creates a new application
// POST /api/v1/applications
func (ac *ApplicationController) CreateApplication(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int64)

	var req dto.CreateApplicationRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Validate request
	if req.JobID <= 0 {
		return response.BadRequest(c, "Invalid job ID")
	}

	result, err := ac.applicationService.CreateApplication(userID, &req)
	if err != nil {
		if err.Error() == "application already exists for this job" {
			return response.BadRequest(c, err.Error())
		}
		if err.Error() == "jobseeker profile not found" || err.Error() == "job not found" {
			return response.NotFound(c, err.Error())
		}
		return response.InternalServerError(c, "Failed to create application")
	}

	return response.Created(c, "Application created successfully", result)
}

// UpdateApplicationStatus updates an application status (for companies)
// PUT /api/v1/companies/applications/:id/status
func (ac *ApplicationController) UpdateApplicationStatus(c *fiber.Ctx) error {
	companyID := c.Locals("company_id").(int64)

	applicationID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return response.BadRequest(c, "Invalid application ID")
	}

	var req dto.UpdateApplicationStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Basic validation
	if req.Status == "" {
		return response.BadRequest(c, "Status is required")
	}

	result, err := ac.applicationService.UpdateApplicationStatus(companyID, applicationID, &req)
	if err != nil {
		if err.Error() == "application not found" || err.Error() == "job not found" {
			return response.NotFound(c, err.Error())
		}
		if err.Error() == "unauthorized: application does not belong to your company" {
			return response.Unauthorized(c, err.Error())
		}
		return response.InternalServerError(c, "Failed to update application status")
	}

	return response.OK(c, "Application status updated successfully", result)
}

// GetApplicationByID gets an application by ID
// GET /api/v1/applications/:id
func (ac *ApplicationController) GetApplicationByID(c *fiber.Ctx) error {
	applicationID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return response.BadRequest(c, "Invalid application ID")
	}

	result, err := ac.applicationService.GetApplicationByID(applicationID)
	if err != nil {
		if err.Error() == "application not found" {
			return response.NotFound(c, err.Error())
		}
		return response.InternalServerError(c, "Failed to get application")
	}

	return response.OK(c, "Application retrieved successfully", result)
}

// ListMyApplications lists applications for the current jobseeker
// GET /api/v1/applications/me
func (ac *ApplicationController) ListMyApplications(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int64)

	// Parse query parameters
	offset, err := strconv.Atoi(c.Query("offset", "0"))
	if err != nil || offset < 0 {
		offset = 0
	}

	limit, err := strconv.Atoi(c.Query("limit", "20"))
	if err != nil || limit <= 0 || limit > 100 {
		limit = 20
	}

	result, err := ac.applicationService.ListApplicationsByJobseeker(userID, offset, limit)
	if err != nil {
		if err.Error() == "jobseeker profile not found" {
			return response.NotFound(c, err.Error())
		}
		return response.InternalServerError(c, "Failed to list applications")
	}

	return response.OK(c, "Applications retrieved successfully", result)
}

// ListCompanyApplications lists applications for the current company
// GET /api/v1/companies/applications
func (ac *ApplicationController) ListCompanyApplications(c *fiber.Ctx) error {
	companyID := c.Locals("company_id").(int64)

	// Parse query parameters
	var req dto.ListApplicationsRequest

	if jobIDStr := c.Query("job_id"); jobIDStr != "" {
		if jobID, err := strconv.ParseInt(jobIDStr, 10, 64); err == nil {
			req.JobID = &jobID
		}
	}

	req.Status = c.Query("status")

	offset, err := strconv.Atoi(c.Query("offset", "0"))
	if err != nil || offset < 0 {
		offset = 0
	}
	req.Offset = offset

	limit, err := strconv.Atoi(c.Query("limit", "20"))
	if err != nil || limit <= 0 || limit > 100 {
		limit = 20
	}
	req.Limit = limit

	result, err := ac.applicationService.ListApplicationsByCompany(companyID, &req)
	if err != nil {
		return response.InternalServerError(c, "Failed to list company applications")
	}

	return response.OK(c, "Company applications retrieved successfully", result)
}

// GetApplicationStats gets application statistics for the current company
// GET /api/v1/companies/applications/stats
func (ac *ApplicationController) GetApplicationStats(c *fiber.Ctx) error {
	companyID := c.Locals("company_id").(int64)

	result, err := ac.applicationService.GetApplicationStats(companyID)
	if err != nil {
		return response.InternalServerError(c, "Failed to get application stats")
	}

	return response.OK(c, "Application stats retrieved successfully", result)
}

// WithdrawApplication allows a jobseeker to withdraw their application
// DELETE /api/v1/applications/:id
func (ac *ApplicationController) WithdrawApplication(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int64)

	applicationID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return response.BadRequest(c, "Invalid application ID")
	}

	result, err := ac.applicationService.WithdrawApplication(userID, applicationID)
	if err != nil {
		if err.Error() == "application not found" || err.Error() == "jobseeker profile not found" {
			return response.NotFound(c, err.Error())
		}
		if err.Error() == "unauthorized: application does not belong to you" {
			return response.Unauthorized(c, err.Error())
		}
		if err.Error() == "only pending or reviewed applications can be withdrawn" {
			return response.BadRequest(c, err.Error())
		}
		return response.InternalServerError(c, "Failed to withdraw application")
	}

	return response.OK(c, "Application withdrawn successfully", result)
}

// GetJobseekerApplicationStats gets application statistics for the current jobseeker
// GET /api/v1/applications/me/stats
func (ac *ApplicationController) GetJobseekerApplicationStats(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int64)

	result, err := ac.applicationService.GetJobseekerApplicationStats(userID)
	if err != nil {
		if err.Error() == "jobseeker profile not found" {
			return response.NotFound(c, err.Error())
		}
		return response.InternalServerError(c, "Failed to get jobseeker application stats")
	}

	return response.OK(c, "Jobseeker application stats retrieved successfully", result)
}
