package entity

import (
	"strings"
	"testing"
	"time"
)

func TestNewJobseeker(t *testing.T) {
	userID := int64(1)
	name := "John Doe"
	phone := "1234567890"
	educationLevel := "phd"
	bio := "Experienced researcher"

	jobseeker, err := NewJobseeker(userID, name, phone, educationLevel, bio)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if jobseeker == nil {
		t.Fatal("Expected jobseeker to be created, got nil")
	}

	if jobseeker.UserID() != userID {
		t.Errorf("Expected user ID %v, got %v", userID, jobseeker.UserID())
	}

	if jobseeker.Name() != name {
		t.Errorf("Expected name %v, got %v", name, jobseeker.Name())
	}

	if jobseeker.Phone() != phone {
		t.Errorf("Expected phone %v, got %v", phone, jobseeker.Phone())
	}

	if jobseeker.EducationLevel() != educationLevel {
		t.Errorf("Expected education level %v, got %v", educationLevel, jobseeker.EducationLevel())
	}

	if jobseeker.Bio() != bio {
		t.Errorf("Expected bio %v, got %v", bio, jobseeker.Bio())
	}

	if jobseeker.ID() != 0 {
		t.Errorf("Expected ID to be 0 for new jobseeker, got %v", jobseeker.ID())
	}
}

func TestNewJobseekerWithEmptyName(t *testing.T) {
	_, err := NewJobseeker(1, "", "phone", "phd", "bio")

	if err == nil {
		t.Error("Expected error for empty name, got nil")
	}

	if err.Error() != "jobseeker name cannot be empty" {
		t.Errorf("Expected specific error message, got %v", err.Error())
	}
}

func TestNewJobseekerWithLongName(t *testing.T) {
	longName := strings.Repeat("a", 101) // 超过100字符限制
	_, err := NewJobseeker(1, longName, "phone", "phd", "bio")

	if err == nil {
		t.Error("Expected error for long name, got nil")
	}

	if err.Error() != "name too long (max 100 characters)" {
		t.Errorf("Expected specific error message, got %v", err.Error())
	}
}

func TestNewJobseekerWithLongPhone(t *testing.T) {
	longPhone := strings.Repeat("1", 51) // 超过50字符限制
	_, err := NewJobseeker(1, "name", longPhone, "phd", "bio")

	if err == nil {
		t.Error("Expected error for long phone, got nil")
	}

	if err.Error() != "phone number too long (max 50 characters)" {
		t.Errorf("Expected specific error message, got %v", err.Error())
	}
}

func TestNewJobseekerWithInvalidEducationLevel(t *testing.T) {
	_, err := NewJobseeker(1, "name", "phone", "invalid", "bio")

	if err == nil {
		t.Error("Expected error for invalid education level, got nil")
	}

	if err.Error() != "invalid education level: must be bachelor, master, phd, or other" {
		t.Errorf("Expected specific error message, got %v", err.Error())
	}
}

func TestNewJobseekerWithValidEducationLevels(t *testing.T) {
	validLevels := []string{"bachelor", "master", "phd", "other", ""}

	for _, level := range validLevels {
		_, err := NewJobseeker(1, "name", "phone", level, "bio")
		if err != nil {
			t.Errorf("Expected no error for education level %v, got %v", level, err)
		}
	}
}

func TestNewJobseekerWithID(t *testing.T) {
	id := int64(123)
	userID := int64(456)
	name := "John Doe"
	now := time.Now()

	jobseeker := NewJobseekerWithID(id, userID, name, "phone", "phd", "bio", now, now)

	if jobseeker.ID() != id {
		t.Errorf("Expected ID %v, got %v", id, jobseeker.ID())
	}

	if jobseeker.UserID() != userID {
		t.Errorf("Expected user ID %v, got %v", userID, jobseeker.UserID())
	}

	if !jobseeker.CreatedAt().Equal(now) {
		t.Errorf("Expected created at %v, got %v", now, jobseeker.CreatedAt())
	}
}

func TestJobseekerUpdateName(t *testing.T) {
	jobseeker, _ := NewJobseeker(1, "Old Name", "phone", "phd", "bio")
	oldUpdatedAt := jobseeker.UpdatedAt()
	time.Sleep(time.Millisecond)

	newName := "New Name"
	err := jobseeker.UpdateName(newName)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if jobseeker.Name() != newName {
		t.Errorf("Expected name %v, got %v", newName, jobseeker.Name())
	}

	if !jobseeker.UpdatedAt().After(oldUpdatedAt) {
		t.Error("Expected updated_at to be updated")
	}
}

func TestJobseekerUpdateNameWithEmptyName(t *testing.T) {
	jobseeker, _ := NewJobseeker(1, "Old Name", "phone", "phd", "bio")

	err := jobseeker.UpdateName("")

	if err == nil {
		t.Error("Expected error for empty name, got nil")
	}

	if jobseeker.Name() != "Old Name" {
		t.Error("Name should not be changed when update fails")
	}
}

func TestJobseekerUpdatePhone(t *testing.T) {
	jobseeker, _ := NewJobseeker(1, "name", "old phone", "phd", "bio")
	oldUpdatedAt := jobseeker.UpdatedAt()
	time.Sleep(time.Millisecond)

	newPhone := "new phone"
	err := jobseeker.UpdatePhone(newPhone)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if jobseeker.Phone() != newPhone {
		t.Errorf("Expected phone %v, got %v", newPhone, jobseeker.Phone())
	}

	if !jobseeker.UpdatedAt().After(oldUpdatedAt) {
		t.Error("Expected updated_at to be updated")
	}
}

func TestJobseekerUpdateEducationLevel(t *testing.T) {
	jobseeker, _ := NewJobseeker(1, "name", "phone", "bachelor", "bio")
	oldUpdatedAt := jobseeker.UpdatedAt()
	time.Sleep(time.Millisecond)

	newLevel := "phd"
	err := jobseeker.UpdateEducationLevel(newLevel)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if jobseeker.EducationLevel() != newLevel {
		t.Errorf("Expected education level %v, got %v", newLevel, jobseeker.EducationLevel())
	}

	if !jobseeker.UpdatedAt().After(oldUpdatedAt) {
		t.Error("Expected updated_at to be updated")
	}
}

func TestJobseekerUpdateBio(t *testing.T) {
	jobseeker, _ := NewJobseeker(1, "name", "phone", "phd", "old bio")
	oldUpdatedAt := jobseeker.UpdatedAt()
	time.Sleep(time.Millisecond)

	newBio := "new bio"
	jobseeker.UpdateBio(newBio)

	if jobseeker.Bio() != newBio {
		t.Errorf("Expected bio %v, got %v", newBio, jobseeker.Bio())
	}

	if !jobseeker.UpdatedAt().After(oldUpdatedAt) {
		t.Error("Expected updated_at to be updated")
	}
}

func TestJobseekerIsPhD(t *testing.T) {
	// 测试博士学历
	phdJobseeker, _ := NewJobseeker(1, "name", "phone", "phd", "bio")
	if !phdJobseeker.IsPhD() {
		t.Error("PhD jobseeker should return true for IsPhD()")
	}

	// 测试非博士学历
	bachelorJobseeker, _ := NewJobseeker(1, "name", "phone", "bachelor", "bio")
	if bachelorJobseeker.IsPhD() {
		t.Error("Bachelor jobseeker should return false for IsPhD()")
	}

	// 测试空教育水平
	noEducationJobseeker, _ := NewJobseeker(1, "name", "phone", "", "bio")
	if noEducationJobseeker.IsPhD() {
		t.Error("Jobseeker without education level should return false for IsPhD()")
	}
}

func TestJobseekerHasEducationLevel(t *testing.T) {
	// 测试有教育水平
	withEducation, _ := NewJobseeker(1, "name", "phone", "phd", "bio")
	if !withEducation.HasEducationLevel() {
		t.Error("Jobseeker with education level should return true for HasEducationLevel()")
	}

	// 测试没有教育水平
	withoutEducation, _ := NewJobseeker(1, "name", "phone", "", "bio")
	if withoutEducation.HasEducationLevel() {
		t.Error("Jobseeker without education level should return false for HasEducationLevel()")
	}
}

func TestJobseekerHasContactPhone(t *testing.T) {
	// 测试有电话
	withPhone, _ := NewJobseeker(1, "name", "1234567890", "phd", "bio")
	if !withPhone.HasContactPhone() {
		t.Error("Jobseeker with phone should return true for HasContactPhone()")
	}

	// 测试没有电话
	withoutPhone, _ := NewJobseeker(1, "name", "", "phd", "bio")
	if withoutPhone.HasContactPhone() {
		t.Error("Jobseeker without phone should return false for HasContactPhone()")
	}
}

func TestGetValidEducationLevels(t *testing.T) {
	levels := GetValidEducationLevels()

	expectedLevels := map[string]bool{
		"bachelor": true,
		"master":   true,
		"phd":      true,
		"other":    true,
	}

	if len(levels) != len(expectedLevels) {
		t.Errorf("Expected %d education levels, got %d", len(expectedLevels), len(levels))
	}

	for _, level := range levels {
		if !expectedLevels[level] {
			t.Errorf("Unexpected education level: %v", level)
		}
	}
}