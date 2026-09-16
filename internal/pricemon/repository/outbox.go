package repository

import (
	"context"
	"fmt"

	"pricemon/internal/pricemon/outbox"
	"pricemon/internal/pricemon/repository/db"
)

func (r *Repository) AddOutboxMessage(ctx context.Context, message outbox.Message) error {
	err := r.q(ctx).InsertOutboxMessage(ctx, db.InsertOutboxMessageParams{
		Key:     message.Key,
		Payload: message.Payload,
	})
	if err != nil {
		return fmt.Errorf("insert outbox message: %w", err)
	}

	return nil
}

func (r *Repository) FetchOutboxMessages(ctx context.Context, limit int32) ([]outbox.Message, error) {
	rows, err := r.q(ctx).FetchOutboxMessages(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("fetch outbox messages: %w", err)
	}

	messages := make([]outbox.Message, 0, len(rows))
	for _, row := range rows {
		messages = append(messages, outbox.Message{ID: row.ID, Key: row.Key, Payload: row.Payload})
	}

	return messages, nil
}

func (r *Repository) DeleteOutboxMessages(ctx context.Context, ids []int64) error {
	if err := r.q(ctx).DeleteOutboxMessages(ctx, ids); err != nil {
		return fmt.Errorf("delete outbox messages: %w", err)
	}

	return nil
}
