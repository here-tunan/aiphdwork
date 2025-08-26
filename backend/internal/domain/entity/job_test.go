package entity

import (
	"strings"
	"testing"
	"time"
)

func TestNewJob(t *testing.T) {
	companyID := int64(1)
	title := "Software Engineer"
	description := "Great opportunity"
	requirements := "PhD in Computer Science"
	salaryMin := 80000
	salaryMax := 120000
	location := "San Francisco"

	job, err := NewJob(companyID, title, description, requirements, salaryMin, salaryMax, location)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if job == nil {
		t.Fatal("Expected job to be created, got nil")
	}

	if job.CompanyID() != companyID {
		t.Errorf("Expected company ID %v, got %v", companyID, job.CompanyID())
	}

	if job.Title() != title {
		t.Errorf("Expected title %v, got %v", title, job.Title())
	}

	if job.Description() != description {
		t.Errorf("Expected description %v, got %v", description, job.Description())
	}

	if job.Requirements() != requirements {
		t.Errorf("Expected requirements %v, got %v", requirements, job.Requirements())
	}

	if job.SalaryMin() != salaryMin {
		t.Errorf("Expected salary min %v, got %v", salaryMin, job.SalaryMin())
	}

	if job.SalaryMax() != salaryMax {
		t.Errorf("Expected salary max %v, got %v", salaryMax, job.SalaryMax())
	}

	if job.Location() != location {
		t.Errorf("Expected location %v, got %v", location, job.Location())
	}

	if job.Status() != JobStatusActive {
		t.Errorf("Expected status %v, got %v", JobStatusActive, job.Status())
	}

	if job.ViewCount() != 0 {
		t.Errorf("Expected view count to be 0, got %v", job.ViewCount())
	}

	if job.ID() != 0 {
		t.Errorf("Expected ID to be 0 for new job, got %v", job.ID())
	}
}

func TestNewJobWithEmptyTitle(t *testing.T) {
	_, err := NewJob(1, "", "description", "requirements", 50000, 80000, "location")

	if err == nil {
		t.Error("Expected error for empty title, got nil")
	}

	if err.Error() != "job title cannot be empty" {
		t.Errorf("Expected specific error message, got %v", err.Error())
	}
}

func TestNewJobWithLongTitle(t *testing.T) {
	longTitle := strings.Repeat("a", 256) // 超过255字符限制
	_, err := NewJob(1, longTitle, "description", "requirements", 50000, 80000, "location")

	if err == nil {
		t.Error("Expected error for long title, got nil")
	}

	if err.Error() != "job title too long (max 255 characters)" {
		t.Errorf("Expected specific error message, got %v", err.Error())
	}
}

func TestNewJobWithNegativeSalary(t *testing.T) {
	// 测试负的最低薪资
	_, err := NewJob(1, "title", "desc", "req", -1000, 80000, "location")
	if err == nil {
		t.Error("Expected error for negative minimum salary, got nil")
	}

	// 测试负的最高薪资
	_, err = NewJob(1, "title", "desc", "req", 50000, -1000, "location")
	if err == nil {
		t.Error("Expected error for negative maximum salary, got nil")
	}
}

func TestNewJobWithInvalidSalaryRange(t *testing.T) {
	_, err := NewJob(1, "title", "desc", "req", 80000, 50000, "location")

	if err == nil {
		t.Error("Expected error for invalid salary range, got nil")
	}

	if err.Error() != "minimum salary cannot be greater than maximum salary" {
		t.Errorf("Expected specific error message, got %v", err.Error())
	}
}

func TestNewJobWithLongLocation(t *testing.T) {
	longLocation := strings.Repeat("a", 256) // 超过255字符限制
	_, err := NewJob(1, "title", "desc", "req", 50000, 80000, longLocation)

	if err == nil {
		t.Error("Expected error for long location, got nil")
	}

	if err.Error() != "location too long (max 255 characters)" {
		t.Errorf("Expected specific error message, got %v", err.Error())
	}
}

func TestNewJobWithID(t *testing.T) {
	id := int64(123)
	companyID := int64(456)
	title := "Software Engineer"
	viewCount := 10
	now := time.Now()

	job := NewJobWithID(id, companyID, title, "desc", "req", 50000, 80000, 
		"location", JobStatusActive, viewCount, now, now)

	if job.ID() != id {
		t.Errorf("Expected ID %v, got %v", id, job.ID())
	}

	if job.CompanyID() != companyID {
		t.Errorf("Expected company ID %v, got %v", companyID, job.CompanyID())
	}

	if job.ViewCount() != viewCount {
		t.Errorf("Expected view count %v, got %v", viewCount, job.ViewCount())
	}

	if !job.CreatedAt().Equal(now) {
		t.Errorf("Expected created at %v, got %v", now, job.CreatedAt())
	}
}

func TestJobUpdateTitle(t *testing.T) {
	job, _ := NewJob(1, "Old Title", "desc", "req", 50000, 80000, "location")
	oldUpdatedAt := job.UpdatedAt()
	time.Sleep(time.Millisecond)

	newTitle := "New Title"
	err := job.UpdateTitle(newTitle)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if job.Title() != newTitle {
		t.Errorf("Expected title %v, got %v", newTitle, job.Title())
	}

	if !job.UpdatedAt().After(oldUpdatedAt) {
		t.Error("Expected updated_at to be updated")
	}
}

func TestJobUpdateDescription(t *testing.T) {
	job, _ := NewJob(1, "title", "Old Description", "req", 50000, 80000, "location")
	oldUpdatedAt := job.UpdatedAt()
	time.Sleep(time.Millisecond)

	newDescription := "New Description"
	job.UpdateDescription(newDescription)

	if job.Description() != newDescription {
		t.Errorf("Expected description %v, got %v", newDescription, job.Description())
	}

	if !job.UpdatedAt().After(oldUpdatedAt) {
		t.Error("Expected updated_at to be updated")
	}
}

func TestJobUpdateSalary(t *testing.T) {
	job, _ := NewJob(1, "title", "desc", "req", 50000, 80000, "location")
	oldUpdatedAt := job.UpdatedAt()
	time.Sleep(time.Millisecond)

	newMin := 60000
	newMax := 90000
	err := job.UpdateSalary(newMin, newMax)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if job.SalaryMin() != newMin {
		t.Errorf("Expected salary min %v, got %v", newMin, job.SalaryMin())
	}

	if job.SalaryMax() != newMax {
		t.Errorf("Expected salary max %v, got %v", newMax, job.SalaryMax())
	}

	if !job.UpdatedAt().After(oldUpdatedAt) {
		t.Error("Expected updated_at to be updated")
	}
}

func TestJobUpdateStatus(t *testing.T) {
	job, _ := NewJob(1, "title", "desc", "req", 50000, 80000, "location")

	err := job.UpdateStatus("inactive")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if job.Status() != JobStatusInactive {
		t.Errorf("Expected status %v, got %v", JobStatusInactive, job.Status())
	}

	// 测试无效状态
	err = job.UpdateStatus("invalid")
	if err == nil {
		t.Error("Expected error for invalid status, got nil")
	}
}

func TestJobIncrementViewCount(t *testing.T) {
	job, _ := NewJob(1, "title", "desc", "req", 50000, 80000, "location")
	oldViewCount := job.ViewCount()
	oldUpdatedAt := job.UpdatedAt()
	time.Sleep(time.Millisecond)

	job.IncrementViewCount()

	if job.ViewCount() != oldViewCount+1 {
		t.Errorf("Expected view count %v, got %v", oldViewCount+1, job.ViewCount())
	}

	if !job.UpdatedAt().After(oldUpdatedAt) {
		t.Error("Expected updated_at to be updated")
	}
}

func TestJobStatusMethods(t *testing.T) {
	job, _ := NewJob(1, "title", "desc", "req", 50000, 80000, "location")

	// 测试默认状态为active
	if !job.IsActive() {
		t.Error("New job should be active by default")
	}

	// 测试停用
	job.Deactivate()
	if !job.IsInactive() {
		t.Error("Job should be inactive after deactivate")
	}
	if job.IsActive() {
		t.Error("Job should not be active after deactivate")
	}

	// 测试关闭
	job.Close()
	if !job.IsClosed() {
		t.Error("Job should be closed after close")
	}
	if job.IsActive() || job.IsInactive() {
		t.Error("Job should not be active or inactive after close")
	}

	// 测试激活
	job.Activate()
	if !job.IsActive() {
		t.Error("Job should be active after activate")
	}
}

func TestJobHasSalaryRange(t *testing.T) {
	// 测试有薪资范围
	jobWithSalary, _ := NewJob(1, "title", "desc", "req", 50000, 80000, "location")
	if !jobWithSalary.HasSalaryRange() {
		t.Error("Job with salary range should return true for HasSalaryRange()")
	}

	// 测试只有最低薪资
	jobWithMinSalary, _ := NewJob(1, "title", "desc", "req", 50000, 0, "location")
	if !jobWithMinSalary.HasSalaryRange() {
		t.Error("Job with min salary should return true for HasSalaryRange()")
	}

	// 测试没有薪资
	jobWithoutSalary, _ := NewJob(1, "title", "desc", "req", 0, 0, "location")
	if jobWithoutSalary.HasSalaryRange() {
		t.Error("Job without salary should return false for HasSalaryRange()")
	}
}

func TestJobGetSalaryRangeString(t *testing.T) {
	// 测试完整薪资范围
	jobWithRange, _ := NewJob(1, "title", "desc", "req", 50000, 80000, "location")
	expected := "50000 - 80000"
	if jobWithRange.GetSalaryRangeString() != expected {
		t.Errorf("Expected %v, got %v", expected, jobWithRange.GetSalaryRangeString())
	}

	// 测试只有最低薪资
	jobWithMin, _ := NewJob(1, "title", "desc", "req", 50000, 0, "location")
	expected = "50000+"
	if jobWithMin.GetSalaryRangeString() != expected {
		t.Errorf("Expected %v, got %v", expected, jobWithMin.GetSalaryRangeString())
	}

	// 测试只有最高薪资
	jobWithMax, _ := NewJob(1, "title", "desc", "req", 0, 80000, "location")
	expected = "不超过80000"
	if jobWithMax.GetSalaryRangeString() != expected {
		t.Errorf("Expected %v, got %v", expected, jobWithMax.GetSalaryRangeString())
	}

	// 测试没有薪资
	jobWithoutSalary, _ := NewJob(1, "title", "desc", "req", 0, 0, "location")
	expected = "薪资面议"
	if jobWithoutSalary.GetSalaryRangeString() != expected {
		t.Errorf("Expected %v, got %v", expected, jobWithoutSalary.GetSalaryRangeString())
	}
}

func TestGetValidJobStatuses(t *testing.T) {
	statuses := GetValidJobStatuses()

	expectedStatuses := map[string]bool{
		"active":   true,
		"inactive": true,
		"closed":   true,
	}

	if len(statuses) != len(expectedStatuses) {
		t.Errorf("Expected %d job statuses, got %d", len(expectedStatuses), len(statuses))
	}

	for _, status := range statuses {
		if !expectedStatuses[status] {
			t.Errorf("Unexpected job status: %v", status)
		}
	}
}