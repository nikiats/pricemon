package service

import (
	"context"

	"pricemon/internal/apperr"
	"pricemon/internal/dealmanager/model"
)

var (
	ErrNotFound        = apperr.New(apperr.NotFound, "not_found", "not found")
	ErrNameTaken       = apperr.New(apperr.Conflict, "name_taken", "name already taken")
	ErrInvalidSettings = apperr.New(apperr.Invalid, "invalid_request", "invalid settings")
)

const (
	expiredLeaseReason = "аренда задачи истекла"
	operatorResetError = "сброшено оператором"
)

type transactor interface {
	WithTx(ctx context.Context, fn func(context.Context) error) error
}

type settingsRepository interface {
	GetSettings(ctx context.Context) (model.Settings, error)
	UpdateSettings(ctx context.Context, settings model.Settings) (model.Settings, error)
}

type executorRepository interface {
	ListExecutors(ctx context.Context) ([]model.Executor, error)
	CreateExecutor(ctx context.Context, name model.Name, keyHash []byte) (model.Executor, error)
	DeleteExecutor(ctx context.Context, id string) error
	SetExecutorAPIKey(ctx context.Context, id string, keyHash []byte) error
	GetExecutorByAPIKeyHash(ctx context.Context, keyHash []byte) (model.Executor, error)
}

type tradeRepository interface {
	CountActiveTrades(ctx context.Context) (int, error)
	CreateTrade(ctx context.Context, deal model.Deal) (model.Trade, error)
	GetTrade(ctx context.Context, id int64) (model.Trade, error)
	ListTrades(ctx context.Context, limit, offset int32) ([]model.Trade, error)
	StartSellingTrade(ctx context.Context, id int64) error
	CompleteTrade(ctx context.Context, id int64) error
	FailTrade(ctx context.Context, id int64, reason string) error
	FailTrades(ctx context.Context, ids []int64, reason string) (int, error)
	FailActiveTrades(ctx context.Context, reason string) (int, error)
}

type taskRepository interface {
	CreateTask(ctx context.Context, tradeID int64, action model.TaskAction, itemName, platformName string, price int64) (model.Task, error)
	GetTask(ctx context.Context, id int64) (model.Task, error)
	ListTasks(ctx context.Context, limit, offset int32) ([]model.Task, error)
	ListTradeTasks(ctx context.Context, tradeID int64) ([]model.Task, error)
	ClaimTask(ctx context.Context, executorID, platformName string, leaseSeconds int32) (model.Lease, bool, error)
	ExtendLease(ctx context.Context, token string, leaseSeconds int32) (model.Lease, error)
	LockLeasedTask(ctx context.Context, token string) (model.Task, error)
	CompleteTask(ctx context.Context, id int64) error
	FailTask(ctx context.Context, id int64, reason string) error
	FailExpiredTasks(ctx context.Context, reason string) ([]int64, error)
	FailPendingTasks(ctx context.Context, reason string) error
}

type dealmanagerRepository interface {
	transactor
	settingsRepository
	executorRepository
	tradeRepository
	taskRepository
}

type Service struct {
	repo          dealmanagerRepository
	tradeFinished chan struct{}
}

func New(repo dealmanagerRepository) *Service {
	return &Service{
		repo:          repo,
		tradeFinished: make(chan struct{}, 1),
	}
}

func (s *Service) TradeFinished() <-chan struct{} {
	return s.tradeFinished
}

func (s *Service) signalTradeFinished() {
	select {
	case s.tradeFinished <- struct{}{}:
	default:
	}
}
