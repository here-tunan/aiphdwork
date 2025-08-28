package entity

import (
	"errors"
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
	jobType      string // full-time, part-time, contract, internship
	level        string // entry, mid, senior, lead
	salaryMin    *int64
	salaryMax    *int64
	location     string
	remote       bool
	tags         []string
	isActive     bool
	expiresAt    *time.Time
	createdAt    time.Time
	updatedAt    time.Time
}

// 职位类型常量
const (
	JobTypeFullTime   = "full-time"
	JobTypePartTime   = "part-time"
	JobTypeContract   = "contract"
	JobTypeInternship = "internship"
)

// 职位级别常量
const (
	JobLevelEntry  = "entry"
	JobLevelMid    = "mid"
	JobLevelSenior = "senior"
	JobLevelLead   = "lead"
)

// 有效职位类型列表
var validJobTypes = map[string]bool{
	JobTypeFullTime:   true,
	JobTypePartTime:   true,
	JobTypeContract:   true,
	JobTypeInternship: true,
}

// 有效职位级别列表
var validJobLevels = map[string]bool{
	JobLevelEntry:  true,
	JobLevelMid:    true,
	JobLevelSenior: true,
	JobLevelLead:   true,
}

// NewJob 创建新职位
func NewJob(companyID int64, title, description, requirements, jobType, level string,
	salaryMin, salaryMax *int64, location string, remote bool, tags []string, expiresAt *time.Time) (*Job, error) {

	title = strings.TrimSpace(title)
	if title == "" {
		return nil, errors.New("job title cannot be empty")
	}

	if len(title) > 255 {
		return nil, errors.New("job title too long (max 255 characters)")
	}

	if description = strings.TrimSpace(description); description == "" {
		return nil, errors.New("job description cannot be empty")
	}

	if requirements = strings.TrimSpace(requirements); requirements == "" {
		return nil, errors.New("job requirements cannot be empty")
	}

	jobType = strings.TrimSpace(strings.ToLower(jobType))
	if !validJobTypes[jobType] {
		return nil, errors.New("invalid job type: must be full-time, part-time, contract, or internship")
	}

	level = strings.TrimSpace(strings.ToLower(level))
	if !validJobLevels[level] {
		return nil, errors.New("invalid job level: must be entry, mid, senior, or lead")
	}

	if salaryMin != nil && *salaryMin < 0 {
		return nil, errors.New("minimum salary cannot be negative")
	}

	if salaryMax != nil && *salaryMax < 0 {
		return nil, errors.New("maximum salary cannot be negative")
	}

	if salaryMin != nil && salaryMax != nil && *salaryMin > *salaryMax {
		return nil, errors.New("minimum salary cannot be greater than maximum salary")
	}

	location = strings.TrimSpace(location)
	if location == "" {
		return nil, errors.New("location cannot be empty")
	}

	if len(location) > 255 {
		return nil, errors.New("location too long (max 255 characters)")
	}

	if expiresAt != nil && expiresAt.Before(time.Now()) {
		return nil, errors.New("expiration time cannot be in the past")
	}

	now := time.Now()

	return &Job{
		companyID:    companyID,
		title:        title,
		description:  description,
		requirements: requirements,
		jobType:      jobType,
		level:        level,
		salaryMin:    salaryMin,
		salaryMax:    salaryMax,
		location:     location,
		remote:       remote,
		tags:         tags,
		isActive:     true, // 默认为活跃状态
		expiresAt:    expiresAt,
		createdAt:    now,
		updatedAt:    now,
	}, nil
}

// NewJobWithID 从数据库加载职位（带ID）
func NewJobWithID(id, companyID int64, title, description, requirements, jobType, level string,
	salaryMin, salaryMax *int64, location string, remote bool, tags []string, isActive bool,
	expiresAt *time.Time, createdAt, updatedAt time.Time) *Job {
	return &Job{
		id:           id,
		companyID:    companyID,
		title:        title,
		description:  description,
		requirements: requirements,
		jobType:      jobType,
		level:        level,
		salaryMin:    salaryMin,
		salaryMax:    salaryMax,
		location:     location,
		remote:       remote,
		tags:         tags,
		isActive:     isActive,
		expiresAt:    expiresAt,
		createdAt:    createdAt,
		updatedAt:    updatedAt,
	}
}

// SetID 设置职位ID（用于数据库插入后设置生成的ID）
func (j *Job) SetID(id int64) {
	j.id = id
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

// Type 获取职位类型
func (j *Job) Type() string {
	return j.jobType
}

// Level 获取职位级别
func (j *Job) Level() string {
	return j.level
}

// SalaryMin 获取最低薪资
func (j *Job) SalaryMin() *int64 {
	return j.salaryMin
}

// SalaryMax 获取最高薪资
func (j *Job) SalaryMax() *int64 {
	return j.salaryMax
}

// Location 获取工作地点
func (j *Job) Location() string {
	return j.location
}

// Remote 获取是否支持远程工作
func (j *Job) Remote() bool {
	return j.remote
}

// Tags 获取职位标签
func (j *Job) Tags() []string {
	return j.tags
}

// IsActive 获取职位是否活跃
func (j *Job) IsActive() bool {
	return j.isActive && (j.expiresAt == nil || j.expiresAt.After(time.Now()))
}

// ExpiresAt 获取过期时间
func (j *Job) ExpiresAt() *time.Time {
	return j.expiresAt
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
func (j *Job) UpdateDescription(description string) error {
	description = strings.TrimSpace(description)
	if description == "" {
		return errors.New("job description cannot be empty")
	}

	j.description = description
	j.updatedAt = time.Now()
	return nil
}

// UpdateRequirements 更新职位要求
func (j *Job) UpdateRequirements(requirements string) error {
	requirements = strings.TrimSpace(requirements)
	if requirements == "" {
		return errors.New("job requirements cannot be empty")
	}

	j.requirements = requirements
	j.updatedAt = time.Now()
	return nil
}

// UpdateType 更新职位类型
func (j *Job) UpdateType(jobType string) error {
	jobType = strings.TrimSpace(strings.ToLower(jobType))
	if !validJobTypes[jobType] {
		return errors.New("invalid job type: must be full-time, part-time, contract, or internship")
	}

	j.jobType = jobType
	j.updatedAt = time.Now()
	return nil
}

// UpdateLevel 更新职位级别
func (j *Job) UpdateLevel(level string) error {
	level = strings.TrimSpace(strings.ToLower(level))
	if !validJobLevels[level] {
		return errors.New("invalid job level: must be entry, mid, senior, or lead")
	}

	j.level = level
	j.updatedAt = time.Now()
	return nil
}

// UpdateSalary 更新薪资范围
func (j *Job) UpdateSalary(salaryMin, salaryMax *int64) error {
	if salaryMin != nil && *salaryMin < 0 {
		return errors.New("minimum salary cannot be negative")
	}

	if salaryMax != nil && *salaryMax < 0 {
		return errors.New("maximum salary cannot be negative")
	}

	if salaryMin != nil && salaryMax != nil && *salaryMin > *salaryMax {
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
	if location == "" {
		return errors.New("location cannot be empty")
	}

	if len(location) > 255 {
		return errors.New("location too long (max 255 characters)")
	}

	j.location = location
	j.updatedAt = time.Now()
	return nil
}

// UpdateRemote 更新远程工作支持
func (j *Job) UpdateRemote(remote bool) {
	j.remote = remote
	j.updatedAt = time.Now()
}

// UpdateTags 更新职位标签
func (j *Job) UpdateTags(tags []string) {
	j.tags = tags
	j.updatedAt = time.Now()
}

// UpdateExpiresAt 更新过期时间
func (j *Job) UpdateExpiresAt(expiresAt *time.Time) error {
	if expiresAt != nil && expiresAt.Before(time.Now()) {
		return errors.New("expiration time cannot be in the past")
	}

	j.expiresAt = expiresAt
	j.updatedAt = time.Now()
	return nil
}

// Activate 激活职位
func (j *Job) Activate() {
	j.isActive = true
	j.updatedAt = time.Now()
}

// Deactivate 停用职位
func (j *Job) Deactivate() {
	j.isActive = false
	j.updatedAt = time.Now()
}

// HasSalaryRange 检查是否设置了薪资范围
func (j *Job) HasSalaryRange() bool {
	return j.salaryMin != nil || j.salaryMax != nil
}

// IsExpired 检查职位是否已过期
func (j *Job) IsExpired() bool {
	return j.expiresAt != nil && j.expiresAt.Before(time.Now())
}

// GetValidJobTypes 返回所有有效职位类型列表
func GetValidJobTypes() []string {
	types := make([]string, 0, len(validJobTypes))
	for jobType := range validJobTypes {
		types = append(types, jobType)
	}
	return types
}

// GetValidJobLevels 返回所有有效职位级别列表
func GetValidJobLevels() []string {
	levels := make([]string, 0, len(validJobLevels))
	for level := range validJobLevels {
		levels = append(levels, level)
	}
	return levels
}
