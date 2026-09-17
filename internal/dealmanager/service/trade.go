package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"pricemon/internal/dealmanager/model"
	"pricemon/internal/dealmanager/repository"
)

func (s *Service) HasTradeCapacity(ctx context.Context) (bool, error) {
	settings, err := s.repo.GetSettings(ctx)
	if err != nil {
		return false, fmt.Errorf("get settings: %w", err)
	}

	active, err := s.repo.CountActiveTrades(ctx)
	if err != nil {
		return false, fmt.Errorf("count active trades: %w", err)
	}

	return active < settings.MaximumConcurrentTrades, nil
}

func (s *Service) OpenTrade(ctx context.Context, deal model.Deal) (model.DealResult, error) {
	var result model.DealResult

	err := s.repo.WithTx(ctx, func(ctx context.Context) error {
		settings, err := s.repo.GetSettings(ctx)
		if err != nil {
			return err
		}

		if rejection := settings.Evaluate(deal, time.Now()); rejection != model.Accepted {
			result = model.DealResult{Outcome: model.DealRejected, Rejection: rejection}
			return nil
		}

		active, err := s.repo.CountActiveTrades(ctx)
		if err != nil {
			return err
		}
		if active >= settings.MaximumConcurrentTrades {
			result = model.DealResult{Outcome: model.DealDeferred}
			return nil
		}

		trade, err := s.repo.CreateTrade(ctx, deal)
		if err != nil {
			return err
		}

		_, err = s.repo.CreateTask(ctx, trade.ID, model.TaskActionBuy, trade.ItemName, trade.BuyPlatform, trade.BuyPrice)
		if err != nil {
			return err
		}

		result = model.DealResult{Outcome: model.DealOpened, TradeID: trade.ID}
		return nil
	})
	if err != nil {
		return model.DealResult{}, fmt.Errorf("open trade: %w", err)
	}

	return result, nil
}

func (s *Service) ListTrades(ctx context.Context, limit, offset int32) ([]model.Trade, error) {
	if err := s.FailExpiredTasks(ctx); err != nil {
		return nil, err
	}

	trades, err := s.repo.ListTrades(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list trades: %w", err)
	}

	return trades, nil
}

func (s *Service) GetTrade(ctx context.Context, id int64) (model.Trade, []model.Task, error) {
	trade, err := s.repo.GetTrade(ctx, id)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return model.Trade{}, nil, ErrNotFound
	case err != nil:
		return model.Trade{}, nil, fmt.Errorf("get trade: %w", err)
	}

	tasks, err := s.repo.ListTradeTasks(ctx, id)
	if err != nil {
		return model.Trade{}, nil, fmt.Errorf("list trade tasks: %w", err)
	}

	return trade, tasks, nil
}

func (s *Service) ResetActiveTrades(ctx context.Context) error {
	var failed int

	err := s.repo.WithTx(ctx, func(ctx context.Context) error {
		if err := s.repo.FailPendingTasks(ctx, operatorResetError); err != nil {
			return err
		}

		var err error
		failed, err = s.repo.FailActiveTrades(ctx, operatorResetError)
		return err
	})
	if err != nil {
		return fmt.Errorf("reset active trades: %w", err)
	}

	if failed > 0 {
		s.signalTradeFinished()
	}

	return nil
}

func (s *Service) FailExpiredTasks(ctx context.Context) error {
	var failed int

	err := s.repo.WithTx(ctx, func(ctx context.Context) error {
		tradeIDs, err := s.repo.FailExpiredTasks(ctx, expiredLeaseReason)
		if err != nil {
			return err
		}
		if len(tradeIDs) == 0 {
			return nil
		}

		failed, err = s.repo.FailTrades(ctx, tradeIDs, expiredLeaseReason)
		return err
	})
	if err != nil {
		return fmt.Errorf("fail expired tasks: %w", err)
	}

	if failed > 0 {
		s.signalTradeFinished()
	}

	return nil
}
