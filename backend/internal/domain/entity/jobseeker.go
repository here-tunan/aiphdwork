package entity

import (
	"errors"
	"strings"
	"time"
)

// Jobseeker 求职者聚合根
type Jobseeker struct {
	id             int64
	userID         int64
	name           string
	phone          string
	educationLevel string
	bio            string
	createdAt      time.Time
	updatedAt      time.Time
}

// 教育水平常量
const (
	EducationBachelor = "bachelor"
	EducationMaster   = "master"
	EducationPhD      = "phd"
	EducationOther    = "other"
)

// 有效教育水平列表
var validEducationLevels = map[string]bool{
	EducationBachelor: true,
	EducationMaster:   true,
	EducationPhD:      true,
	EducationOther:    true,
}

// NewJobseeker 创建新求职者
func NewJobseeker(userID int64, name, phone, educationLevel, bio string) (*Jobseeker, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("jobseeker name cannot be empty")
	}

	if len(name) > 100 {
		return nil, errors.New("name too long (max 100 characters)")
	}

	phone = strings.TrimSpace(phone)
	if len(phone) > 50 {
		return nil, errors.New("phone number too long (max 50 characters)")
	}

	educationLevel = strings.TrimSpace(strings.ToLower(educationLevel))
	if educationLevel != "" && !validEducationLevels[educationLevel] {
		return nil, errors.New("invalid education level: must be bachelor, master, phd, or other")
	}

	now := time.Now()

	return &Jobseeker{
		userID:         userID,
		name:           name,
		phone:          phone,
		educationLevel: educationLevel,
		bio:            strings.TrimSpace(bio),
		createdAt:      now,
		updatedAt:      now,
	}, nil
}

// NewJobseekerWithID 从数据库加载求职者（带ID）
func NewJobseekerWithID(id, userID int64, name, phone, educationLevel, bio string,
	createdAt, updatedAt time.Time) *Jobseeker {
	return &Jobseeker{
		id:             id,
		userID:         userID,
		name:           name,
		phone:          phone,
		educationLevel: educationLevel,
		bio:            bio,
		createdAt:      createdAt,
		updatedAt:      updatedAt,
	}
}

// ID 获取求职者ID
func (j *Jobseeker) ID() int64 {
	return j.id
}

// SetID 设置求职者ID（用于数据库插入后设置生成的ID）
func (j *Jobseeker) SetID(id int64) {
	j.id = id
}

// UserID 获取关联的用户ID
func (j *Jobseeker) UserID() int64 {
	return j.userID
}

// Name 获取姓名
func (j *Jobseeker) Name() string {
	return j.name
}

// Phone 获取电话
func (j *Jobseeker) Phone() string {
	return j.phone
}

// EducationLevel 获取教育水平
func (j *Jobseeker) EducationLevel() string {
	return j.educationLevel
}

// Bio 获取个人简介
func (j *Jobseeker) Bio() string {
	return j.bio
}

// CreatedAt 获取创建时间
func (j *Jobseeker) CreatedAt() time.Time {
	return j.createdAt
}

// UpdatedAt 获取更新时间
func (j *Jobseeker) UpdatedAt() time.Time {
	return j.updatedAt
}

// UpdateName 更新姓名
func (j *Jobseeker) UpdateName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("jobseeker name cannot be empty")
	}

	if len(name) > 100 {
		return errors.New("name too long (max 100 characters)")
	}

	j.name = name
	j.updatedAt = time.Now()
	return nil
}

// UpdatePhone 更新电话
func (j *Jobseeker) UpdatePhone(phone string) error {
	phone = strings.TrimSpace(phone)
	if len(phone) > 50 {
		return errors.New("phone number too long (max 50 characters)")
	}

	j.phone = phone
	j.updatedAt = time.Now()
	return nil
}

// UpdateEducationLevel 更新教育水平
func (j *Jobseeker) UpdateEducationLevel(educationLevel string) error {
	educationLevel = strings.TrimSpace(strings.ToLower(educationLevel))
	if educationLevel != "" && !validEducationLevels[educationLevel] {
		return errors.New("invalid education level: must be bachelor, master, phd, or other")
	}

	j.educationLevel = educationLevel
	j.updatedAt = time.Now()
	return nil
}

// UpdateBio 更新个人简介
func (j *Jobseeker) UpdateBio(bio string) {
	j.bio = strings.TrimSpace(bio)
	j.updatedAt = time.Now()
}

// IsPhD 检查是否为博士学历
func (j *Jobseeker) IsPhD() bool {
	return j.educationLevel == EducationPhD
}

// HasEducationLevel 检查是否设置了教育水平
func (j *Jobseeker) HasEducationLevel() bool {
	return j.educationLevel != ""
}

// HasContactPhone 检查是否有联系电话
func (j *Jobseeker) HasContactPhone() bool {
	return j.phone != ""
}

// GetValidEducationLevels 返回所有有效教育水平列表
func GetValidEducationLevels() []string {
	levels := make([]string, 0, len(validEducationLevels))
	for level := range validEducationLevels {
		levels = append(levels, level)
	}
	return levels
}
