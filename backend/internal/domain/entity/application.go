package entity

import (
	"errors"
	"strings"
	"time"
)

// Application 申请聚合根
type Application struct {
	id          int64
	jobID       int64
	jobseekerID int64
	status      string
	coverLetter string
	resumeURL   string
	notes       string
	appliedAt   time.Time
	updatedAt   time.Time
}

// 申请状态常量
const (
	ApplicationStatusPending   = "pending"
	ApplicationStatusReviewed  = "reviewed"
	ApplicationStatusAccepted  = "accepted"
	ApplicationStatusRejected  = "rejected"
	ApplicationStatusWithdrawn = "withdrawn"
)

// 有效申请状态列表
var validApplicationStatuses = map[string]bool{
	ApplicationStatusPending:   true,
	ApplicationStatusReviewed:  true,
	ApplicationStatusAccepted:  true,
	ApplicationStatusRejected:  true,
	ApplicationStatusWithdrawn: true,
}

// NewApplication 创建新申请
func NewApplication(jobID, jobseekerID int64, coverLetter, resumeURL string) (*Application, error) {
	if jobID <= 0 {
		return nil, errors.New("job ID must be positive")
	}

	if jobseekerID <= 0 {
		return nil, errors.New("jobseeker ID must be positive")
	}

	now := time.Now()

	return &Application{
		jobID:       jobID,
		jobseekerID: jobseekerID,
		status:      ApplicationStatusPending, // 默认为待处理状态
		coverLetter: strings.TrimSpace(coverLetter),
		resumeURL:   strings.TrimSpace(resumeURL),
		appliedAt:   now,
		updatedAt:   now,
	}, nil
}

// NewApplicationWithID 从数据库加载申请（带ID）
func NewApplicationWithID(id, jobID, jobseekerID int64, status, coverLetter, resumeURL, notes string,
	appliedAt, updatedAt time.Time) *Application {
	return &Application{
		id:          id,
		jobID:       jobID,
		jobseekerID: jobseekerID,
		status:      status,
		coverLetter: coverLetter,
		resumeURL:   resumeURL,
		notes:       notes,
		appliedAt:   appliedAt,
		updatedAt:   updatedAt,
	}
}

// ID 获取申请ID
func (a *Application) ID() int64 {
	return a.id
}

// SetID 设置申请ID（用于数据库插入后设置生成的ID）
func (a *Application) SetID(id int64) {
	a.id = id
}

// JobID 获取职位ID
func (a *Application) JobID() int64 {
	return a.jobID
}

// JobseekerID 获取求职者ID
func (a *Application) JobseekerID() int64 {
	return a.jobseekerID
}

// Status 获取申请状态
func (a *Application) Status() string {
	return a.status
}

// CoverLetter 获取求职信
func (a *Application) CoverLetter() string {
	return a.coverLetter
}

// ResumeURL 获取简历URL
func (a *Application) ResumeURL() string {
	return a.resumeURL
}

// Notes 获取申请备注
func (a *Application) Notes() string {
	return a.notes
}

// AppliedAt 获取申请时间
func (a *Application) AppliedAt() time.Time {
	return a.appliedAt
}

// UpdatedAt 获取更新时间
func (a *Application) UpdatedAt() time.Time {
	return a.updatedAt
}

// UpdateCoverLetter 更新求职信
func (a *Application) UpdateCoverLetter(coverLetter string) {
	a.coverLetter = strings.TrimSpace(coverLetter)
	a.updatedAt = time.Now()
}

// UpdateResumeURL 更新简历URL
func (a *Application) UpdateResumeURL(resumeURL string) {
	a.resumeURL = strings.TrimSpace(resumeURL)
	a.updatedAt = time.Now()
}

// UpdateNotes 更新申请备注
func (a *Application) UpdateNotes(notes string) {
	a.notes = strings.TrimSpace(notes)
	a.updatedAt = time.Now()
}

// UpdateStatus 更新申请状态
func (a *Application) UpdateStatus(status string) error {
	status = strings.TrimSpace(strings.ToLower(status))
	if !validApplicationStatuses[status] {
		return errors.New("invalid application status: must be pending, reviewed, accepted, rejected, or withdrawn")
	}

	a.status = status
	a.updatedAt = time.Now()
	return nil
}

// MarkAsReviewed 标记为已查看
func (a *Application) MarkAsReviewed() {
	a.status = ApplicationStatusReviewed
	a.updatedAt = time.Now()
}

// Accept 接受申请
func (a *Application) Accept() {
	a.status = ApplicationStatusAccepted
	a.updatedAt = time.Now()
}

// Reject 拒绝申请
func (a *Application) Reject() {
	a.status = ApplicationStatusRejected
	a.updatedAt = time.Now()
}

// Withdraw 撤回申请
func (a *Application) Withdraw() error {
	// 只有待处理或已查看的申请可以撤回
	if a.status != ApplicationStatusPending && a.status != ApplicationStatusReviewed {
		return errors.New("only pending or reviewed applications can be withdrawn")
	}

	a.status = ApplicationStatusWithdrawn
	a.updatedAt = time.Now()
	return nil
}

// IsPending 检查是否为待处理状态
func (a *Application) IsPending() bool {
	return a.status == ApplicationStatusPending
}

// IsReviewed 检查是否为已查看状态
func (a *Application) IsReviewed() bool {
	return a.status == ApplicationStatusReviewed
}

// IsAccepted 检查是否为已接受状态
func (a *Application) IsAccepted() bool {
	return a.status == ApplicationStatusAccepted
}

// IsRejected 检查是否为已拒绝状态
func (a *Application) IsRejected() bool {
	return a.status == ApplicationStatusRejected
}

// IsWithdrawn 检查是否为已撤回状态
func (a *Application) IsWithdrawn() bool {
	return a.status == ApplicationStatusWithdrawn
}

// IsProcessed 检查是否已处理完成（接受、拒绝或撤回）
func (a *Application) IsProcessed() bool {
	return a.IsAccepted() || a.IsRejected() || a.IsWithdrawn()
}

// CanBeWithdrawn 检查是否可以撤回
func (a *Application) CanBeWithdrawn() bool {
	return a.IsPending() || a.IsReviewed()
}

// HasNotes 检查是否有申请备注
func (a *Application) HasNotes() bool {
	return a.notes != ""
}

// GetValidApplicationStatuses 返回所有有效申请状态列表
func GetValidApplicationStatuses() []string {
	statuses := make([]string, 0, len(validApplicationStatuses))
	for status := range validApplicationStatuses {
		statuses = append(statuses, status)
	}
	return statuses
}
