package repository

import "phd-job-platform/internal/domain/entity"

// ApplicationRepository defines the interface for application data access
type ApplicationRepository interface {
	// Create saves a new application to the repository
	Create(application *entity.Application) error

	// Update updates an existing application in the repository
	Update(application *entity.Application) error

	// GetByID retrieves an application by its ID
	GetByID(id int64) (*entity.Application, error)

	// GetByJobAndJobseeker retrieves an application by job and jobseeker ID
	GetByJobAndJobseeker(jobID, jobseekerID int64) (*entity.Application, error)

	// List retrieves applications with pagination and filters
	List(filter *ApplicationFilter) ([]*entity.Application, int64, error)

	// ListByJobseeker retrieves applications by jobseeker ID
	ListByJobseeker(jobseekerID int64, offset, limit int) ([]*entity.Application, int64, error)

	// ListByCompany retrieves applications for jobs belonging to a company
	ListByCompany(companyID int64, filter *ApplicationFilter) ([]*entity.Application, int64, error)

	// Delete removes an application from the repository
	Delete(id int64) error

	// CountByJobseeker counts applications for a specific jobseeker
	CountByJobseeker(jobseekerID int64) (int64, error)

	// CountByCompany counts applications for a specific company
	CountByCompany(companyID int64) (int64, error)

	// CountByStatus counts applications by status for a company
	CountByStatus(companyID int64, status string) (int64, error)

	// CountByJobseekerAndStatus counts applications by status for a jobseeker
	CountByJobseekerAndStatus(jobseekerID int64, status string) (int64, error)
}

// ApplicationFilter defines the filter criteria for application queries
type ApplicationFilter struct {
	JobID       *int64
	JobseekerID *int64
	CompanyID   *int64
	Status      string
	Offset      int
	Limit       int
}
