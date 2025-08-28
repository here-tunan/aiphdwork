package repository

import "phd-job-platform/internal/domain/entity"

// JobRepository defines the interface for job data access
type JobRepository interface {
	// Create saves a new job to the repository
	Create(job *entity.Job) error

	// Update updates an existing job in the repository
	Update(job *entity.Job) error

	// GetByID retrieves a job by its ID
	GetByID(id int64) (*entity.Job, error)

	// GetByCompanyID retrieves jobs by company ID
	GetByCompanyID(companyID int64) ([]*entity.Job, error)

	// List retrieves jobs with pagination and filters
	List(filter *JobFilter) ([]*entity.Job, int64, error)

	// ListActive retrieves active jobs with pagination and filters
	ListActive(filter *JobFilter) ([]*entity.Job, int64, error)

	// Delete removes a job from the repository
	Delete(id int64) error

	// CountByCompanyID counts jobs for a specific company
	CountByCompanyID(companyID int64) (int64, error)
}

// JobFilter defines the filter criteria for job queries
type JobFilter struct {
	CompanyID *int64
	Type      string
	Level     string
	Remote    *bool
	IsActive  *bool
	Location  string
	Offset    int
	Limit     int
}
