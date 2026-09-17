package repository

import (
	"context"
	"errors"
	"fmt"

	"pricemon/internal/dealmanager/model"
	"pricemon/internal/dealmanager/repository/db"
)

func (r *Repository) CreateTask(ctx context.Context, tradeID int64, action model.TaskAction, itemName, platformName string, price int64) (model.Task, error) {
	row, err := r.q(ctx).CreateTask(ctx, db.CreateTaskParams{
		TradeID:      tradeID,
		Action:       db.TaskAction(action),
		ItemName:     itemName,
		PlatformName: platformName,
		Price:        price,
	})
	if err != nil {
		return model.Task{}, fmt.Errorf("create task: %w", classify(err))
	}

	return toTask(row), nil
}

func (r *Repository) GetTask(ctx context.Context, id int64) (model.Task, error) {
	row, err := r.q(ctx).GetTask(ctx, id)
	if err != nil {
		return model.Task{}, fmt.Errorf("get task: %w", classify(err))
	}

	return toTask(row), nil
}

func (r *Repository) ListTasks(ctx context.Context, limit, offset int32) ([]model.Task, error) {
	rows, err := r.q(ctx).ListTasksPage(ctx, db.ListTasksPageParams{
		PageLimit:  limit,
		PageOffset: offset,
	})
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}

	return toTasks(rows), nil
}

func (r *Repository) ListTradeTasks(ctx context.Context, tradeID int64) ([]model.Task, error) {
	rows, err := r.q(ctx).ListTradeTasks(ctx, tradeID)
	if err != nil {
		return nil, fmt.Errorf("list trade tasks: %w", err)
	}

	return toTasks(rows), nil
}

func (r *Repository) ClaimTask(ctx context.Context, executorID string, platformName string, leaseSeconds int32) (model.Lease, bool, error) {
	id, err := uuidValue(executorID)
	if err != nil {
		return model.Lease{}, false, err
	}

	row, err := r.q(ctx).ClaimTask(ctx, db.ClaimTaskParams{
		ExecutorID:   id,
		LeaseSecs:    leaseSeconds,
		PlatformName: text(platformName),
	})
	switch {
	case errors.Is(classify(err), ErrNotFound):
		return model.Lease{}, false, nil
	case err != nil:
		return model.Lease{}, false, fmt.Errorf("claim task: %w", err)
	}

	return toLease(row), true, nil
}

func (r *Repository) ExtendLease(ctx context.Context, token string, leaseSeconds int32) (model.Lease, error) {
	leaseToken, err := uuidValue(token)
	if err != nil {
		return model.Lease{}, err
	}

	row, err := r.q(ctx).ExtendTaskLease(ctx, db.ExtendTaskLeaseParams{
		LeaseToken: leaseToken,
		LeaseSecs:  leaseSeconds,
	})
	if err != nil {
		return model.Lease{}, fmt.Errorf("extend task lease: %w", classify(err))
	}

	return toLease(row), nil
}

func (r *Repository) LockLeasedTask(ctx context.Context, token string) (model.Task, error) {
	leaseToken, err := uuidValue(token)
	if err != nil {
		return model.Task{}, err
	}

	row, err := r.q(ctx).LockLeasedTask(ctx, leaseToken)
	if err != nil {
		return model.Task{}, fmt.Errorf("lock leased task: %w", classify(err))
	}

	return toTask(row), nil
}

func (r *Repository) CompleteTask(ctx context.Context, id int64) error {
	if err := r.q(ctx).CompleteTask(ctx, id); err != nil {
		return fmt.Errorf("complete task: %w", err)
	}

	return nil
}

func (r *Repository) FailTask(ctx context.Context, id int64, reason string) error {
	err := r.q(ctx).FailTask(ctx, db.FailTaskParams{ID: id, Error: text(reason)})
	if err != nil {
		return fmt.Errorf("fail task: %w", err)
	}

	return nil
}

func (r *Repository) FailExpiredTasks(ctx context.Context, reason string) ([]int64, error) {
	tradeIDs, err := r.q(ctx).ExpireTaskLeases(ctx, text(reason))
	if err != nil {
		return nil, fmt.Errorf("expire task leases: %w", err)
	}

	return tradeIDs, nil
}

func (r *Repository) FailPendingTasks(ctx context.Context, reason string) error {
	if err := r.q(ctx).FailPendingTasks(ctx, text(reason)); err != nil {
		return fmt.Errorf("fail pending tasks: %w", err)
	}

	return nil
}

func toTasks(rows []db.Task) []model.Task {
	tasks := make([]model.Task, 0, len(rows))
	for _, row := range rows {
		tasks = append(tasks, toTask(row))
	}

	return tasks
}

func toTask(row db.Task) model.Task {
	return model.Task{
		ID:           row.ID,
		TradeID:      row.TradeID,
		Action:       model.TaskAction(row.Action),
		ItemName:     row.ItemName,
		PlatformName: row.PlatformName,
		Price:        row.Price,
		Status:       model.TaskStatus(row.Status),
		Error:        row.Error.String,
		ExecutorID:   uuidText(row.ExecutorID),
		LeaseUntil:   row.LeaseUntil.Time,
		CreatedAt:    row.CreatedAt.Time,
		CompletedAt:  row.CompletedAt.Time,
	}
}

func toLease(row db.Task) model.Lease {
	return model.Lease{
		Task:  toTask(row),
		Token: uuidText(row.LeaseToken),
		Until: row.LeaseUntil.Time,
	}
}
