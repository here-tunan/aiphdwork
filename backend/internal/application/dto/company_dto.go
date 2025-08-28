package dto

import "time"

// CreateCompanyRequest represents the request to create a company
type CreateCompanyRequest struct {
	UserID        int64  `json:"user_id" validate:"required"`
	Name          string `json:"name" validate:"required,max=255"`
	Description   string `json:"description"`
	ContactPerson string `json:"contact_person" validate:"max=100"`
	ContactPhone  string `json:"contact_phone" validate:"max=50"`
}

// UpdateCompanyRequest represents the request to update a company
type UpdateCompanyRequest struct {
	Name          string `json:"name,omitempty" validate:"omitempty,max=255"`
	Description   string `json:"description,omitempty"`
	ContactPerson string `json:"contact_person,omitempty" validate:"omitempty,max=100"`
	ContactPhone  string `json:"contact_phone,omitempty" validate:"omitempty,max=50"`
}

// CompanyResponse represents the company information response
type CompanyResponse struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	ContactPerson string    `json:"contact_person"`
	ContactPhone  string    `json:"contact_phone"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// ListCompaniesRequest represents the request to list companies
type ListCompaniesRequest struct {
	Offset int `json:"offset" validate:"min=0"`
	Limit  int `json:"limit" validate:"min=1,max=100"`
}

// ListCompaniesResponse represents the response for listing companies
type ListCompaniesResponse struct {
	Companies []CompanyResponse `json:"companies"`
	Total     int64             `json:"total"`
	Offset    int               `json:"offset"`
	Limit     int               `json:"limit"`
}
