package repository

import (
	"phd-job-platform/internal/domain/entity"
	"phd-job-platform/internal/domain/repository"
	"phd-job-platform/internal/infrastructure/database/model"

	"xorm.io/xorm"
)

// jobseekerRepositoryImpl implements the JobseekerRepository interface
type jobseekerRepositoryImpl struct {
	engine *xorm.Engine
}

// NewJobseekerRepository creates a new jobseeker repository implementation
func NewJobseekerRepository(engine *xorm.Engine) repository.JobseekerRepository {
	return &jobseekerRepositoryImpl{
		engine: engine,
	}
}

// Create saves a new jobseeker to the database
func (r *jobseekerRepositoryImpl) Create(jobseeker *entity.Jobseeker) error {
	jobseekerModel := &model.Jobseeker{
		UserID:         jobseeker.UserID(),
		Name:           jobseeker.Name(),
		Phone:          jobseeker.Phone(),
		EducationLevel: jobseeker.EducationLevel(),
		Bio:            jobseeker.Bio(),
		CreatedAt:      jobseeker.CreatedAt(),
		UpdatedAt:      jobseeker.UpdatedAt(),
	}

	_, err := r.engine.Insert(jobseekerModel)
	if err != nil {
		return err
	}

	// Update the entity with the generated ID
	jobseeker.SetID(jobseekerModel.ID)
	return nil
}

// Update updates an existing jobseeker in the database
func (r *jobseekerRepositoryImpl) Update(jobseeker *entity.Jobseeker) error {
	jobseekerModel := &model.Jobseeker{
		ID:             jobseeker.ID(),
		UserID:         jobseeker.UserID(),
		Name:           jobseeker.Name(),
		Phone:          jobseeker.Phone(),
		EducationLevel: jobseeker.EducationLevel(),
		Bio:            jobseeker.Bio(),
		CreatedAt:      jobseeker.CreatedAt(),
		UpdatedAt:      jobseeker.UpdatedAt(),
	}

	_, err := r.engine.ID(jobseeker.ID()).Update(jobseekerModel)
	return err
}

// GetByID retrieves a jobseeker by its ID
func (r *jobseekerRepositoryImpl) GetByID(id int64) (*entity.Jobseeker, error) {
	var jobseekerModel model.Jobseeker
	has, err := r.engine.ID(id).Get(&jobseekerModel)
	if err != nil {
		return nil, err
	}

	if !has {
		return nil, nil
	}

	return r.modelToEntity(&jobseekerModel), nil
}

// GetByUserID retrieves a jobseeker by user ID
func (r *jobseekerRepositoryImpl) GetByUserID(userID int64) (*entity.Jobseeker, error) {
	var jobseekerModel model.Jobseeker
	has, err := r.engine.Where("user_id = ?", userID).Get(&jobseekerModel)
	if err != nil {
		return nil, err
	}

	if !has {
		return nil, nil
	}

	return r.modelToEntity(&jobseekerModel), nil
}

// Delete removes a jobseeker from the database
func (r *jobseekerRepositoryImpl) Delete(id int64) error {
	_, err := r.engine.ID(id).Delete(&model.Jobseeker{})
	return err
}

// List retrieves jobseekers with pagination
func (r *jobseekerRepositoryImpl) List(offset, limit int) ([]*entity.Jobseeker, int64, error) {
	var jobseekerModels []model.Jobseeker

	// Get total count
	total, err := r.engine.Count(&model.Jobseeker{})
	if err != nil {
		return nil, 0, err
	}

	// Get paginated results
	err = r.engine.Limit(limit, offset).
		OrderBy("created_at DESC").
		Find(&jobseekerModels)
	if err != nil {
		return nil, 0, err
	}

	// Convert to entities
	var jobseekers []*entity.Jobseeker
	for _, jobseekerModel := range jobseekerModels {
		jobseeker := r.modelToEntity(&jobseekerModel)
		jobseekers = append(jobseekers, jobseeker)
	}

	return jobseekers, total, nil
}

// Count counts total number of jobseekers
func (r *jobseekerRepositoryImpl) Count() (int64, error) {
	return r.engine.Count(&model.Jobseeker{})
}

// modelToEntity converts a jobseeker model to entity
func (r *jobseekerRepositoryImpl) modelToEntity(jobseekerModel *model.Jobseeker) *entity.Jobseeker {
	return entity.NewJobseekerWithID(
		jobseekerModel.ID,
		jobseekerModel.UserID,
		jobseekerModel.Name,
		jobseekerModel.Phone,
		jobseekerModel.EducationLevel,
		jobseekerModel.Bio,
		jobseekerModel.CreatedAt,
		jobseekerModel.UpdatedAt,
	)
}
