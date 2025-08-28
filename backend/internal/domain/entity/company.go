package entity

import (
	"errors"
	"strings"
	"time"
)

// Company 企业聚合根
type Company struct {
	id            int64
	userID        int64
	name          string
	description   string
	contactPerson string
	contactPhone  string
	createdAt     time.Time
	updatedAt     time.Time
}

// NewCompany 创建新企业
func NewCompany(userID int64, name, description, contactPerson, contactPhone string) (*Company, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("company name cannot be empty")
	}

	if len(name) > 255 {
		return nil, errors.New("company name too long (max 255 characters)")
	}

	contactPerson = strings.TrimSpace(contactPerson)
	if len(contactPerson) > 100 {
		return nil, errors.New("contact person name too long (max 100 characters)")
	}

	contactPhone = strings.TrimSpace(contactPhone)
	if len(contactPhone) > 50 {
		return nil, errors.New("contact phone too long (max 50 characters)")
	}

	now := time.Now()

	return &Company{
		userID:        userID,
		name:          name,
		description:   strings.TrimSpace(description),
		contactPerson: contactPerson,
		contactPhone:  contactPhone,
		createdAt:     now,
		updatedAt:     now,
	}, nil
}

// NewCompanyWithID 从数据库加载企业（带ID）
func NewCompanyWithID(id, userID int64, name, description, contactPerson, contactPhone string,
	createdAt, updatedAt time.Time) *Company {
	return &Company{
		id:            id,
		userID:        userID,
		name:          name,
		description:   description,
		contactPerson: contactPerson,
		contactPhone:  contactPhone,
		createdAt:     createdAt,
		updatedAt:     updatedAt,
	}
}

// ID 获取企业ID
func (c *Company) ID() int64 {
	return c.id
}

// SetID 设置企业ID（用于数据库插入后设置生成的ID）
func (c *Company) SetID(id int64) {
	c.id = id
}

// UserID 获取关联的用户ID
func (c *Company) UserID() int64 {
	return c.userID
}

// Name 获取企业名称
func (c *Company) Name() string {
	return c.name
}

// Description 获取企业描述
func (c *Company) Description() string {
	return c.description
}

// ContactPerson 获取联系人
func (c *Company) ContactPerson() string {
	return c.contactPerson
}

// ContactPhone 获取联系电话
func (c *Company) ContactPhone() string {
	return c.contactPhone
}

// CreatedAt 获取创建时间
func (c *Company) CreatedAt() time.Time {
	return c.createdAt
}

// UpdatedAt 获取更新时间
func (c *Company) UpdatedAt() time.Time {
	return c.updatedAt
}

// UpdateName 更新企业名称
func (c *Company) UpdateName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("company name cannot be empty")
	}

	if len(name) > 255 {
		return errors.New("company name too long (max 255 characters)")
	}

	c.name = name
	c.updatedAt = time.Now()
	return nil
}

// UpdateDescription 更新企业描述
func (c *Company) UpdateDescription(description string) {
	c.description = strings.TrimSpace(description)
	c.updatedAt = time.Now()
}

// UpdateContactPerson 更新联系人
func (c *Company) UpdateContactPerson(contactPerson string) error {
	contactPerson = strings.TrimSpace(contactPerson)
	if len(contactPerson) > 100 {
		return errors.New("contact person name too long (max 100 characters)")
	}

	c.contactPerson = contactPerson
	c.updatedAt = time.Now()
	return nil
}

// UpdateContactPhone 更新联系电话
func (c *Company) UpdateContactPhone(contactPhone string) error {
	contactPhone = strings.TrimSpace(contactPhone)
	if len(contactPhone) > 50 {
		return errors.New("contact phone too long (max 50 characters)")
	}

	c.contactPhone = contactPhone
	c.updatedAt = time.Now()
	return nil
}

// HasContactInfo 检查是否有联系信息
func (c *Company) HasContactInfo() bool {
	return c.contactPerson != "" || c.contactPhone != ""
}
