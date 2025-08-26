package model

import (
	"time"
)

// Jobseeker 求职者数据模型
type Jobseeker struct {
	ID             int64     `xorm:"pk autoincr 'id'" json:"id"`
	UserID         int64     `xorm:"bigint notnull index 'user_id'" json:"user_id"`
	Name           string    `xorm:"varchar(100) notnull 'name'" json:"name"`
	Phone          string    `xorm:"varchar(50) 'phone'" json:"phone"`
	AvatarURL      string    `xorm:"varchar(500) null 'avatar_url'" json:"avatar_url"`
	EducationLevel string    `xorm:"varchar(50) 'education_level'" json:"education_level"`
	Bio            string    `xorm:"text 'bio'" json:"bio"`
	ResumeURL      string    `xorm:"varchar(500) null 'resume_url'" json:"resume_url"`
	CreatedAt      time.Time `xorm:"datetime created 'created_at'" json:"created_at"`
	UpdatedAt      time.Time `xorm:"datetime updated 'updated_at'" json:"updated_at"`
}

// TableName 返回表名
func (Jobseeker) TableName() string {
	return "jobseekers"
}