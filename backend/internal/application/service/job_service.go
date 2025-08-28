package service

import (
	"fmt"

	"phd-job-platform/internal/application/dto"
	"phd-job-platform/internal/domain/entity"
	"phd-job-platform/internal/domain/repository"
)

// JobService handles job-related business logic
type JobService struct {
	jobRepo     repository.JobRepository
	companyRepo repository.CompanyRepository
}

// NewJobService creates a new job service instance
func NewJobService(jobRepo repository.JobRepository, companyRepo repository.CompanyRepository) *JobService {
	return &JobService{
		jobRepo:     jobRepo,
		companyRepo: companyRepo,
	}
}

// CreateJob creates a new job posting
func (s *JobService) CreateJob(userID int64, req *dto.CreateJobRequest) (*dto.JobResponse, error) {
	// Get company by user ID
	company, err := s.companyRepo.GetByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("company not found: %w", err)
	}

	if company == nil {
		return nil, fmt.Errorf("no company profile found for user")
	}

	// Create new job
	job, err := entity.NewJob(
		company.ID(),
		req.Title,
		req.Description,
		req.Requirements,
		req.Type,
		req.Level,
		req.SalaryMin,
		req.SalaryMax,
		req.Location,
		req.Remote,
		req.Tags,
		req.ExpiresAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create job: %w", err)
	}

	// Save to database
	if err := s.jobRepo.Create(job); err != nil {
		return nil, fmt.Errorf("failed to save job: %w", err)
	}

	return s.jobToResponse(job), nil
}

// GetJobByID retrieves job by ID
func (s *JobService) GetJobByID(jobID int64) (*dto.JobResponse, error) {
	job, err := s.jobRepo.GetByID(jobID)
	if err != nil {
		return nil, fmt.Errorf("job not found: %w", err)
	}

	if job == nil {
		return nil, fmt.Errorf("job not found")
	}

	return s.jobToResponse(job), nil
}

// GetJobWithCompanyByID retrieves job with company information by ID
func (s *JobService) GetJobWithCompanyByID(jobID int64) (*dto.JobWithCompanyResponse, error) {
	job, err := s.jobRepo.GetByID(jobID)
	if err != nil {
		return nil, fmt.Errorf("job not found: %w", err)
	}

	if job == nil {
		return nil, fmt.Errorf("job not found")
	}

	company, err := s.companyRepo.GetByID(job.CompanyID())
	if err != nil {
		return nil, fmt.Errorf("company not found: %w", err)
	}

	return &dto.JobWithCompanyResponse{
		JobResponse: *s.jobToResponse(job),
		Company:     s.companyToResponse(company),
	}, nil
}

// UpdateJob updates job information
func (s *JobService) UpdateJob(userID int64, jobID int64, req *dto.UpdateJobRequest) (*dto.JobResponse, error) {
	// Get job by ID
	job, err := s.jobRepo.GetByID(jobID)
	if err != nil {
		return nil, fmt.Errorf("job not found: %w", err)
	}

	if job == nil {
		return nil, fmt.Errorf("job not found")
	}

	// Check if user owns the company that owns this job
	company, err := s.companyRepo.GetByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("company not found: %w", err)
	}

	if company == nil || company.ID() != job.CompanyID() {
		return nil, fmt.Errorf("unauthorized: job does not belong to user's company")
	}

	// Update job information
	if req.Title != "" {
		if err := job.UpdateTitle(req.Title); err != nil {
			return nil, fmt.Errorf("failed to update title: %w", err)
		}
	}

	if req.Description != "" {
		if err := job.UpdateDescription(req.Description); err != nil {
			return nil, fmt.Errorf("failed to update description: %w", err)
		}
	}

	if req.Requirements != "" {
		if err := job.UpdateRequirements(req.Requirements); err != nil {
			return nil, fmt.Errorf("failed to update requirements: %w", err)
		}
	}

	if req.Type != "" {
		if err := job.UpdateType(req.Type); err != nil {
			return nil, fmt.Errorf("failed to update type: %w", err)
		}
	}

	if req.Level != "" {
		if err := job.UpdateLevel(req.Level); err != nil {
			return nil, fmt.Errorf("failed to update level: %w", err)
		}
	}

	if req.SalaryMin != nil || req.SalaryMax != nil {
		salaryMin := req.SalaryMin
		salaryMax := req.SalaryMax
		// Preserve existing values if not provided
		if salaryMin == nil {
			salaryMin = job.SalaryMin()
		}
		if salaryMax == nil {
			salaryMax = job.SalaryMax()
		}
		if err := job.UpdateSalary(salaryMin, salaryMax); err != nil {
			return nil, fmt.Errorf("failed to update salary: %w", err)
		}
	}

	if req.Location != "" {
		if err := job.UpdateLocation(req.Location); err != nil {
			return nil, fmt.Errorf("failed to update location: %w", err)
		}
	}

	if req.Remote != nil {
		job.UpdateRemote(*req.Remote)
	}

	if req.Tags != nil {
		job.UpdateTags(req.Tags)
	}

	if req.ExpiresAt != nil {
		if err := job.UpdateExpiresAt(req.ExpiresAt); err != nil {
			return nil, fmt.Errorf("failed to update expiration date: %w", err)
		}
	}

	if req.IsActive != nil {
		if *req.IsActive {
			job.Activate()
		} else {
			job.Deactivate()
		}
	}

	// Save to database
	if err := s.jobRepo.Update(job); err != nil {
		return nil, fmt.Errorf("failed to update job: %w", err)
	}

	return s.jobToResponse(job), nil
}

// ListJobsByCompany retrieves jobs for a specific company
func (s *JobService) ListJobsByCompany(userID int64, req *dto.ListJobsRequest) (*dto.ListJobsResponse, error) {
	// Get company by user ID
	company, err := s.companyRepo.GetByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("company not found: %w", err)
	}

	if company == nil {
		return nil, fmt.Errorf("no company profile found for user")
	}

	// Set company filter
	companyID := company.ID()
	req.CompanyID = &companyID

	return s.ListJobs(req)
}

// ListJobs retrieves jobs with pagination and filters
func (s *JobService) ListJobs(req *dto.ListJobsRequest) (*dto.ListJobsResponse, error) {
	filter := &repository.JobFilter{
		CompanyID: req.CompanyID,
		Type:      req.Type,
		Level:     req.Level,
		Remote:    req.Remote,
		IsActive:  req.IsActive,
		Offset:    req.Offset,
		Limit:     req.Limit,
	}

	jobs, total, err := s.jobRepo.List(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to list jobs: %w", err)
	}

	var jobList []dto.JobResponse
	for _, job := range jobs {
		jobList = append(jobList, *s.jobToResponse(job))
	}

	return &dto.ListJobsResponse{
		Jobs:   jobList,
		Total:  total,
		Offset: req.Offset,
		Limit:  req.Limit,
	}, nil
}

// ListActiveJobs retrieves active jobs with pagination and filters
func (s *JobService) ListActiveJobs(req *dto.ListJobsRequest) (*dto.ListJobsWithCompanyResponse, error) {
	filter := &repository.JobFilter{
		CompanyID: req.CompanyID,
		Type:      req.Type,
		Level:     req.Level,
		Remote:    req.Remote,
		Offset:    req.Offset,
		Limit:     req.Limit,
	}

	jobs, total, err := s.jobRepo.ListActive(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to list active jobs: %w", err)
	}

	var jobList []dto.JobWithCompanyResponse
	for _, job := range jobs {
		company, err := s.companyRepo.GetByID(job.CompanyID())
		if err != nil {
			return nil, fmt.Errorf("company not found: %w", err)
		}

		jobList = append(jobList, dto.JobWithCompanyResponse{
			JobResponse: *s.jobToResponse(job),
			Company:     s.companyToResponse(company),
		})
	}

	return &dto.ListJobsWithCompanyResponse{
		Jobs:   jobList,
		Total:  total,
		Offset: req.Offset,
		Limit:  req.Limit,
	}, nil
}

// DeleteJob deletes a job posting
func (s *JobService) DeleteJob(userID int64, jobID int64) error {
	// Get job by ID
	job, err := s.jobRepo.GetByID(jobID)
	if err != nil {
		return fmt.Errorf("job not found: %w", err)
	}

	if job == nil {
		return fmt.Errorf("job not found")
	}

	// Check if user owns the company that owns this job
	company, err := s.companyRepo.GetByUserID(userID)
	if err != nil {
		return fmt.Errorf("company not found: %w", err)
	}

	if company == nil || company.ID() != job.CompanyID() {
		return fmt.Errorf("unauthorized: job does not belong to user's company")
	}

	// Delete from database
	if err := s.jobRepo.Delete(jobID); err != nil {
		return fmt.Errorf("failed to delete job: %w", err)
	}

	return nil
}

// GetJobStats retrieves job statistics for a company
func (s *JobService) GetJobStats(userID int64) (map[string]interface{}, error) {
	// Get company by user ID
	company, err := s.companyRepo.GetByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("company not found: %w", err)
	}

	if company == nil {
		return nil, fmt.Errorf("no company profile found for user")
	}

	// Get total job count
	totalJobs, err := s.jobRepo.CountByCompanyID(company.ID())
	if err != nil {
		return nil, fmt.Errorf("failed to count jobs: %w", err)
	}

	// Get active job count
	companyID := company.ID()
	activeFilter := &repository.JobFilter{
		CompanyID: &companyID,
		IsActive:  &[]bool{true}[0],
		Limit:     1, // We only need the count
	}
	_, activeJobCount, err := s.jobRepo.ListActive(activeFilter)
	if err != nil {
		return nil, fmt.Errorf("failed to count active jobs: %w", err)
	}

	return map[string]interface{}{
		"total_jobs":  totalJobs,
		"active_jobs": activeJobCount,
		"company_id":  company.ID(),
	}, nil
}

// jobToResponse converts a job entity to response DTO
func (s *JobService) jobToResponse(job *entity.Job) *dto.JobResponse {
	return &dto.JobResponse{
		ID:           job.ID(),
		CompanyID:    job.CompanyID(),
		Title:        job.Title(),
		Description:  job.Description(),
		Requirements: job.Requirements(),
		Type:         job.Type(),
		Level:        job.Level(),
		SalaryMin:    job.SalaryMin(),
		SalaryMax:    job.SalaryMax(),
		Location:     job.Location(),
		Remote:       job.Remote(),
		Tags:         job.Tags(),
		IsActive:     job.IsActive(),
		ExpiresAt:    job.ExpiresAt(),
		CreatedAt:    job.CreatedAt(),
		UpdatedAt:    job.UpdatedAt(),
	}
}

// companyToResponse converts a company entity to response DTO
func (s *JobService) companyToResponse(company *entity.Company) dto.CompanyResponse {
	return dto.CompanyResponse{
		ID:            company.ID(),
		UserID:        company.UserID(),
		Name:          company.Name(),
		Description:   company.Description(),
		ContactPerson: company.ContactPerson(),
		ContactPhone:  company.ContactPhone(),
		CreatedAt:     company.CreatedAt(),
		UpdatedAt:     company.UpdatedAt(),
	}
}
