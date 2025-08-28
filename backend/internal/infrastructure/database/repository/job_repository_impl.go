package repository

import (
	"encoding/json"
	"time"

	"phd-job-platform/internal/domain/entity"
	"phd-job-platform/internal/domain/repository"
	"phd-job-platform/internal/infrastructure/database/model"

	"xorm.io/xorm"
)

// jobRepositoryImpl implements the JobRepository interface
type jobRepositoryImpl struct {
	engine *xorm.Engine
}

// NewJobRepository creates a new job repository implementation
func NewJobRepository(engine *xorm.Engine) repository.JobRepository {
	return &jobRepositoryImpl{
		engine: engine,
	}
}

// Create saves a new job to the database
func (r *jobRepositoryImpl) Create(job *entity.Job) error {
	tagsJSON, _ := json.Marshal(job.Tags())

	jobModel := &model.Job{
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
		Tags:         string(tagsJSON),
		IsActive:     job.IsActive(),
		ExpiresAt:    job.ExpiresAt(),
		CreatedAt:    job.CreatedAt(),
		UpdatedAt:    job.UpdatedAt(),
	}

	_, err := r.engine.Insert(jobModel)
	if err != nil {
		return err
	}

	// Update the entity with the generated ID
	job.SetID(jobModel.ID)
	return nil
}

// Update updates an existing job in the database
func (r *jobRepositoryImpl) Update(job *entity.Job) error {
	tagsJSON, _ := json.Marshal(job.Tags())

	jobModel := &model.Job{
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
		Tags:         string(tagsJSON),
		IsActive:     job.IsActive(),
		ExpiresAt:    job.ExpiresAt(),
		CreatedAt:    job.CreatedAt(),
		UpdatedAt:    job.UpdatedAt(),
	}

	_, err := r.engine.ID(job.ID()).Update(jobModel)
	return err
}

// GetByID retrieves a job by its ID
func (r *jobRepositoryImpl) GetByID(id int64) (*entity.Job, error) {
	var jobModel model.Job
	has, err := r.engine.ID(id).Get(&jobModel)
	if err != nil {
		return nil, err
	}

	if !has {
		return nil, nil
	}

	return r.modelToEntity(&jobModel)
}

// GetByCompanyID retrieves jobs by company ID
func (r *jobRepositoryImpl) GetByCompanyID(companyID int64) ([]*entity.Job, error) {
	var jobModels []model.Job
	err := r.engine.Where("company_id = ?", companyID).
		OrderBy("created_at DESC").
		Find(&jobModels)
	if err != nil {
		return nil, err
	}

	var jobs []*entity.Job
	for _, jobModel := range jobModels {
		job, err := r.modelToEntity(&jobModel)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}

	return jobs, nil
}

// List retrieves jobs with pagination and filters
func (r *jobRepositoryImpl) List(filter *repository.JobFilter) ([]*entity.Job, int64, error) {
	session := r.engine.NewSession()
	defer session.Close()

	// Apply filters
	r.applyFilters(session, filter)

	// Get total count
	total, err := session.Count(&model.Job{})
	if err != nil {
		return nil, 0, err
	}

	// Get paginated results
	session = r.engine.NewSession()
	defer session.Close()
	r.applyFilters(session, filter)

	var jobModels []model.Job
	err = session.Limit(filter.Limit, filter.Offset).
		OrderBy("created_at DESC").
		Find(&jobModels)
	if err != nil {
		return nil, 0, err
	}

	// Convert to entities
	var jobs []*entity.Job
	for _, jobModel := range jobModels {
		job, err := r.modelToEntity(&jobModel)
		if err != nil {
			return nil, 0, err
		}
		jobs = append(jobs, job)
	}

	return jobs, total, nil
}

// ListActive retrieves active jobs with pagination and filters
func (r *jobRepositoryImpl) ListActive(filter *repository.JobFilter) ([]*entity.Job, int64, error) {
	// Set active filter
	activeFilter := *filter
	isActive := true
	activeFilter.IsActive = &isActive

	return r.List(&activeFilter)
}

// Delete removes a job from the database
func (r *jobRepositoryImpl) Delete(id int64) error {
	_, err := r.engine.ID(id).Delete(&model.Job{})
	return err
}

// CountByCompanyID counts jobs for a specific company
func (r *jobRepositoryImpl) CountByCompanyID(companyID int64) (int64, error) {
	return r.engine.Where("company_id = ?", companyID).Count(&model.Job{})
}

// applyFilters applies filters to the query session
func (r *jobRepositoryImpl) applyFilters(session *xorm.Session, filter *repository.JobFilter) {
	if filter.CompanyID != nil {
		session.Where("company_id = ?", *filter.CompanyID)
	}

	if filter.Type != "" {
		session.Where("type = ?", filter.Type)
	}

	if filter.Level != "" {
		session.Where("level = ?", filter.Level)
	}

	if filter.Remote != nil {
		session.Where("remote = ?", *filter.Remote)
	}

	if filter.IsActive != nil {
		session.Where("is_active = ?", *filter.IsActive)

		// If looking for active jobs, also check expiration
		if *filter.IsActive {
			session.Where("(expires_at IS NULL OR expires_at > ?)", time.Now())
		}
	}

	if filter.Location != "" {
		session.Where("location LIKE ?", "%"+filter.Location+"%")
	}
}

// modelToEntity converts a job model to entity
func (r *jobRepositoryImpl) modelToEntity(jobModel *model.Job) (*entity.Job, error) {
	var tags []string
	if jobModel.Tags != "" {
		if err := json.Unmarshal([]byte(jobModel.Tags), &tags); err != nil {
			// If unmarshaling fails, keep empty tags
			tags = []string{}
		}
	}

	return entity.NewJobWithID(
		jobModel.ID,
		jobModel.CompanyID,
		jobModel.Title,
		jobModel.Description,
		jobModel.Requirements,
		jobModel.Type,
		jobModel.Level,
		jobModel.SalaryMin,
		jobModel.SalaryMax,
		jobModel.Location,
		jobModel.Remote,
		tags,
		jobModel.IsActive,
		jobModel.ExpiresAt,
		jobModel.CreatedAt,
		jobModel.UpdatedAt,
	), nil
}
