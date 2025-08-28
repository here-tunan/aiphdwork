package repository

import (
	"phd-job-platform/internal/domain/entity"
	"phd-job-platform/internal/domain/repository"
	"phd-job-platform/internal/infrastructure/database/model"

	"xorm.io/xorm"
)

// companyRepositoryImpl implements the CompanyRepository interface
type companyRepositoryImpl struct {
	engine *xorm.Engine
}

// NewCompanyRepository creates a new company repository implementation
func NewCompanyRepository(engine *xorm.Engine) repository.CompanyRepository {
	return &companyRepositoryImpl{
		engine: engine,
	}
}

// Create saves a new company to the database
func (r *companyRepositoryImpl) Create(company *entity.Company) error {
	companyModel := &model.Company{
		UserID:        company.UserID(),
		Name:          company.Name(),
		Description:   company.Description(),
		ContactPerson: company.ContactPerson(),
		ContactPhone:  company.ContactPhone(),
		CreatedAt:     company.CreatedAt(),
		UpdatedAt:     company.UpdatedAt(),
	}

	_, err := r.engine.Insert(companyModel)
	if err != nil {
		return err
	}

	// Update the entity with the generated ID
	company.SetID(companyModel.ID)
	return nil
}

// Update updates an existing company in the database
func (r *companyRepositoryImpl) Update(company *entity.Company) error {
	companyModel := &model.Company{
		ID:            company.ID(),
		UserID:        company.UserID(),
		Name:          company.Name(),
		Description:   company.Description(),
		ContactPerson: company.ContactPerson(),
		ContactPhone:  company.ContactPhone(),
		CreatedAt:     company.CreatedAt(),
		UpdatedAt:     company.UpdatedAt(),
	}

	_, err := r.engine.ID(company.ID()).Update(companyModel)
	return err
}

// GetByID retrieves a company by its ID
func (r *companyRepositoryImpl) GetByID(id int64) (*entity.Company, error) {
	var companyModel model.Company
	has, err := r.engine.ID(id).Get(&companyModel)
	if err != nil {
		return nil, err
	}

	if !has {
		return nil, nil
	}

	return entity.NewCompanyWithID(
		companyModel.ID,
		companyModel.UserID,
		companyModel.Name,
		companyModel.Description,
		companyModel.ContactPerson,
		companyModel.ContactPhone,
		companyModel.CreatedAt,
		companyModel.UpdatedAt,
	), nil
}

// GetByUserID retrieves a company by user ID
func (r *companyRepositoryImpl) GetByUserID(userID int64) (*entity.Company, error) {
	var companyModel model.Company
	has, err := r.engine.Where("user_id = ?", userID).Get(&companyModel)
	if err != nil {
		return nil, err
	}

	if !has {
		return nil, nil
	}

	return entity.NewCompanyWithID(
		companyModel.ID,
		companyModel.UserID,
		companyModel.Name,
		companyModel.Description,
		companyModel.ContactPerson,
		companyModel.ContactPhone,
		companyModel.CreatedAt,
		companyModel.UpdatedAt,
	), nil
}

// List retrieves companies with pagination
func (r *companyRepositoryImpl) List(offset, limit int) ([]*entity.Company, int64, error) {
	var companyModels []model.Company

	// Get total count
	total, err := r.engine.Count(&model.Company{})
	if err != nil {
		return nil, 0, err
	}

	// Get paginated results
	err = r.engine.Limit(limit, offset).OrderBy("created_at DESC").Find(&companyModels)
	if err != nil {
		return nil, 0, err
	}

	// Convert to entities
	var companies []*entity.Company
	for _, companyModel := range companyModels {
		company := entity.NewCompanyWithID(
			companyModel.ID,
			companyModel.UserID,
			companyModel.Name,
			companyModel.Description,
			companyModel.ContactPerson,
			companyModel.ContactPhone,
			companyModel.CreatedAt,
			companyModel.UpdatedAt,
		)
		companies = append(companies, company)
	}

	return companies, total, nil
}

// Delete removes a company from the database
func (r *companyRepositoryImpl) Delete(id int64) error {
	_, err := r.engine.ID(id).Delete(&model.Company{})
	return err
}
