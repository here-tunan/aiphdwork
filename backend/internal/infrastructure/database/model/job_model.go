package model

import (
	"time"
)

// Job 职位数据模型
type Job struct {
	ID           int64      `xorm:"pk autoincr 'id'" json:"id"`
	CompanyID    int64      `xorm:"bigint notnull index 'company_id'" json:"company_id"`
	Title        string     `xorm:"varchar(255) notnull 'title'" json:"title"`
	Description  string     `xorm:"text 'description'" json:"description"`
	Requirements string     `xorm:"text 'requirements'" json:"requirements"`
	Type         string     `xorm:"varchar(20) notnull 'type'" json:"type"`   // full-time, part-time, contract, internship
	Level        string     `xorm:"varchar(20) notnull 'level'" json:"level"` // entry, mid, senior, lead
	SalaryMin    *int64     `xorm:"bigint null 'salary_min'" json:"salary_min"`
	SalaryMax    *int64     `xorm:"bigint null 'salary_max'" json:"salary_max"`
	Location     string     `xorm:"varchar(255) notnull 'location'" json:"location"`
	Remote       bool       `xorm:"bool default(false) 'remote'" json:"remote"`
	Tags         string     `xorm:"text 'tags'" json:"tags"` // JSON encoded tags
	IsActive     bool       `xorm:"bool default(true) 'is_active'" json:"is_active"`
	ExpiresAt    *time.Time `xorm:"datetime null 'expires_at'" json:"expires_at"`
	CreatedAt    time.Time  `xorm:"datetime created 'created_at'" json:"created_at"`
	UpdatedAt    time.Time  `xorm:"datetime updated 'updated_at'" json:"updated_at"`
}

// TableName 返回表名
func (Job) TableName() string {
	return "jobs"
}
