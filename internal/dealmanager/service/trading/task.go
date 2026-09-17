package trading

import (
	"context"
	"errors"
	"fmt"
	"time"

	"pricemon/internal/dealmanager/model"
	"pricemon/internal/dealmanager/repository"
)

func (s *Service) ListTasks(ctx context.Context, limit, offset int32) ([]model.Task, error) {
	if err := s.FailExpiredTasks(ctx); err != nil {
		return nil, err
	}

	tasks, err := s.repo.ListTasks(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}

	return tasks, nil
}

func (s *Service) GetTask(ctx context.Context, id int64) (model.Task, error) {
	task, err := s.repo.GetTask(ctx, id)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return model.Task{}, ErrNotFound
	case err != nil:
		return model.Task{}, fmt.Errorf("get task: %w", err)
	}

	return task, nil
}

func (s *Service) ClaimTask(ctx context.Context, executorID, platformName string) (model.Lease, bool, error) {
	settings, err := s.repo.GetSettings(ctx)
	if err != nil {
		return model.Lease{}, false, fmt.Errorf("get settings: %w", err)
	}

	lease, claimed, err := s.repo.ClaimTask(ctx, executorID, platformName, leaseSeconds(settings))
	if err != nil {
		return model.Lease{}, false, fmt.Errorf("claim task: %w", err)
	}

	return lease, claimed, nil
}

func (s *Service) ExtendLease(ctx context.Context, token string) (model.Lease, error) {
	settings, err := s.repo.GetSettings(ctx)
	if err != nil {
		return model.Lease{}, fmt.Errorf("get settings: %w", err)
	}

	lease, err := s.repo.ExtendLease(ctx, token, leaseSeconds(settings))
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return model.Lease{}, model.ErrExpiredLease
	case err != nil:
		return model.Lease{}, fmt.Errorf("extend lease: %w", err)
	}

	return lease, nil
}

func (s *Service) ReportTaskResult(ctx context.Context, token string, result model.TaskResult) error {
	var finished bool

	err := s.repo.WithTx(ctx, func(ctx context.Context) error {
		task, err := s.repo.LockLeasedTask(ctx, token)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return model.ErrExpiredLease
		case err != nil:
			return err
		}

		if err := s.closeTask(ctx, task, result); err != nil {
			return err
		}
		task.Status = result.Status
		task.Error = result.Error

		trade, err := s.repo.GetTrade(ctx, task.TradeID)
		if err != nil {
			return err
		}

		switch trade.Advance(task) {
		case model.TradeOutcomeSell:
			_, err = s.repo.CreateTask(ctx, trade.ID, model.TaskActionSell, trade.ItemName, trade.SellPlatform, trade.SellPrice)
			if err != nil {
				return err
			}
			return s.repo.StartSellingTrade(ctx, trade.ID)
		case model.TradeOutcomeComplete:
			finished = true
			return s.repo.CompleteTrade(ctx, trade.ID)
		case model.TradeOutcomeFail:
			finished = true
			return s.repo.FailTrade(ctx, trade.ID, taskFailure(task))
		default:
			return nil
		}
	})
	if err != nil {
		if errors.Is(err, model.ErrExpiredLease) {
			return err
		}
		return fmt.Errorf("report task result: %w", err)
	}

	if finished {
		s.signalTradeFinished()
	}

	return nil
}

func (s *Service) closeTask(ctx context.Context, task model.Task, result model.TaskResult) error {
	if result.Status == model.TaskCompleted {
		return s.repo.CompleteTask(ctx, task.ID)
	}

	return s.repo.FailTask(ctx, task.ID, result.Error)
}

func taskFailure(task model.Task) string {
	return fmt.Sprintf("задача %s: %s", task.Action, task.Error)
}

func leaseSeconds(settings model.Settings) int32 {
	return int32(settings.TaskLease / time.Second)
}
