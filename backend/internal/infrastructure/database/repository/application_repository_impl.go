package repository

import (
	"phd-job-platform/internal/domain/entity"
	"phd-job-platform/internal/domain/repository"
	"phd-job-platform/internal/infrastructure/database/model"

	"xorm.io/xorm"
)

// applicationRepositoryImpl implements the ApplicationRepository interface
type applicationRepositoryImpl struct {
	engine *xorm.Engine
}

// NewApplicationRepository creates a new application repository implementation
func NewApplicationRepository(engine *xorm.Engine) repository.ApplicationRepository {
	return &applicationRepositoryImpl{
		engine: engine,
	}
}

// Create saves a new application to the database
func (r *applicationRepositoryImpl) Create(application *entity.Application) error {
	applicationModel := &model.Application{
		JobID:       application.JobID(),
		JobseekerID: application.JobseekerID(),
		Status:      application.Status(),
		CoverLetter: application.CoverLetter(),
		ResumeURL:   application.ResumeURL(),
		Notes:       application.Notes(),
		AppliedAt:   application.AppliedAt(),
		UpdatedAt:   application.UpdatedAt(),
	}

	_, err := r.engine.Insert(applicationModel)
	if err != nil {
		return err
	}

	// Update the entity with the generated ID
	application.SetID(applicationModel.ID)
	return nil
}

// Update updates an existing application in the database
func (r *applicationRepositoryImpl) Update(application *entity.Application) error {
	applicationModel := &model.Application{
		ID:          application.ID(),
		JobID:       application.JobID(),
		JobseekerID: application.JobseekerID(),
		Status:      application.Status(),
		CoverLetter: application.CoverLetter(),
		ResumeURL:   application.ResumeURL(),
		Notes:       application.Notes(),
		AppliedAt:   application.AppliedAt(),
		UpdatedAt:   application.UpdatedAt(),
	}

	_, err := r.engine.ID(application.ID()).Update(applicationModel)
	return err
}

// GetByID retrieves an application by its ID
func (r *applicationRepositoryImpl) GetByID(id int64) (*entity.Application, error) {
	var applicationModel model.Application
	has, err := r.engine.ID(id).Get(&applicationModel)
	if err != nil {
		return nil, err
	}

	if !has {
		return nil, nil
	}

	return r.modelToEntity(&applicationModel), nil
}

// GetByJobAndJobseeker retrieves an application by job and jobseeker ID
func (r *applicationRepositoryImpl) GetByJobAndJobseeker(jobID, jobseekerID int64) (*entity.Application, error) {
	var applicationModel model.Application
	has, err := r.engine.Where("job_id = ? AND jobseeker_id = ?", jobID, jobseekerID).Get(&applicationModel)
	if err != nil {
		return nil, err
	}

	if !has {
		return nil, nil
	}

	return r.modelToEntity(&applicationModel), nil
}

// List retrieves applications with pagination and filters
func (r *applicationRepositoryImpl) List(filter *repository.ApplicationFilter) ([]*entity.Application, int64, error) {
	session := r.engine.NewSession()
	defer session.Close()

	// Apply filters
	r.applyFilters(session, filter)

	// Get total count
	total, err := session.Count(&model.Application{})
	if err != nil {
		return nil, 0, err
	}

	// Get paginated results
	session = r.engine.NewSession()
	defer session.Close()
	r.applyFilters(session, filter)

	var applicationModels []model.Application
	err = session.Limit(filter.Limit, filter.Offset).
		OrderBy("applied_at DESC").
		Find(&applicationModels)
	if err != nil {
		return nil, 0, err
	}

	// Convert to entities
	var applications []*entity.Application
	for _, applicationModel := range applicationModels {
		application := r.modelToEntity(&applicationModel)
		applications = append(applications, application)
	}

	return applications, total, nil
}

// ListByJobseeker retrieves applications by jobseeker ID
func (r *applicationRepositoryImpl) ListByJobseeker(jobseekerID int64, offset, limit int) ([]*entity.Application, int64, error) {
	filter := &repository.ApplicationFilter{
		JobseekerID: &jobseekerID,
		Offset:      offset,
		Limit:       limit,
	}
	return r.List(filter)
}

// ListByCompany retrieves applications for jobs belonging to a company
func (r *applicationRepositoryImpl) ListByCompany(companyID int64, filter *repository.ApplicationFilter) ([]*entity.Application, int64, error) {
	session := r.engine.NewSession()
	defer session.Close()

	// Join with jobs table to filter by company
	session.Table("applications").
		Join("INNER", "jobs", "applications.job_id = jobs.id").
		Where("jobs.company_id = ?", companyID)

	// Apply additional filters
	if filter.JobID != nil {
		session.Where("applications.job_id = ?", *filter.JobID)
	}
	if filter.JobseekerID != nil {
		session.Where("applications.jobseeker_id = ?", *filter.JobseekerID)
	}
	if filter.Status != "" {
		session.Where("applications.status = ?", filter.Status)
	}

	// Get total count
	total, err := session.Count(&model.Application{})
	if err != nil {
		return nil, 0, err
	}

	// Get paginated results
	session = r.engine.NewSession()
	defer session.Close()

	session.Table("applications").
		Join("INNER", "jobs", "applications.job_id = jobs.id").
		Where("jobs.company_id = ?", companyID)

	// Apply additional filters again
	if filter.JobID != nil {
		session.Where("applications.job_id = ?", *filter.JobID)
	}
	if filter.JobseekerID != nil {
		session.Where("applications.jobseeker_id = ?", *filter.JobseekerID)
	}
	if filter.Status != "" {
		session.Where("applications.status = ?", filter.Status)
	}

	var applicationModels []model.Application
	err = session.Select("applications.*").
		Limit(filter.Limit, filter.Offset).
		OrderBy("applications.applied_at DESC").
		Find(&applicationModels)
	if err != nil {
		return nil, 0, err
	}

	// Convert to entities
	var applications []*entity.Application
	for _, applicationModel := range applicationModels {
		application := r.modelToEntity(&applicationModel)
		applications = append(applications, application)
	}

	return applications, total, nil
}

// Delete removes an application from the database
func (r *applicationRepositoryImpl) Delete(id int64) error {
	_, err := r.engine.ID(id).Delete(&model.Application{})
	return err
}

// CountByJobseeker counts applications for a specific jobseeker
func (r *applicationRepositoryImpl) CountByJobseeker(jobseekerID int64) (int64, error) {
	return r.engine.Where("jobseeker_id = ?", jobseekerID).Count(&model.Application{})
}

// CountByCompany counts applications for a specific company
func (r *applicationRepositoryImpl) CountByCompany(companyID int64) (int64, error) {
	return r.engine.Table("applications").
		Join("INNER", "jobs", "applications.job_id = jobs.id").
		Where("jobs.company_id = ?", companyID).
		Count(&model.Application{})
}

// CountByStatus counts applications by status for a company
func (r *applicationRepositoryImpl) CountByStatus(companyID int64, status string) (int64, error) {
	return r.engine.Table("applications").
		Join("INNER", "jobs", "applications.job_id = jobs.id").
		Where("jobs.company_id = ? AND applications.status = ?", companyID, status).
		Count(&model.Application{})
}

// CountByJobseekerAndStatus counts applications by status for a jobseeker
func (r *applicationRepositoryImpl) CountByJobseekerAndStatus(jobseekerID int64, status string) (int64, error) {
	return r.engine.Where("jobseeker_id = ? AND status = ?", jobseekerID, status).Count(&model.Application{})
}

// applyFilters applies filters to the query session
func (r *applicationRepositoryImpl) applyFilters(session *xorm.Session, filter *repository.ApplicationFilter) {
	if filter.JobID != nil {
		session.Where("job_id = ?", *filter.JobID)
	}

	if filter.JobseekerID != nil {
		session.Where("jobseeker_id = ?", *filter.JobseekerID)
	}

	if filter.Status != "" {
		session.Where("status = ?", filter.Status)
	}
}

// modelToEntity converts an application model to entity
func (r *applicationRepositoryImpl) modelToEntity(applicationModel *model.Application) *entity.Application {
	return entity.NewApplicationWithID(
		applicationModel.ID,
		applicationModel.JobID,
		applicationModel.JobseekerID,
		applicationModel.Status,
		applicationModel.CoverLetter,
		applicationModel.ResumeURL,
		applicationModel.Notes,
		applicationModel.AppliedAt,
		applicationModel.UpdatedAt,
	)
}
