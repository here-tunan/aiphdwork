package entity

import (
	"testing"
	"time"

	"phd-job-platform/internal/domain/value_object"
)

func TestNewUser(t *testing.T) {
	email, _ := value_object.NewEmail("test@example.com")
	role, _ := value_object.NewRole("company")
	passwordHash := "hashed_password"

	user, err := NewUser(email, passwordHash, role)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if user == nil {
		t.Fatal("Expected user to be created, got nil")
	}

	if !user.Email().Equals(email) {
		t.Errorf("Expected email %v, got %v", email, user.Email())
	}

	if user.PasswordHash() != passwordHash {
		t.Errorf("Expected password hash %v, got %v", passwordHash, user.PasswordHash())
	}

	if !user.Role().Equals(role) {
		t.Errorf("Expected role %v, got %v", role, user.Role())
	}

	if user.LoginAttempts() != 0 {
		t.Errorf("Expected login attempts to be 0, got %v", user.LoginAttempts())
	}

	if user.ID() != 0 {
		t.Errorf("Expected ID to be 0 for new user, got %v", user.ID())
	}
}

func TestNewUserWithID(t *testing.T) {
	email, _ := value_object.NewEmail("test@example.com")
	role, _ := value_object.NewRole("jobseeker")
	passwordHash := "hashed_password"
	id := int64(123)
	loginAttempts := 2
	now := time.Now()

	user := NewUserWithID(id, email, passwordHash, role, loginAttempts, now, now, now)

	if user.ID() != id {
		t.Errorf("Expected ID %v, got %v", id, user.ID())
	}

	if user.LoginAttempts() != loginAttempts {
		t.Errorf("Expected login attempts %v, got %v", loginAttempts, user.LoginAttempts())
	}

	if !user.LastLoginAt().Equal(now) {
		t.Errorf("Expected last login at %v, got %v", now, user.LastLoginAt())
	}
}

func TestUserUpdatePassword(t *testing.T) {
	email, _ := value_object.NewEmail("test@example.com")
	role, _ := value_object.NewRole("company")
	user, _ := NewUser(email, "old_hash", role)

	oldUpdatedAt := user.UpdatedAt()
	time.Sleep(time.Millisecond) // 确保时间差异

	newPasswordHash := "new_hash"
	user.UpdatePassword(newPasswordHash)

	if user.PasswordHash() != newPasswordHash {
		t.Errorf("Expected password hash %v, got %v", newPasswordHash, user.PasswordHash())
	}

	if !user.UpdatedAt().After(oldUpdatedAt) {
		t.Error("Expected updated_at to be updated")
	}
}

func TestUserUpdateEmail(t *testing.T) {
	email, _ := value_object.NewEmail("test@example.com")
	role, _ := value_object.NewRole("jobseeker")
	user, _ := NewUser(email, "hash", role)

	newEmail, _ := value_object.NewEmail("new@example.com")
	oldUpdatedAt := user.UpdatedAt()
	time.Sleep(time.Millisecond)

	user.UpdateEmail(newEmail)

	if !user.Email().Equals(newEmail) {
		t.Errorf("Expected email %v, got %v", newEmail, user.Email())
	}

	if !user.UpdatedAt().After(oldUpdatedAt) {
		t.Error("Expected updated_at to be updated")
	}
}

func TestUserLoginAttempts(t *testing.T) {
	email, _ := value_object.NewEmail("test@example.com")
	role, _ := value_object.NewRole("company")
	user, _ := NewUser(email, "hash", role)

	// 测试增加登录尝试次数
	for i := 1; i <= 3; i++ {
		user.IncrementLoginAttempts()
		if user.LoginAttempts() != i {
			t.Errorf("Expected login attempts %v, got %v", i, user.LoginAttempts())
		}
	}

	// 测试重置登录尝试次数
	user.ResetLoginAttempts()
	if user.LoginAttempts() != 0 {
		t.Errorf("Expected login attempts to be 0 after reset, got %v", user.LoginAttempts())
	}
}

func TestUserIsLocked(t *testing.T) {
	email, _ := value_object.NewEmail("test@example.com")
	role, _ := value_object.NewRole("company")
	user, _ := NewUser(email, "hash", role)

	// 新用户不应该被锁定
	if user.IsLocked() {
		t.Error("New user should not be locked")
	}

	// 增加到4次，还不应该被锁定
	for i := 0; i < 4; i++ {
		user.IncrementLoginAttempts()
	}
	if user.IsLocked() {
		t.Error("User should not be locked with 4 attempts")
	}

	// 第5次尝试后应该被锁定
	user.IncrementLoginAttempts()
	if !user.IsLocked() {
		t.Error("User should be locked after 5 attempts")
	}
}

func TestUserRoleCheckers(t *testing.T) {
	email, _ := value_object.NewEmail("test@example.com")

	// 测试企业用户
	companyRole, _ := value_object.NewRole("company")
	companyUser, _ := NewUser(email, "hash", companyRole)

	if !companyUser.IsCompany() {
		t.Error("Company user should return true for IsCompany()")
	}
	if companyUser.IsJobseeker() {
		t.Error("Company user should return false for IsJobseeker()")
	}
	if companyUser.IsAdmin() {
		t.Error("Company user should return false for IsAdmin()")
	}

	// 测试求职者用户
	jobseekerRole, _ := value_object.NewRole("jobseeker")
	jobseekerUser, _ := NewUser(email, "hash", jobseekerRole)

	if jobseekerUser.IsCompany() {
		t.Error("Jobseeker user should return false for IsCompany()")
	}
	if !jobseekerUser.IsJobseeker() {
		t.Error("Jobseeker user should return true for IsJobseeker()")
	}
	if jobseekerUser.IsAdmin() {
		t.Error("Jobseeker user should return false for IsAdmin()")
	}

	// 测试管理员用户
	adminRole, _ := value_object.NewRole("admin")
	adminUser, _ := NewUser(email, "hash", adminRole)

	if adminUser.IsCompany() {
		t.Error("Admin user should return false for IsCompany()")
	}
	if adminUser.IsJobseeker() {
		t.Error("Admin user should return false for IsJobseeker()")
	}
	if !adminUser.IsAdmin() {
		t.Error("Admin user should return true for IsAdmin()")
	}
}

func TestUserUpdateLastLogin(t *testing.T) {
	email, _ := value_object.NewEmail("test@example.com")
	role, _ := value_object.NewRole("company")
	user, _ := NewUser(email, "hash", role)

	oldLastLogin := user.LastLoginAt()
	oldUpdatedAt := user.UpdatedAt()
	time.Sleep(time.Millisecond)

	user.UpdateLastLogin()

	if !user.LastLoginAt().After(oldLastLogin) {
		t.Error("Expected last login time to be updated")
	}

	if !user.UpdatedAt().After(oldUpdatedAt) {
		t.Error("Expected updated_at to be updated")
	}
}