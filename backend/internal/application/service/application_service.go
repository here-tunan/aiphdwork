package service

import (
	"fmt"
	"phd-job-platform/internal/application/dto"
	"phd-job-platform/internal/domain/entity"
	"phd-job-platform/internal/domain/repository"
)

// ApplicationService handles application-related business logic
type ApplicationService struct {
	applicationRepo repository.ApplicationRepository
	jobRepo         repository.JobRepository
	jobseekerRepo   repository.JobseekerRepository
}

// NewApplicationService creates a new application service instance
func NewApplicationService(
	applicationRepo repository.ApplicationRepository,
	jobRepo repository.JobRepository,
	jobseekerRepo repository.JobseekerRepository,
) *ApplicationService {
	return &ApplicationService{
		applicationRepo: applicationRepo,
		jobRepo:         jobRepo,
		jobseekerRepo:   jobseekerRepo,
	}
}

// CreateApplication creates a new application
func (s *ApplicationService) CreateApplication(userID int64, req *dto.CreateApplicationRequest) (*dto.ApplicationResponse, error) {
	// Verify jobseeker exists
	jobseeker, err := s.jobseekerRepo.GetByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get jobseeker: %w", err)
	}
	if jobseeker == nil {
		return nil, fmt.Errorf("jobseeker profile not found")
	}

	// Verify job exists
	job, err := s.jobRepo.GetByID(req.JobID)
	if err != nil {
		return nil, fmt.Errorf("failed to get job: %w", err)
	}
	if job == nil {
		return nil, fmt.Errorf("job not found")
	}

	// Check if application already exists
	existingApp, err := s.applicationRepo.GetByJobAndJobseeker(req.JobID, jobseeker.ID())
	if err != nil {
		return nil, fmt.Errorf("failed to check existing application: %w", err)
	}
	if existingApp != nil {
		return nil, fmt.Errorf("application already exists for this job")
	}

	// Create new application
	application, err := entity.NewApplication(req.JobID, jobseeker.ID(), req.CoverLetter, req.ResumeURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create application entity: %w", err)
	}

	// Save to repository
	err = s.applicationRepo.Create(application)
	if err != nil {
		return nil, fmt.Errorf("failed to save application: %w", err)
	}

	// Return response
	return s.entityToResponse(application), nil
}

// UpdateApplicationStatus updates the status of an application (for companies)
func (s *ApplicationService) UpdateApplicationStatus(companyID int64, applicationID int64, req *dto.UpdateApplicationStatusRequest) (*dto.ApplicationResponse, error) {
	// Get application
	application, err := s.applicationRepo.GetByID(applicationID)
	if err != nil {
		return nil, fmt.Errorf("failed to get application: %w", err)
	}
	if application == nil {
		return nil, fmt.Errorf("application not found")
	}

	// Verify company owns the job
	job, err := s.jobRepo.GetByID(application.JobID())
	if err != nil {
		return nil, fmt.Errorf("failed to get job: %w", err)
	}
	if job == nil {
		return nil, fmt.Errorf("job not found")
	}
	if job.CompanyID() != companyID {
		return nil, fmt.Errorf("unauthorized: application does not belong to your company")
	}

	// Update status
	err = application.UpdateStatus(req.Status)
	if err != nil {
		return nil, fmt.Errorf("failed to update status: %w", err)
	}

	// Update notes if provided
	if req.Notes != "" {
		application.UpdateNotes(req.Notes)
	}

	// Save to repository
	err = s.applicationRepo.Update(application)
	if err != nil {
		return nil, fmt.Errorf("failed to update application: %w", err)
	}

	return s.entityToResponse(application), nil
}

// GetApplicationByID gets an application by ID
func (s *ApplicationService) GetApplicationByID(applicationID int64) (*dto.ApplicationResponse, error) {
	application, err := s.applicationRepo.GetByID(applicationID)
	if err != nil {
		return nil, fmt.Errorf("failed to get application: %w", err)
	}
	if application == nil {
		return nil, fmt.Errorf("application not found")
	}

	return s.entityToResponse(application), nil
}

// ListApplicationsByJobseeker lists applications for a jobseeker
func (s *ApplicationService) ListApplicationsByJobseeker(userID int64, offset, limit int) (*dto.ListApplicationsResponse, error) {
	// Get jobseeker
	jobseeker, err := s.jobseekerRepo.GetByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get jobseeker: %w", err)
	}
	if jobseeker == nil {
		return nil, fmt.Errorf("jobseeker profile not found")
	}

	// Get applications
	applications, total, err := s.applicationRepo.ListByJobseeker(jobseeker.ID(), offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list applications: %w", err)
	}

	// Convert to response
	var appResponses []dto.ApplicationResponse
	for _, app := range applications {
		appResponses = append(appResponses, *s.entityToResponse(app))
	}

	return &dto.ListApplicationsResponse{
		Applications: appResponses,
		Total:        total,
		Offset:       offset,
		Limit:        limit,
	}, nil
}

// ListApplicationsByCompany lists applications for a company
func (s *ApplicationService) ListApplicationsByCompany(companyID int64, req *dto.ListApplicationsRequest) (*dto.ListApplicationsResponse, error) {
	// Convert DTO to repository filter
	filter := &repository.ApplicationFilter{
		JobID:  req.JobID,
		Status: req.Status,
		Offset: req.Offset,
		Limit:  req.Limit,
	}

	// Get applications
	applications, total, err := s.applicationRepo.ListByCompany(companyID, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to list company applications: %w", err)
	}

	// Convert to response
	var appResponses []dto.ApplicationResponse
	for _, app := range applications {
		appResponses = append(appResponses, *s.entityToResponse(app))
	}

	return &dto.ListApplicationsResponse{
		Applications: appResponses,
		Total:        total,
		Offset:       req.Offset,
		Limit:        req.Limit,
	}, nil
}

// GetApplicationStats gets application statistics for a company
func (s *ApplicationService) GetApplicationStats(companyID int64) (*dto.ApplicationStatsResponse, error) {
	// Get total applications
	total, err := s.applicationRepo.CountByCompany(companyID)
	if err != nil {
		return nil, fmt.Errorf("failed to count total applications: %w", err)
	}

	// Get applications by status
	pending, err := s.applicationRepo.CountByStatus(companyID, entity.ApplicationStatusPending)
	if err != nil {
		return nil, fmt.Errorf("failed to count pending applications: %w", err)
	}

	reviewed, err := s.applicationRepo.CountByStatus(companyID, entity.ApplicationStatusReviewed)
	if err != nil {
		return nil, fmt.Errorf("failed to count reviewed applications: %w", err)
	}

	rejected, err := s.applicationRepo.CountByStatus(companyID, entity.ApplicationStatusRejected)
	if err != nil {
		return nil, fmt.Errorf("failed to count rejected applications: %w", err)
	}

	accepted, err := s.applicationRepo.CountByStatus(companyID, entity.ApplicationStatusAccepted)
	if err != nil {
		return nil, fmt.Errorf("failed to count accepted applications: %w", err)
	}

	return &dto.ApplicationStatsResponse{
		TotalApplications:    total,
		PendingApplications:  pending,
		ReviewedApplications: reviewed,
		RejectedApplications: rejected,
		AcceptedApplications: accepted,
	}, nil
}

// GetJobseekerApplicationStats gets application statistics for a jobseeker
func (s *ApplicationService) GetJobseekerApplicationStats(userID int64) (*dto.ApplicationStatsResponse, error) {
	// Get jobseeker
	jobseeker, err := s.jobseekerRepo.GetByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get jobseeker: %w", err)
	}
	if jobseeker == nil {
		return nil, fmt.Errorf("jobseeker profile not found")
	}

	// Get total applications
	total, err := s.applicationRepo.CountByJobseeker(jobseeker.ID())
	if err != nil {
		return nil, fmt.Errorf("failed to count total applications: %w", err)
	}

	// Get applications by status
	pending, err := s.applicationRepo.CountByJobseekerAndStatus(jobseeker.ID(), entity.ApplicationStatusPending)
	if err != nil {
		return nil, fmt.Errorf("failed to count pending applications: %w", err)
	}

	reviewed, err := s.applicationRepo.CountByJobseekerAndStatus(jobseeker.ID(), entity.ApplicationStatusReviewed)
	if err != nil {
		return nil, fmt.Errorf("failed to count reviewed applications: %w", err)
	}

	rejected, err := s.applicationRepo.CountByJobseekerAndStatus(jobseeker.ID(), entity.ApplicationStatusRejected)
	if err != nil {
		return nil, fmt.Errorf("failed to count rejected applications: %w", err)
	}

	accepted, err := s.applicationRepo.CountByJobseekerAndStatus(jobseeker.ID(), entity.ApplicationStatusAccepted)
	if err != nil {
		return nil, fmt.Errorf("failed to count accepted applications: %w", err)
	}

	return &dto.ApplicationStatsResponse{
		TotalApplications:    total,
		PendingApplications:  pending,
		ReviewedApplications: reviewed,
		RejectedApplications: rejected,
		AcceptedApplications: accepted,
	}, nil
}

// WithdrawApplication allows a jobseeker to withdraw their application
func (s *ApplicationService) WithdrawApplication(userID int64, applicationID int64) (*dto.ApplicationResponse, error) {
	// Get jobseeker
	jobseeker, err := s.jobseekerRepo.GetByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get jobseeker: %w", err)
	}
	if jobseeker == nil {
		return nil, fmt.Errorf("jobseeker profile not found")
	}

	// Get application
	application, err := s.applicationRepo.GetByID(applicationID)
	if err != nil {
		return nil, fmt.Errorf("failed to get application: %w", err)
	}
	if application == nil {
		return nil, fmt.Errorf("application not found")
	}

	// Verify ownership
	if application.JobseekerID() != jobseeker.ID() {
		return nil, fmt.Errorf("unauthorized: application does not belong to you")
	}

	// Withdraw application
	err = application.Withdraw()
	if err != nil {
		return nil, fmt.Errorf("failed to withdraw application: %w", err)
	}

	// Save to repository
	err = s.applicationRepo.Update(application)
	if err != nil {
		return nil, fmt.Errorf("failed to update application: %w", err)
	}

	return s.entityToResponse(application), nil
}

// entityToResponse converts an application entity to response DTO
func (s *ApplicationService) entityToResponse(app *entity.Application) *dto.ApplicationResponse {
	return &dto.ApplicationResponse{
		ID:          app.ID(),
		JobID:       app.JobID(),
		JobseekerID: app.JobseekerID(),
		Status:      app.Status(),
		CoverLetter: app.CoverLetter(),
		ResumeURL:   app.ResumeURL(),
		Notes:       app.Notes(),
		AppliedAt:   app.AppliedAt(),
		UpdatedAt:   app.UpdatedAt(),
	}
}
