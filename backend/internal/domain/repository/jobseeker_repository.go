package repository

import "phd-job-platform/internal/domain/entity"

// JobseekerRepository defines the interface for jobseeker data access
type JobseekerRepository interface {
	// Create saves a new jobseeker to the repository
	Create(jobseeker *entity.Jobseeker) error

	// Update updates an existing jobseeker in the repository
	Update(jobseeker *entity.Jobseeker) error

	// GetByID retrieves a jobseeker by its ID
	GetByID(id int64) (*entity.Jobseeker, error)

	// GetByUserID retrieves a jobseeker by user ID
	GetByUserID(userID int64) (*entity.Jobseeker, error)

	// Delete removes a jobseeker from the repository
	Delete(id int64) error

	// List retrieves jobseekers with pagination
	List(offset, limit int) ([]*entity.Jobseeker, int64, error)

	// Count counts total number of jobseekers
	Count() (int64, error)
}
