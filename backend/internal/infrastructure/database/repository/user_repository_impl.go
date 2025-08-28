package repository

import (
	"phd-job-platform/internal/domain/entity"
	"phd-job-platform/internal/domain/repository"
	"phd-job-platform/internal/domain/value_object"
	"phd-job-platform/internal/infrastructure/database/model"

	"xorm.io/xorm"
)

// UserRepositoryImpl implements user repository using XORM
type UserRepositoryImpl struct {
	db *xorm.Engine
}

// NewUserRepository creates a new user repository instance
func NewUserRepository(db *xorm.Engine) repository.UserRepository {
	return &UserRepositoryImpl{
		db: db,
	}
}

// Create saves a new user to the database
func (r *UserRepositoryImpl) Create(user *entity.User) error {
	// Convert domain entity to database model
	userModel := &model.User{
		Email:           user.Email().Value(),
		PasswordHash:    user.PasswordHash(),
		Role:            user.Role().Value(),
		AvatarURL:       user.AvatarURL(),
		EmailVerifiedAt: user.EmailVerifiedAt(),
		LoginAttempts:   user.LoginAttempts(),
		LastLoginAt:     user.LastLoginAt(),
		CreatedAt:       user.CreatedAt(),
		UpdatedAt:       user.UpdatedAt(),
	}

	// Insert into database
	_, err := r.db.Insert(userModel)
	if err != nil {
		return err
	}

	// Update domain entity with generated ID
	user.SetID(userModel.ID)
	return nil
}

// GetByEmail finds a user by email address
func (r *UserRepositoryImpl) GetByEmail(email *value_object.Email) (*entity.User, error) {
	userModel := &model.User{}
	has, err := r.db.Where("email = ?", email.Value()).Get(userModel)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil // User not found
	}

	return r.modelToEntity(userModel)
}

// GetByID finds a user by ID
func (r *UserRepositoryImpl) GetByID(id int64) (*entity.User, error) {
	userModel := &model.User{}
	has, err := r.db.ID(id).Get(userModel)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil // User not found
	}

	return r.modelToEntity(userModel)
}

// Update updates user information
func (r *UserRepositoryImpl) Update(user *entity.User) error {
	userModel := &model.User{
		ID:              user.ID(),
		Email:           user.Email().Value(),
		PasswordHash:    user.PasswordHash(),
		Role:            user.Role().Value(),
		AvatarURL:       user.AvatarURL(),
		EmailVerifiedAt: user.EmailVerifiedAt(),
		LoginAttempts:   user.LoginAttempts(),
		LastLoginAt:     user.LastLoginAt(),
		UpdatedAt:       user.UpdatedAt(),
	}

	_, err := r.db.ID(userModel.ID).Update(userModel)
	return err
}

// Delete removes a user from the database
func (r *UserRepositoryImpl) Delete(id int64) error {
	_, err := r.db.ID(id).Delete(&model.User{})
	return err
}

// modelToEntity converts database model to domain entity
func (r *UserRepositoryImpl) modelToEntity(userModel *model.User) (*entity.User, error) {
	// Create value objects
	email, err := value_object.NewEmail(userModel.Email)
	if err != nil {
		return nil, err
	}

	role, err := value_object.NewRole(userModel.Role)
	if err != nil {
		return nil, err
	}

	// Create entity with existing data
	user := entity.NewUserWithID(
		userModel.ID,
		email,
		userModel.PasswordHash, // Already hashed
		role,
		userModel.AvatarURL,
		userModel.EmailVerifiedAt,
		userModel.LoginAttempts,
		userModel.LastLoginAt,
		userModel.CreatedAt,
		userModel.UpdatedAt,
	)

	return user, nil
}
