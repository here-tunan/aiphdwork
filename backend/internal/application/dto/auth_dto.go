package dto

// RegisterRequest represents user registration request data
type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Role     string `json:"role" validate:"required,oneof=company jobseeker"`

	// Company fields (optional, only for company role)
	CompanyName        string `json:"companyName,omitempty"`
	CompanyDescription string `json:"companyDescription,omitempty"`
	ContactPerson      string `json:"contactPerson,omitempty"`
	ContactPhone       string `json:"contactPhone,omitempty"`
	Website            string `json:"website,omitempty"`
	Address            string `json:"address,omitempty"`

	// Jobseeker fields (optional, only for jobseeker role)
	JobseekerName  string `json:"jobseekerName,omitempty"`
	JobseekerPhone string `json:"jobseekerPhone,omitempty"`
	EducationLevel string `json:"educationLevel,omitempty"`
	Bio            string `json:"bio,omitempty"`
}

// LoginRequest represents user login request data
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// AuthResponse represents authentication response data
type AuthResponse struct {
	Token string   `json:"token"`
	User  UserInfo `json:"user"`
}

// UserInfo represents user information in responses
type UserInfo struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}
