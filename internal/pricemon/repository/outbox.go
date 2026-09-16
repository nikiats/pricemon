package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"pricemon/internal/event"
	"pricemon/internal/pricemon/model"
	"pricemon/internal/pricemon/outbox"
	"pricemon/internal/pricemon/repository/db"
)

func (r *Repository) ProcessMessages(
	ctx context.Context,
	limit int32,
	publish func(context.Context, []outbox.Message) error,
) (int, error) {
	var sent int

	err := r.tx(ctx, func(q *db.Queries) error {
		rows, err := q.FetchOutboxMessages(ctx, limit)
		if err != nil {
			return fmt.Errorf("fetch outbox messages: %w", err)
		}
		if len(rows) == 0 {
			return nil
		}

		ids := make([]int64, 0, len(rows))
		messages := make([]outbox.Message, 0, len(rows))
		for _, row := range rows {
			ids = append(ids, row.ID)
			messages = append(messages, outbox.Message{Key: row.Key, Payload: row.Payload})
		}

		if err := publish(ctx, messages); err != nil {
			return fmt.Errorf("publish outbox messages: %w", err)
		}

		if err := q.DeleteOutboxMessages(ctx, ids); err != nil {
			return fmt.Errorf("delete outbox messages: %w", err)
		}

		sent = len(messages)
		return nil
	})
	if err != nil {
		return 0, err
	}

	return sent, nil
}

func enqueueDeal(ctx context.Context, q *db.Queries, deal model.Deal) error {
	payload, err := json.Marshal(event.Deal{
		Item:         deal.Item.Name,
		BuyPlatform:  deal.BuyPlatform.Name,
		SellPlatform: deal.SellPlatform.Name,
		BuyPrice:     deal.BuyPrice,
		SellPrice:    deal.SellPrice,
		ActualAt:     deal.ActualAt,
	})
	if err != nil {
		return fmt.Errorf("marshal deal: %w", err)
	}

	if err := q.InsertOutboxMessage(ctx, db.InsertOutboxMessageParams{
		Key:     deal.Item.Name,
		Payload: payload,
	}); err != nil {
		return fmt.Errorf("insert outbox message: %w", err)
	}

	return nil
}
