package dto

import "time"

// JobseekerResponse represents the jobseeker response data
type JobseekerResponse struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"user_id"`
	Name           string    `json:"name"`
	Phone          string    `json:"phone"`
	EducationLevel string    `json:"education_level"`
	Bio            string    `json:"bio"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// CreateJobseekerRequest represents the request to create a jobseeker profile
type CreateJobseekerRequest struct {
	Name           string `json:"name" validate:"required,max=100"`
	Phone          string `json:"phone" validate:"max=50"`
	EducationLevel string `json:"education_level" validate:"oneof=bachelor master phd other ''"`
	Bio            string `json:"bio"`
}

// UpdateJobseekerRequest represents the request to update a jobseeker profile
type UpdateJobseekerRequest struct {
	Name           *string `json:"name,omitempty" validate:"omitempty,max=100"`
	Phone          *string `json:"phone,omitempty" validate:"omitempty,max=50"`
	EducationLevel *string `json:"education_level,omitempty" validate:"omitempty,oneof=bachelor master phd other ''"`
	Bio            *string `json:"bio,omitempty"`
}

// ListJobseekersResponse represents the paginated list of jobseekers
type ListJobseekersResponse struct {
	Jobseekers []*JobseekerResponse `json:"jobseekers"`
	Total      int64                `json:"total"`
	Offset     int64                `json:"offset"`
	Limit      int64                `json:"limit"`
}
