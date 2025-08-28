package model

import (
	"time"
)

// Application 申请记录数据模型
type Application struct {
	ID          int64     `xorm:"pk autoincr 'id'" json:"id"`
	JobID       int64     `xorm:"bigint notnull index 'job_id'" json:"job_id"`
	JobseekerID int64     `xorm:"bigint notnull index 'jobseeker_id'" json:"jobseeker_id"`
	Status      string    `xorm:"varchar(20) default('pending') 'status'" json:"status"`
	CoverLetter string    `xorm:"text 'cover_letter'" json:"cover_letter"`
	ResumeURL   string    `xorm:"varchar(500) 'resume_url'" json:"resume_url"`
	Notes       string    `xorm:"text 'notes'" json:"notes"`
	AppliedAt   time.Time `xorm:"datetime created 'applied_at'" json:"applied_at"`
	UpdatedAt   time.Time `xorm:"datetime updated 'updated_at'" json:"updated_at"`
}

// TableName 返回表名
func (Application) TableName() string {
	return "applications"
}
