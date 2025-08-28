package dto

import "time"

// CreateJobRequest represents the request to create a job
type CreateJobRequest struct {
	Title        string     `json:"title" validate:"required,max=255"`
	Description  string     `json:"description" validate:"required"`
	Requirements string     `json:"requirements" validate:"required"`
	Type         string     `json:"type" validate:"required,oneof=full-time part-time contract internship"`
	Level        string     `json:"level" validate:"required,oneof=entry mid senior lead"`
	SalaryMin    *int64     `json:"salary_min,omitempty" validate:"omitempty,min=0"`
	SalaryMax    *int64     `json:"salary_max,omitempty" validate:"omitempty,min=0"`
	Location     string     `json:"location" validate:"required,max=255"`
	Remote       bool       `json:"remote"`
	Tags         []string   `json:"tags,omitempty"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
}

// UpdateJobRequest represents the request to update a job
type UpdateJobRequest struct {
	Title        string     `json:"title,omitempty" validate:"omitempty,max=255"`
	Description  string     `json:"description,omitempty"`
	Requirements string     `json:"requirements,omitempty"`
	Type         string     `json:"type,omitempty" validate:"omitempty,oneof=full-time part-time contract internship"`
	Level        string     `json:"level,omitempty" validate:"omitempty,oneof=entry mid senior lead"`
	SalaryMin    *int64     `json:"salary_min,omitempty" validate:"omitempty,min=0"`
	SalaryMax    *int64     `json:"salary_max,omitempty" validate:"omitempty,min=0"`
	Location     string     `json:"location,omitempty" validate:"omitempty,max=255"`
	Remote       *bool      `json:"remote,omitempty"`
	Tags         []string   `json:"tags,omitempty"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	IsActive     *bool      `json:"is_active,omitempty"`
}

// JobResponse represents the job information response
type JobResponse struct {
	ID           int64      `json:"id"`
	CompanyID    int64      `json:"company_id"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	Requirements string     `json:"requirements"`
	Type         string     `json:"type"`
	Level        string     `json:"level"`
	SalaryMin    *int64     `json:"salary_min,omitempty"`
	SalaryMax    *int64     `json:"salary_max,omitempty"`
	Location     string     `json:"location"`
	Remote       bool       `json:"remote"`
	Tags         []string   `json:"tags,omitempty"`
	IsActive     bool       `json:"is_active"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// JobWithCompanyResponse includes company information
type JobWithCompanyResponse struct {
	JobResponse
	Company CompanyResponse `json:"company"`
}

// ListJobsRequest represents the request to list jobs
type ListJobsRequest struct {
	CompanyID *int64 `json:"company_id,omitempty"`
	Type      string `json:"type,omitempty" validate:"omitempty,oneof=full-time part-time contract internship"`
	Level     string `json:"level,omitempty" validate:"omitempty,oneof=entry mid senior lead"`
	Remote    *bool  `json:"remote,omitempty"`
	IsActive  *bool  `json:"is_active,omitempty"`
	Offset    int    `json:"offset" validate:"min=0"`
	Limit     int    `json:"limit" validate:"min=1,max=100"`
}

// ListJobsResponse represents the response for listing jobs
type ListJobsResponse struct {
	Jobs   []JobResponse `json:"jobs"`
	Total  int64         `json:"total"`
	Offset int           `json:"offset"`
	Limit  int           `json:"limit"`
}

// ListJobsWithCompanyResponse includes company information
type ListJobsWithCompanyResponse struct {
	Jobs   []JobWithCompanyResponse `json:"jobs"`
	Total  int64                    `json:"total"`
	Offset int                      `json:"offset"`
	Limit  int                      `json:"limit"`
}
