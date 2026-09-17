package model

import (
	"strings"
	"time"

	"pricemon/internal/apperr"
)

var (
	ErrInvalidTaskResult = apperr.New(apperr.Invalid, "invalid_request", "invalid task result")
	ErrExpiredLease      = apperr.New(apperr.Invalid, "lease_expired", "task lease expired or does not exist")
)

type TaskAction string

const (
	TaskActionBuy  TaskAction = "buy"
	TaskActionSell TaskAction = "sell"
)

type TaskStatus string

const (
	TaskPending   TaskStatus = "pending"
	TaskLeased    TaskStatus = "leased"
	TaskCompleted TaskStatus = "completed"
	TaskFailed    TaskStatus = "failed"
)

type Task struct {
	ID           int64
	TradeID      int64
	Action       TaskAction
	ItemName     string
	PlatformName string
	Price        int64
	Status       TaskStatus
	Error        string
	ExecutorID   string
	LeaseUntil   time.Time
	CreatedAt    time.Time
	CompletedAt  time.Time
}

type Lease struct {
	Task  Task
	Token string
	Until time.Time
}

type TaskResult struct {
	Status TaskStatus
	Error  string
}

func NewTaskResult(status, message string) (TaskResult, error) {
	message = strings.TrimSpace(message)

	switch TaskStatus(status) {
	case TaskCompleted:
		if message != "" {
			return TaskResult{}, ErrInvalidTaskResult
		}
		return TaskResult{Status: TaskCompleted}, nil
	case TaskFailed:
		if message == "" {
			return TaskResult{}, ErrInvalidTaskResult
		}
		return TaskResult{Status: TaskFailed, Error: message}, nil
	default:
		return TaskResult{}, ErrInvalidTaskResult
	}
}
