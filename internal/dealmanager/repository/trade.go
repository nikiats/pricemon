package repository

import (
	"context"
	"fmt"

	"pricemon/internal/dealmanager/model"
	"pricemon/internal/dealmanager/repository/db"
)

func (r *Repository) CountActiveTrades(ctx context.Context) (int, error) {
	count, err := r.q(ctx).CountActiveTrades(ctx)
	if err != nil {
		return 0, fmt.Errorf("count active trades: %w", err)
	}

	return int(count), nil
}

func (r *Repository) CreateTrade(ctx context.Context, deal model.Deal) (model.Trade, error) {
	row, err := r.q(ctx).CreateTrade(ctx, db.CreateTradeParams{
		ItemName:     deal.Item,
		BuyPlatform:  deal.BuyPlatform,
		SellPlatform: deal.SellPlatform,
		BuyPrice:     deal.BuyPrice,
		SellPrice:    deal.SellPrice,
		ActualAt:     timestamp(deal.ActualAt),
	})
	if err != nil {
		return model.Trade{}, fmt.Errorf("create trade: %w", err)
	}

	return toTrade(row), nil
}

func (r *Repository) GetTrade(ctx context.Context, id int64) (model.Trade, error) {
	row, err := r.q(ctx).GetTrade(ctx, id)
	if err != nil {
		return model.Trade{}, fmt.Errorf("get trade: %w", classify(err))
	}

	return toTrade(row), nil
}

func (r *Repository) ListTrades(ctx context.Context, limit, offset int32) ([]model.Trade, error) {
	rows, err := r.q(ctx).ListTradesPage(ctx, db.ListTradesPageParams{
		PageLimit:  limit,
		PageOffset: offset,
	})
	if err != nil {
		return nil, fmt.Errorf("list trades: %w", err)
	}

	trades := make([]model.Trade, 0, len(rows))
	for _, row := range rows {
		trades = append(trades, toTrade(row))
	}

	return trades, nil
}

func (r *Repository) StartSellingTrade(ctx context.Context, id int64) error {
	if err := r.q(ctx).StartSellingTrade(ctx, id); err != nil {
		return fmt.Errorf("start selling trade: %w", err)
	}

	return nil
}

func (r *Repository) CompleteTrade(ctx context.Context, id int64) error {
	if err := r.q(ctx).CompleteTrade(ctx, id); err != nil {
		return fmt.Errorf("complete trade: %w", err)
	}

	return nil
}

func (r *Repository) FailTrade(ctx context.Context, id int64, reason string) error {
	err := r.q(ctx).FailTrade(ctx, db.FailTradeParams{ID: id, Error: text(reason)})
	if err != nil {
		return fmt.Errorf("fail trade: %w", err)
	}

	return nil
}

func (r *Repository) FailTrades(ctx context.Context, ids []int64, reason string) (int, error) {
	affected, err := r.q(ctx).FailTrades(ctx, db.FailTradesParams{Ids: ids, Reason: text(reason)})
	if err != nil {
		return 0, fmt.Errorf("fail trades: %w", err)
	}

	return int(affected), nil
}

func (r *Repository) FailActiveTrades(ctx context.Context, reason string) (int, error) {
	affected, err := r.q(ctx).FailActiveTrades(ctx, text(reason))
	if err != nil {
		return 0, fmt.Errorf("fail active trades: %w", err)
	}

	return int(affected), nil
}

func toTrade(row db.Trade) model.Trade {
	return model.Trade{
		ID:           row.ID,
		ItemName:     row.ItemName,
		BuyPlatform:  row.BuyPlatform,
		SellPlatform: row.SellPlatform,
		BuyPrice:     row.BuyPrice,
		SellPrice:    row.SellPrice,
		Status:       model.TradeStatus(row.Status),
		Error:        row.Error.String,
		ActualAt:     row.ActualAt.Time,
		CreatedAt:    row.CreatedAt.Time,
		FinishedAt:   row.FinishedAt.Time,
	}
}
