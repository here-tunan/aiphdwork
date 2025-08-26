package model

import (
	"time"
)

// Job 职位数据模型
type Job struct {
	ID          int64     `xorm:"pk autoincr 'id'" json:"id"`
	CompanyID   int64     `xorm:"bigint notnull index 'company_id'" json:"company_id"`
	Title       string    `xorm:"varchar(255) notnull 'title'" json:"title"`
	Description string    `xorm:"text 'description'" json:"description"`
	Requirements string   `xorm:"text 'requirements'" json:"requirements"`
	SalaryMin   int       `xorm:"int 'salary_min'" json:"salary_min"`
	SalaryMax   int       `xorm:"int 'salary_max'" json:"salary_max"`
	Location    string    `xorm:"varchar(255) 'location'" json:"location"`
	Status      string    `xorm:"varchar(20) default('active') 'status'" json:"status"`
	ViewCount   int       `xorm:"int default(0) 'view_count'" json:"view_count"`
	CreatedAt   time.Time `xorm:"datetime created 'created_at'" json:"created_at"`
	UpdatedAt   time.Time `xorm:"datetime updated 'updated_at'" json:"updated_at"`
}

// TableName 返回表名
func (Job) TableName() string {
	return "jobs"
}