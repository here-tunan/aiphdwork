package entity

import (
	"strings"
	"testing"
	"time"
)

func TestNewCompany(t *testing.T) {
	userID := int64(1)
	name := "Test Company"
	description := "A test company"
	contactPerson := "John Doe"
	contactPhone := "1234567890"

	company, err := NewCompany(userID, name, description, contactPerson, contactPhone)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if company == nil {
		t.Fatal("Expected company to be created, got nil")
	}

	if company.UserID() != userID {
		t.Errorf("Expected user ID %v, got %v", userID, company.UserID())
	}

	if company.Name() != name {
		t.Errorf("Expected name %v, got %v", name, company.Name())
	}

	if company.Description() != description {
		t.Errorf("Expected description %v, got %v", description, company.Description())
	}

	if company.ContactPerson() != contactPerson {
		t.Errorf("Expected contact person %v, got %v", contactPerson, company.ContactPerson())
	}

	if company.ContactPhone() != contactPhone {
		t.Errorf("Expected contact phone %v, got %v", contactPhone, company.ContactPhone())
	}

	if company.ID() != 0 {
		t.Errorf("Expected ID to be 0 for new company, got %v", company.ID())
	}
}

func TestNewCompanyWithEmptyName(t *testing.T) {
	_, err := NewCompany(1, "", "description", "contact", "phone")

	if err == nil {
		t.Error("Expected error for empty name, got nil")
	}

	if err.Error() != "company name cannot be empty" {
		t.Errorf("Expected specific error message, got %v", err.Error())
	}
}

func TestNewCompanyWithLongName(t *testing.T) {
	longName := strings.Repeat("a", 256) // 超过255字符限制
	_, err := NewCompany(1, longName, "description", "contact", "phone")

	if err == nil {
		t.Error("Expected error for long name, got nil")
	}

	if err.Error() != "company name too long (max 255 characters)" {
		t.Errorf("Expected specific error message, got %v", err.Error())
	}
}

func TestNewCompanyWithLongContactPerson(t *testing.T) {
	longContact := strings.Repeat("a", 101) // 超过100字符限制
	_, err := NewCompany(1, "Company", "description", longContact, "phone")

	if err == nil {
		t.Error("Expected error for long contact person, got nil")
	}

	if err.Error() != "contact person name too long (max 100 characters)" {
		t.Errorf("Expected specific error message, got %v", err.Error())
	}
}

func TestNewCompanyWithLongContactPhone(t *testing.T) {
	longPhone := strings.Repeat("1", 51) // 超过50字符限制
	_, err := NewCompany(1, "Company", "description", "contact", longPhone)

	if err == nil {
		t.Error("Expected error for long contact phone, got nil")
	}

	if err.Error() != "contact phone too long (max 50 characters)" {
		t.Errorf("Expected specific error message, got %v", err.Error())
	}
}

func TestNewCompanyWithID(t *testing.T) {
	id := int64(123)
	userID := int64(456)
	name := "Test Company"
	now := time.Now()

	company := NewCompanyWithID(id, userID, name, "desc", "contact", "phone", now, now)

	if company.ID() != id {
		t.Errorf("Expected ID %v, got %v", id, company.ID())
	}

	if company.UserID() != userID {
		t.Errorf("Expected user ID %v, got %v", userID, company.UserID())
	}

	if !company.CreatedAt().Equal(now) {
		t.Errorf("Expected created at %v, got %v", now, company.CreatedAt())
	}
}

func TestCompanyUpdateName(t *testing.T) {
	company, _ := NewCompany(1, "Old Name", "desc", "contact", "phone")
	oldUpdatedAt := company.UpdatedAt()
	time.Sleep(time.Millisecond)

	newName := "New Name"
	err := company.UpdateName(newName)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if company.Name() != newName {
		t.Errorf("Expected name %v, got %v", newName, company.Name())
	}

	if !company.UpdatedAt().After(oldUpdatedAt) {
		t.Error("Expected updated_at to be updated")
	}
}

func TestCompanyUpdateNameWithEmptyName(t *testing.T) {
	company, _ := NewCompany(1, "Old Name", "desc", "contact", "phone")

	err := company.UpdateName("")

	if err == nil {
		t.Error("Expected error for empty name, got nil")
	}

	if company.Name() != "Old Name" {
		t.Error("Name should not be changed when update fails")
	}
}

func TestCompanyUpdateDescription(t *testing.T) {
	company, _ := NewCompany(1, "Name", "Old Description", "contact", "phone")
	oldUpdatedAt := company.UpdatedAt()
	time.Sleep(time.Millisecond)

	newDescription := "New Description"
	company.UpdateDescription(newDescription)

	if company.Description() != newDescription {
		t.Errorf("Expected description %v, got %v", newDescription, company.Description())
	}

	if !company.UpdatedAt().After(oldUpdatedAt) {
		t.Error("Expected updated_at to be updated")
	}
}

func TestCompanyUpdateContactPerson(t *testing.T) {
	company, _ := NewCompany(1, "Name", "desc", "Old Contact", "phone")
	oldUpdatedAt := company.UpdatedAt()
	time.Sleep(time.Millisecond)

	newContact := "New Contact"
	err := company.UpdateContactPerson(newContact)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if company.ContactPerson() != newContact {
		t.Errorf("Expected contact person %v, got %v", newContact, company.ContactPerson())
	}

	if !company.UpdatedAt().After(oldUpdatedAt) {
		t.Error("Expected updated_at to be updated")
	}
}

func TestCompanyUpdateContactPhone(t *testing.T) {
	company, _ := NewCompany(1, "Name", "desc", "contact", "old phone")
	oldUpdatedAt := company.UpdatedAt()
	time.Sleep(time.Millisecond)

	newPhone := "new phone"
	err := company.UpdateContactPhone(newPhone)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if company.ContactPhone() != newPhone {
		t.Errorf("Expected contact phone %v, got %v", newPhone, company.ContactPhone())
	}

	if !company.UpdatedAt().After(oldUpdatedAt) {
		t.Error("Expected updated_at to be updated")
	}
}

func TestCompanyHasContactInfo(t *testing.T) {
	// 测试有联系人信息
	companyWithContact, _ := NewCompany(1, "Name", "desc", "John Doe", "")
	if !companyWithContact.HasContactInfo() {
		t.Error("Company with contact person should have contact info")
	}

	// 测试有电话信息
	companyWithPhone, _ := NewCompany(1, "Name", "desc", "", "1234567890")
	if !companyWithPhone.HasContactInfo() {
		t.Error("Company with contact phone should have contact info")
	}

	// 测试有完整联系信息
	companyWithBoth, _ := NewCompany(1, "Name", "desc", "John Doe", "1234567890")
	if !companyWithBoth.HasContactInfo() {
		t.Error("Company with both contact info should have contact info")
	}

	// 测试没有联系信息
	companyWithoutContact, _ := NewCompany(1, "Name", "desc", "", "")
	if companyWithoutContact.HasContactInfo() {
		t.Error("Company without contact info should not have contact info")
	}
}