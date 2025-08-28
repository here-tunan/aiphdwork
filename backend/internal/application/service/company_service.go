package service

import (
	"fmt"

	"phd-job-platform/internal/application/dto"
	"phd-job-platform/internal/domain/entity"
	"phd-job-platform/internal/domain/repository"
)

// CompanyService handles company-related business logic
type CompanyService struct {
	companyRepo repository.CompanyRepository
	userRepo    repository.UserRepository
}

// NewCompanyService creates a new company service instance
func NewCompanyService(companyRepo repository.CompanyRepository, userRepo repository.UserRepository) *CompanyService {
	return &CompanyService{
		companyRepo: companyRepo,
		userRepo:    userRepo,
	}
}

// CreateCompany creates a new company profile
func (s *CompanyService) CreateCompany(req *dto.CreateCompanyRequest) (*dto.CompanyResponse, error) {
	// Check if user exists and is a company user
	user, err := s.userRepo.GetByID(req.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if !user.IsCompany() {
		return nil, fmt.Errorf("user is not a company user")
	}

	// Check if user already has a company
	existingCompany, err := s.companyRepo.GetByUserID(req.UserID)
	if err == nil && existingCompany != nil {
		return nil, fmt.Errorf("user already has a company profile")
	}

	// Create new company
	company, err := entity.NewCompany(
		req.UserID,
		req.Name,
		req.Description,
		req.ContactPerson,
		req.ContactPhone,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create company: %w", err)
	}

	// Save to database
	if err := s.companyRepo.Create(company); err != nil {
		return nil, fmt.Errorf("failed to save company: %w", err)
	}

	return &dto.CompanyResponse{
		ID:            company.ID(),
		UserID:        company.UserID(),
		Name:          company.Name(),
		Description:   company.Description(),
		ContactPerson: company.ContactPerson(),
		ContactPhone:  company.ContactPhone(),
		CreatedAt:     company.CreatedAt(),
		UpdatedAt:     company.UpdatedAt(),
	}, nil
}

// GetCompanyByUserID retrieves company profile by user ID
func (s *CompanyService) GetCompanyByUserID(userID int64) (*dto.CompanyResponse, error) {
	company, err := s.companyRepo.GetByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("company not found: %w", err)
	}

	if company == nil {
		return nil, fmt.Errorf("no company profile found for user")
	}

	return &dto.CompanyResponse{
		ID:            company.ID(),
		UserID:        company.UserID(),
		Name:          company.Name(),
		Description:   company.Description(),
		ContactPerson: company.ContactPerson(),
		ContactPhone:  company.ContactPhone(),
		CreatedAt:     company.CreatedAt(),
		UpdatedAt:     company.UpdatedAt(),
	}, nil
}

// GetCompanyByID retrieves company profile by ID
func (s *CompanyService) GetCompanyByID(companyID int64) (*dto.CompanyResponse, error) {
	company, err := s.companyRepo.GetByID(companyID)
	if err != nil {
		return nil, fmt.Errorf("company not found: %w", err)
	}

	if company == nil {
		return nil, fmt.Errorf("company not found")
	}

	return &dto.CompanyResponse{
		ID:            company.ID(),
		UserID:        company.UserID(),
		Name:          company.Name(),
		Description:   company.Description(),
		ContactPerson: company.ContactPerson(),
		ContactPhone:  company.ContactPhone(),
		CreatedAt:     company.CreatedAt(),
		UpdatedAt:     company.UpdatedAt(),
	}, nil
}

// UpdateCompany updates company information
func (s *CompanyService) UpdateCompany(userID int64, req *dto.UpdateCompanyRequest) (*dto.CompanyResponse, error) {
	// Get company by user ID
	company, err := s.companyRepo.GetByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("company not found: %w", err)
	}

	if company == nil {
		return nil, fmt.Errorf("no company profile found for user")
	}

	// Update company information
	if req.Name != "" {
		if err := company.UpdateName(req.Name); err != nil {
			return nil, fmt.Errorf("failed to update name: %w", err)
		}
	}

	if req.Description != "" {
		company.UpdateDescription(req.Description)
	}

	if req.ContactPerson != "" {
		if err := company.UpdateContactPerson(req.ContactPerson); err != nil {
			return nil, fmt.Errorf("failed to update contact person: %w", err)
		}
	}

	if req.ContactPhone != "" {
		if err := company.UpdateContactPhone(req.ContactPhone); err != nil {
			return nil, fmt.Errorf("failed to update contact phone: %w", err)
		}
	}

	// Save to database
	if err := s.companyRepo.Update(company); err != nil {
		return nil, fmt.Errorf("failed to update company: %w", err)
	}

	return &dto.CompanyResponse{
		ID:            company.ID(),
		UserID:        company.UserID(),
		Name:          company.Name(),
		Description:   company.Description(),
		ContactPerson: company.ContactPerson(),
		ContactPhone:  company.ContactPhone(),
		CreatedAt:     company.CreatedAt(),
		UpdatedAt:     company.UpdatedAt(),
	}, nil
}

// ListCompanies retrieves a list of companies with pagination
func (s *CompanyService) ListCompanies(req *dto.ListCompaniesRequest) (*dto.ListCompaniesResponse, error) {
	companies, total, err := s.companyRepo.List(req.Offset, req.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list companies: %w", err)
	}

	var companyList []dto.CompanyResponse
	for _, company := range companies {
		companyList = append(companyList, dto.CompanyResponse{
			ID:            company.ID(),
			UserID:        company.UserID(),
			Name:          company.Name(),
			Description:   company.Description(),
			ContactPerson: company.ContactPerson(),
			ContactPhone:  company.ContactPhone(),
			CreatedAt:     company.CreatedAt(),
			UpdatedAt:     company.UpdatedAt(),
		})
	}

	return &dto.ListCompaniesResponse{
		Companies: companyList,
		Total:     total,
		Offset:    req.Offset,
		Limit:     req.Limit,
	}, nil
}
