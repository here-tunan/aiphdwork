package model

import (
	"time"
)

// Company 企业数据模型
type Company struct {
	ID            int64     `xorm:"pk autoincr 'id'" json:"id"`
	UserID        int64     `xorm:"bigint notnull index 'user_id'" json:"user_id"`
	Name          string    `xorm:"varchar(255) notnull 'name'" json:"name"`
	Description   string    `xorm:"text 'description'" json:"description"`
	LogoURL       string    `xorm:"varchar(500) null 'logo_url'" json:"logo_url"`
	ContactPerson string    `xorm:"varchar(100) 'contact_person'" json:"contact_person"`
	ContactPhone  string    `xorm:"varchar(50) 'contact_phone'" json:"contact_phone"`
	Website       string    `xorm:"varchar(255) null 'website'" json:"website"`
	Address       string    `xorm:"varchar(500) null 'address'" json:"address"`
	IsVerified    bool      `xorm:"bool default(false) 'is_verified'" json:"is_verified"`
	CreatedAt     time.Time `xorm:"datetime created 'created_at'" json:"created_at"`
	UpdatedAt     time.Time `xorm:"datetime updated 'updated_at'" json:"updated_at"`
}

// TableName 返回表名
func (Company) TableName() string {
	return "companies"
}