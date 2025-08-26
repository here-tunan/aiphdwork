package entity

import (
	"testing"
	"time"
)

func TestNewApplication(t *testing.T) {
	jobID := int64(1)
	jobseekerID := int64(2)
	message := "I am very interested in this position"

	application, err := NewApplication(jobID, jobseekerID, message)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if application == nil {
		t.Fatal("Expected application to be created, got nil")
	}

	if application.JobID() != jobID {
		t.Errorf("Expected job ID %v, got %v", jobID, application.JobID())
	}

	if application.JobseekerID() != jobseekerID {
		t.Errorf("Expected jobseeker ID %v, got %v", jobseekerID, application.JobseekerID())
	}

	if application.Message() != message {
		t.Errorf("Expected message %v, got %v", message, application.Message())
	}

	if application.Status() != ApplicationStatusPending {
		t.Errorf("Expected status %v, got %v", ApplicationStatusPending, application.Status())
	}

	if application.ID() != 0 {
		t.Errorf("Expected ID to be 0 for new application, got %v", application.ID())
	}
}

func TestNewApplicationWithInvalidJobID(t *testing.T) {
	_, err := NewApplication(0, 1, "message")

	if err == nil {
		t.Error("Expected error for invalid job ID, got nil")
	}

	if err.Error() != "job ID must be positive" {
		t.Errorf("Expected specific error message, got %v", err.Error())
	}

	_, err = NewApplication(-1, 1, "message")

	if err == nil {
		t.Error("Expected error for negative job ID, got nil")
	}
}

func TestNewApplicationWithInvalidJobseekerID(t *testing.T) {
	_, err := NewApplication(1, 0, "message")

	if err == nil {
		t.Error("Expected error for invalid jobseeker ID, got nil")
	}

	if err.Error() != "jobseeker ID must be positive" {
		t.Errorf("Expected specific error message, got %v", err.Error())
	}

	_, err = NewApplication(1, -1, "message")

	if err == nil {
		t.Error("Expected error for negative jobseeker ID, got nil")
	}
}

func TestNewApplicationWithID(t *testing.T) {
	id := int64(123)
	jobID := int64(456)
	jobseekerID := int64(789)
	status := ApplicationStatusReviewed
	message := "test message"
	now := time.Now()

	application := NewApplicationWithID(id, jobID, jobseekerID, status, message, now, now)

	if application.ID() != id {
		t.Errorf("Expected ID %v, got %v", id, application.ID())
	}

	if application.Status() != status {
		t.Errorf("Expected status %v, got %v", status, application.Status())
	}

	if !application.AppliedAt().Equal(now) {
		t.Errorf("Expected applied at %v, got %v", now, application.AppliedAt())
	}
}

func TestApplicationUpdateMessage(t *testing.T) {
	application, _ := NewApplication(1, 2, "old message")
	oldUpdatedAt := application.UpdatedAt()
	time.Sleep(time.Millisecond)

	newMessage := "new message"
	application.UpdateMessage(newMessage)

	if application.Message() != newMessage {
		t.Errorf("Expected message %v, got %v", newMessage, application.Message())
	}

	if !application.UpdatedAt().After(oldUpdatedAt) {
		t.Error("Expected updated_at to be updated")
	}
}

func TestApplicationUpdateStatus(t *testing.T) {
	application, _ := NewApplication(1, 2, "message")

	err := application.UpdateStatus("reviewed")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if application.Status() != ApplicationStatusReviewed {
		t.Errorf("Expected status %v, got %v", ApplicationStatusReviewed, application.Status())
	}

	// 测试无效状态
	err = application.UpdateStatus("invalid")
	if err == nil {
		t.Error("Expected error for invalid status, got nil")
	}
}

func TestApplicationMarkAsReviewed(t *testing.T) {
	application, _ := NewApplication(1, 2, "message")
	oldUpdatedAt := application.UpdatedAt()
	time.Sleep(time.Millisecond)

	application.MarkAsReviewed()

	if application.Status() != ApplicationStatusReviewed {
		t.Errorf("Expected status %v, got %v", ApplicationStatusReviewed, application.Status())
	}

	if !application.UpdatedAt().After(oldUpdatedAt) {
		t.Error("Expected updated_at to be updated")
	}
}

func TestApplicationAccept(t *testing.T) {
	application, _ := NewApplication(1, 2, "message")
	oldUpdatedAt := application.UpdatedAt()
	time.Sleep(time.Millisecond)

	application.Accept()

	if application.Status() != ApplicationStatusAccepted {
		t.Errorf("Expected status %v, got %v", ApplicationStatusAccepted, application.Status())
	}

	if !application.UpdatedAt().After(oldUpdatedAt) {
		t.Error("Expected updated_at to be updated")
	}
}

func TestApplicationReject(t *testing.T) {
	application, _ := NewApplication(1, 2, "message")
	oldUpdatedAt := application.UpdatedAt()
	time.Sleep(time.Millisecond)

	application.Reject()

	if application.Status() != ApplicationStatusRejected {
		t.Errorf("Expected status %v, got %v", ApplicationStatusRejected, application.Status())
	}

	if !application.UpdatedAt().After(oldUpdatedAt) {
		t.Error("Expected updated_at to be updated")
	}
}

func TestApplicationWithdraw(t *testing.T) {
	application, _ := NewApplication(1, 2, "message")

	// 测试从pending状态撤回
	err := application.Withdraw()
	if err != nil {
		t.Errorf("Expected no error for withdrawing pending application, got %v", err)
	}

	if application.Status() != ApplicationStatusWithdrawn {
		t.Errorf("Expected status %v, got %v", ApplicationStatusWithdrawn, application.Status())
	}

	// 测试从已接受状态撤回（应该失败）
	application.Accept()
	err = application.Withdraw()
	if err == nil {
		t.Error("Expected error for withdrawing accepted application, got nil")
	}

	if err.Error() != "only pending or reviewed applications can be withdrawn" {
		t.Errorf("Expected specific error message, got %v", err.Error())
	}
}

func TestApplicationStatusCheckers(t *testing.T) {
	application, _ := NewApplication(1, 2, "message")

	// 测试默认状态为pending
	if !application.IsPending() {
		t.Error("New application should be pending by default")
	}

	// 测试reviewed状态
	application.MarkAsReviewed()
	if !application.IsReviewed() {
		t.Error("Application should be reviewed after MarkAsReviewed()")
	}
	if application.IsPending() {
		t.Error("Application should not be pending after MarkAsReviewed()")
	}

	// 测试accepted状态
	application.Accept()
	if !application.IsAccepted() {
		t.Error("Application should be accepted after Accept()")
	}
	if application.IsReviewed() {
		t.Error("Application should not be reviewed after Accept()")
	}

	// 测试rejected状态
	application.Reject()
	if !application.IsRejected() {
		t.Error("Application should be rejected after Reject()")
	}
	if application.IsAccepted() {
		t.Error("Application should not be accepted after Reject()")
	}

	// 测试withdrawn状态
	newApplication, _ := NewApplication(1, 2, "message")
	newApplication.Withdraw()
	if !newApplication.IsWithdrawn() {
		t.Error("Application should be withdrawn after Withdraw()")
	}
}

func TestApplicationIsProcessed(t *testing.T) {
	application, _ := NewApplication(1, 2, "message")

	// 新申请不应该是已处理状态
	if application.IsProcessed() {
		t.Error("New application should not be processed")
	}

	// reviewed状态也不应该是已处理状态
	application.MarkAsReviewed()
	if application.IsProcessed() {
		t.Error("Reviewed application should not be processed")
	}

	// 接受后应该是已处理状态
	application.Accept()
	if !application.IsProcessed() {
		t.Error("Accepted application should be processed")
	}

	// 拒绝后应该是已处理状态
	application.Reject()
	if !application.IsProcessed() {
		t.Error("Rejected application should be processed")
	}

	// 撤回后应该是已处理状态
	newApplication, _ := NewApplication(1, 2, "message")
	newApplication.Withdraw()
	if !newApplication.IsProcessed() {
		t.Error("Withdrawn application should be processed")
	}
}

func TestApplicationCanBeWithdrawn(t *testing.T) {
	application, _ := NewApplication(1, 2, "message")

	// pending状态可以撤回
	if !application.CanBeWithdrawn() {
		t.Error("Pending application should be withdrawable")
	}

	// reviewed状态可以撤回
	application.MarkAsReviewed()
	if !application.CanBeWithdrawn() {
		t.Error("Reviewed application should be withdrawable")
	}

	// accepted状态不可以撤回
	application.Accept()
	if application.CanBeWithdrawn() {
		t.Error("Accepted application should not be withdrawable")
	}

	// rejected状态不可以撤回
	application.Reject()
	if application.CanBeWithdrawn() {
		t.Error("Rejected application should not be withdrawable")
	}

	// withdrawn状态不可以撤回
	newApplication, _ := NewApplication(1, 2, "message")
	newApplication.Withdraw()
	if newApplication.CanBeWithdrawn() {
		t.Error("Withdrawn application should not be withdrawable")
	}
}

func TestApplicationHasMessage(t *testing.T) {
	// 测试有留言
	applicationWithMessage, _ := NewApplication(1, 2, "I have a message")
	if !applicationWithMessage.HasMessage() {
		t.Error("Application with message should return true for HasMessage()")
	}

	// 测试没有留言
	applicationWithoutMessage, _ := NewApplication(1, 2, "")
	if applicationWithoutMessage.HasMessage() {
		t.Error("Application without message should return false for HasMessage()")
	}

	// 测试空白留言
	applicationWithWhitespace, _ := NewApplication(1, 2, "   ")
	if applicationWithWhitespace.HasMessage() {
		t.Error("Application with whitespace-only message should return false for HasMessage()")
	}
}

func TestGetValidApplicationStatuses(t *testing.T) {
	statuses := GetValidApplicationStatuses()

	expectedStatuses := map[string]bool{
		"pending":   true,
		"reviewed":  true,
		"accepted":  true,
		"rejected":  true,
		"withdrawn": true,
	}

	if len(statuses) != len(expectedStatuses) {
		t.Errorf("Expected %d application statuses, got %d", len(expectedStatuses), len(statuses))
	}

	for _, status := range statuses {
		if !expectedStatuses[status] {
			t.Errorf("Unexpected application status: %v", status)
		}
	}
}