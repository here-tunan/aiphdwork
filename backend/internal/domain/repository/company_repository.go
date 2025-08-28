package repository

import "phd-job-platform/internal/domain/entity"

// CompanyRepository defines the interface for company data access
type CompanyRepository interface {
	// Create saves a new company to the repository
	Create(company *entity.Company) error

	// Update updates an existing company in the repository
	Update(company *entity.Company) error

	// GetByID retrieves a company by its ID
	GetByID(id int64) (*entity.Company, error)

	// GetByUserID retrieves a company by user ID
	GetByUserID(userID int64) (*entity.Company, error)

	// List retrieves companies with pagination
	List(offset, limit int) ([]*entity.Company, int64, error)

	// Delete removes a company from the repository
	Delete(id int64) error
}
