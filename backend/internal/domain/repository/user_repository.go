package repository

import (
	"phd-job-platform/internal/domain/entity"
	"phd-job-platform/internal/domain/value_object"
)

// UserRepository defines user data access interface
type UserRepository interface {
	// Create saves a new user to the database
	Create(user *entity.User) error
	
	// GetByEmail finds a user by email address
	GetByEmail(email *value_object.Email) (*entity.User, error)
	
	// GetByID finds a user by ID
	GetByID(id int64) (*entity.User, error)
	
	// Update updates user information
	Update(user *entity.User) error
	
	// Delete removes a user from the database
	Delete(id int64) error
}