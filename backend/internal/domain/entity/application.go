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
	message     string
	appliedAt   time.Time
	updatedAt   time.Time
}

// 申请状态常量
const (
	ApplicationStatusPending  = "pending"
	ApplicationStatusReviewed = "reviewed"
	ApplicationStatusAccepted = "accepted"
	ApplicationStatusRejected = "rejected"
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
func NewApplication(jobID, jobseekerID int64, message string) (*Application, error) {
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
		message:     strings.TrimSpace(message),
		appliedAt:   now,
		updatedAt:   now,
	}, nil
}

// NewApplicationWithID 从数据库加载申请（带ID）
func NewApplicationWithID(id, jobID, jobseekerID int64, status, message string, 
	appliedAt, updatedAt time.Time) *Application {
	return &Application{
		id:          id,
		jobID:       jobID,
		jobseekerID: jobseekerID,
		status:      status,
		message:     message,
		appliedAt:   appliedAt,
		updatedAt:   updatedAt,
	}
}

// ID 获取申请ID
func (a *Application) ID() int64 {
	return a.id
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

// Message 获取申请留言
func (a *Application) Message() string {
	return a.message
}

// AppliedAt 获取申请时间
func (a *Application) AppliedAt() time.Time {
	return a.appliedAt
}

// UpdatedAt 获取更新时间
func (a *Application) UpdatedAt() time.Time {
	return a.updatedAt
}

// UpdateMessage 更新申请留言
func (a *Application) UpdateMessage(message string) {
	a.message = strings.TrimSpace(message)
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

// HasMessage 检查是否有申请留言
func (a *Application) HasMessage() bool {
	return a.message != ""
}

// GetValidApplicationStatuses 返回所有有效申请状态列表
func GetValidApplicationStatuses() []string {
	statuses := make([]string, 0, len(validApplicationStatuses))
	for status := range validApplicationStatuses {
		statuses = append(statuses, status)
	}
	return statuses
}