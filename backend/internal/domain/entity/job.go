package entity

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Job 职位聚合根
type Job struct {
	id           int64
	companyID    int64
	title        string
	description  string
	requirements string
	salaryMin    int
	salaryMax    int
	location     string
	status       string
	viewCount    int
	createdAt    time.Time
	updatedAt    time.Time
}

// 职位状态常量
const (
	JobStatusActive   = "active"
	JobStatusInactive = "inactive"
	JobStatusClosed   = "closed"
)

// 有效职位状态列表
var validJobStatuses = map[string]bool{
	JobStatusActive:   true,
	JobStatusInactive: true,
	JobStatusClosed:   true,
}

// NewJob 创建新职位
func NewJob(companyID int64, title, description, requirements string, 
	salaryMin, salaryMax int, location string) (*Job, error) {
	
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, errors.New("job title cannot be empty")
	}

	if len(title) > 255 {
		return nil, errors.New("job title too long (max 255 characters)")
	}

	if salaryMin < 0 {
		return nil, errors.New("minimum salary cannot be negative")
	}

	if salaryMax < 0 {
		return nil, errors.New("maximum salary cannot be negative")
	}

	if salaryMin > 0 && salaryMax > 0 && salaryMin > salaryMax {
		return nil, errors.New("minimum salary cannot be greater than maximum salary")
	}

	location = strings.TrimSpace(location)
	if len(location) > 255 {
		return nil, errors.New("location too long (max 255 characters)")
	}

	now := time.Now()
	
	return &Job{
		companyID:    companyID,
		title:        title,
		description:  strings.TrimSpace(description),
		requirements: strings.TrimSpace(requirements),
		salaryMin:    salaryMin,
		salaryMax:    salaryMax,
		location:     location,
		status:       JobStatusActive, // 默认为活跃状态
		viewCount:    0,
		createdAt:    now,
		updatedAt:    now,
	}, nil
}

// NewJobWithID 从数据库加载职位（带ID）
func NewJobWithID(id, companyID int64, title, description, requirements string,
	salaryMin, salaryMax int, location, status string, viewCount int,
	createdAt, updatedAt time.Time) *Job {
	return &Job{
		id:           id,
		companyID:    companyID,
		title:        title,
		description:  description,
		requirements: requirements,
		salaryMin:    salaryMin,
		salaryMax:    salaryMax,
		location:     location,
		status:       status,
		viewCount:    viewCount,
		createdAt:    createdAt,
		updatedAt:    updatedAt,
	}
}

// ID 获取职位ID
func (j *Job) ID() int64 {
	return j.id
}

// CompanyID 获取企业ID
func (j *Job) CompanyID() int64 {
	return j.companyID
}

// Title 获取职位标题
func (j *Job) Title() string {
	return j.title
}

// Description 获取职位描述
func (j *Job) Description() string {
	return j.description
}

// Requirements 获取职位要求
func (j *Job) Requirements() string {
	return j.requirements
}

// SalaryMin 获取最低薪资
func (j *Job) SalaryMin() int {
	return j.salaryMin
}

// SalaryMax 获取最高薪资
func (j *Job) SalaryMax() int {
	return j.salaryMax
}

// Location 获取工作地点
func (j *Job) Location() string {
	return j.location
}

// Status 获取职位状态
func (j *Job) Status() string {
	return j.status
}

// ViewCount 获取浏览次数
func (j *Job) ViewCount() int {
	return j.viewCount
}

// CreatedAt 获取创建时间
func (j *Job) CreatedAt() time.Time {
	return j.createdAt
}

// UpdatedAt 获取更新时间
func (j *Job) UpdatedAt() time.Time {
	return j.updatedAt
}

// UpdateTitle 更新职位标题
func (j *Job) UpdateTitle(title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return errors.New("job title cannot be empty")
	}

	if len(title) > 255 {
		return errors.New("job title too long (max 255 characters)")
	}

	j.title = title
	j.updatedAt = time.Now()
	return nil
}

// UpdateDescription 更新职位描述
func (j *Job) UpdateDescription(description string) {
	j.description = strings.TrimSpace(description)
	j.updatedAt = time.Now()
}

// UpdateRequirements 更新职位要求
func (j *Job) UpdateRequirements(requirements string) {
	j.requirements = strings.TrimSpace(requirements)
	j.updatedAt = time.Now()
}

// UpdateSalary 更新薪资范围
func (j *Job) UpdateSalary(salaryMin, salaryMax int) error {
	if salaryMin < 0 {
		return errors.New("minimum salary cannot be negative")
	}

	if salaryMax < 0 {
		return errors.New("maximum salary cannot be negative")
	}

	if salaryMin > 0 && salaryMax > 0 && salaryMin > salaryMax {
		return errors.New("minimum salary cannot be greater than maximum salary")
	}

	j.salaryMin = salaryMin
	j.salaryMax = salaryMax
	j.updatedAt = time.Now()
	return nil
}

// UpdateLocation 更新工作地点
func (j *Job) UpdateLocation(location string) error {
	location = strings.TrimSpace(location)
	if len(location) > 255 {
		return errors.New("location too long (max 255 characters)")
	}

	j.location = location
	j.updatedAt = time.Now()
	return nil
}

// UpdateStatus 更新职位状态
func (j *Job) UpdateStatus(status string) error {
	status = strings.TrimSpace(strings.ToLower(status))
	if !validJobStatuses[status] {
		return errors.New("invalid job status: must be active, inactive, or closed")
	}

	j.status = status
	j.updatedAt = time.Now()
	return nil
}

// IncrementViewCount 增加浏览次数
func (j *Job) IncrementViewCount() {
	j.viewCount++
	j.updatedAt = time.Now()
}

// Activate 激活职位
func (j *Job) Activate() {
	j.status = JobStatusActive
	j.updatedAt = time.Now()
}

// Deactivate 停用职位
func (j *Job) Deactivate() {
	j.status = JobStatusInactive
	j.updatedAt = time.Now()
}

// Close 关闭职位
func (j *Job) Close() {
	j.status = JobStatusClosed
	j.updatedAt = time.Now()
}

// IsActive 检查职位是否活跃
func (j *Job) IsActive() bool {
	return j.status == JobStatusActive
}

// IsInactive 检查职位是否停用
func (j *Job) IsInactive() bool {
	return j.status == JobStatusInactive
}

// IsClosed 检查职位是否关闭
func (j *Job) IsClosed() bool {
	return j.status == JobStatusClosed
}

// HasSalaryRange 检查是否设置了薪资范围
func (j *Job) HasSalaryRange() bool {
	return j.salaryMin > 0 || j.salaryMax > 0
}

// GetSalaryRangeString 获取薪资范围字符串表示
func (j *Job) GetSalaryRangeString() string {
	if j.salaryMin == 0 && j.salaryMax == 0 {
		return "薪资面议"
	}
	
	if j.salaryMin > 0 && j.salaryMax > 0 {
		return fmt.Sprintf("%d - %d", j.salaryMin, j.salaryMax)
	}
	
	if j.salaryMin > 0 {
		return fmt.Sprintf("%d+", j.salaryMin)
	}
	
	return fmt.Sprintf("不超过%d", j.salaryMax)
}

// GetValidJobStatuses 返回所有有效职位状态列表
func GetValidJobStatuses() []string {
	statuses := make([]string, 0, len(validJobStatuses))
	for status := range validJobStatuses {
		statuses = append(statuses, status)
	}
	return statuses
}