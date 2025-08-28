package dto

import "time"

// CreateApplicationRequest represents the request to create an application
type CreateApplicationRequest struct {
	JobID       int64  `json:"job_id" validate:"required"`
	CoverLetter string `json:"cover_letter,omitempty"`
	ResumeURL   string `json:"resume_url,omitempty"`
}

// UpdateApplicationStatusRequest represents the request to update application status
type UpdateApplicationStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=pending reviewed rejected accepted"`
	Notes  string `json:"notes,omitempty"`
}

// ApplicationResponse represents the application information response
type ApplicationResponse struct {
	ID          int64     `json:"id"`
	JobID       int64     `json:"job_id"`
	JobseekerID int64     `json:"jobseeker_id"`
	Status      string    `json:"status"`
	CoverLetter string    `json:"cover_letter,omitempty"`
	ResumeURL   string    `json:"resume_url,omitempty"`
	Notes       string    `json:"notes,omitempty"`
	AppliedAt   time.Time `json:"applied_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ApplicationWithDetailsResponse includes job and jobseeker information
type ApplicationWithDetailsResponse struct {
	ApplicationResponse
	Job       JobResponse       `json:"job"`
	Jobseeker JobseekerResponse `json:"jobseeker"`
}

// ListApplicationsRequest represents the request to list applications
type ListApplicationsRequest struct {
	JobID       *int64 `json:"job_id,omitempty"`
	JobseekerID *int64 `json:"jobseeker_id,omitempty"`
	CompanyID   *int64 `json:"company_id,omitempty"`
	Status      string `json:"status,omitempty" validate:"omitempty,oneof=pending reviewed rejected accepted"`
	Offset      int    `json:"offset" validate:"min=0"`
	Limit       int    `json:"limit" validate:"min=1,max=100"`
}

// ListApplicationsResponse represents the response for listing applications
type ListApplicationsResponse struct {
	Applications []ApplicationResponse `json:"applications"`
	Total        int64                 `json:"total"`
	Offset       int                   `json:"offset"`
	Limit        int                   `json:"limit"`
}

// ListApplicationsWithDetailsResponse includes detailed information
type ListApplicationsWithDetailsResponse struct {
	Applications []ApplicationWithDetailsResponse `json:"applications"`
	Total        int64                            `json:"total"`
	Offset       int                              `json:"offset"`
	Limit        int                              `json:"limit"`
}

// ApplicationStatsResponse represents application statistics
type ApplicationStatsResponse struct {
	TotalApplications    int64 `json:"total_applications"`
	PendingApplications  int64 `json:"pending_applications"`
	ReviewedApplications int64 `json:"reviewed_applications"`
	RejectedApplications int64 `json:"rejected_applications"`
	AcceptedApplications int64 `json:"accepted_applications"`
}
