package service

import (
	"errors"
	"phd-job-platform/internal/application/dto"
	"phd-job-platform/internal/domain/entity"
	"phd-job-platform/internal/domain/repository"
)

// JobseekerService handles jobseeker-related business logic
type JobseekerService struct {
	jobseekerRepo repository.JobseekerRepository
	userRepo      repository.UserRepository
}

// NewJobseekerService creates a new JobseekerService
func NewJobseekerService(jobseekerRepo repository.JobseekerRepository, userRepo repository.UserRepository) *JobseekerService {
	return &JobseekerService{
		jobseekerRepo: jobseekerRepo,
		userRepo:      userRepo,
	}
}

// CreateJobseeker creates a new jobseeker profile
func (s *JobseekerService) CreateJobseeker(userID int64, req *dto.CreateJobseekerRequest) (*dto.JobseekerResponse, error) {
	// Check if user exists and is jobseeker
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}

	if user.Role().Value() != "jobseeker" {
		return nil, errors.New("user is not a jobseeker")
	}

	// Check if jobseeker profile already exists
	existing, _ := s.jobseekerRepo.GetByUserID(userID)
	if existing != nil {
		return nil, errors.New("jobseeker profile already exists")
	}

	// Create new jobseeker
	jobseeker, err := entity.NewJobseeker(userID, req.Name, req.Phone, req.EducationLevel, req.Bio)
	if err != nil {
		return nil, err
	}

	// Save to repository
	if err := s.jobseekerRepo.Create(jobseeker); err != nil {
		return nil, err
	}

	return s.toJobseekerResponse(jobseeker), nil
}

// GetJobseekerByUserID retrieves jobseeker by user ID
func (s *JobseekerService) GetJobseekerByUserID(userID int64) (*dto.JobseekerResponse, error) {
	jobseeker, err := s.jobseekerRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	return s.toJobseekerResponse(jobseeker), nil
}

// GetJobseekerByID retrieves jobseeker by ID
func (s *JobseekerService) GetJobseekerByID(id int64) (*dto.JobseekerResponse, error) {
	jobseeker, err := s.jobseekerRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	return s.toJobseekerResponse(jobseeker), nil
}

// UpdateJobseeker updates jobseeker profile
func (s *JobseekerService) UpdateJobseeker(userID int64, req *dto.UpdateJobseekerRequest) (*dto.JobseekerResponse, error) {
	// Get existing jobseeker
	jobseeker, err := s.jobseekerRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	// Update fields
	if req.Name != nil {
		if err := jobseeker.UpdateName(*req.Name); err != nil {
			return nil, err
		}
	}

	if req.Phone != nil {
		if err := jobseeker.UpdatePhone(*req.Phone); err != nil {
			return nil, err
		}
	}

	if req.EducationLevel != nil {
		if err := jobseeker.UpdateEducationLevel(*req.EducationLevel); err != nil {
			return nil, err
		}
	}

	if req.Bio != nil {
		jobseeker.UpdateBio(*req.Bio)
	}

	// Save changes
	if err := s.jobseekerRepo.Update(jobseeker); err != nil {
		return nil, err
	}

	return s.toJobseekerResponse(jobseeker), nil
}

// DeleteJobseeker deletes jobseeker profile
func (s *JobseekerService) DeleteJobseeker(userID int64) error {
	jobseeker, err := s.jobseekerRepo.GetByUserID(userID)
	if err != nil {
		return err
	}

	return s.jobseekerRepo.Delete(jobseeker.ID())
}

// ListJobseekers lists jobseekers with pagination
func (s *JobseekerService) ListJobseekers(offset, limit int) (*dto.ListJobseekersResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	jobseekers, total, err := s.jobseekerRepo.List(offset, limit)
	if err != nil {
		return nil, err
	}

	// Convert to response DTOs
	jobseekerResponses := make([]*dto.JobseekerResponse, len(jobseekers))
	for i, jobseeker := range jobseekers {
		jobseekerResponses[i] = s.toJobseekerResponse(jobseeker)
	}

	return &dto.ListJobseekersResponse{
		Jobseekers: jobseekerResponses,
		Total:      total,
		Offset:     int64(offset),
		Limit:      int64(limit),
	}, nil
}

// toJobseekerResponse converts jobseeker entity to response DTO
func (s *JobseekerService) toJobseekerResponse(jobseeker *entity.Jobseeker) *dto.JobseekerResponse {
	return &dto.JobseekerResponse{
		ID:             jobseeker.ID(),
		UserID:         jobseeker.UserID(),
		Name:           jobseeker.Name(),
		Phone:          jobseeker.Phone(),
		EducationLevel: jobseeker.EducationLevel(),
		Bio:            jobseeker.Bio(),
		CreatedAt:      jobseeker.CreatedAt(),
		UpdatedAt:      jobseeker.UpdatedAt(),
	}
}
