package outbox

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

const (
	batchSize    = 100
	pollInterval = time.Second
)

type Message struct {
	ID      int64
	Key     string
	Payload []byte
}

type messageStore interface {
	WithTx(ctx context.Context, fn func(context.Context) error) error
	FetchOutboxMessages(ctx context.Context, limit int32) ([]Message, error)
	DeleteOutboxMessages(ctx context.Context, ids []int64) error
}

type messagePublisher interface {
	Publish(ctx context.Context, messages []Message) error
}

type Relay struct {
	store     messageStore
	publisher messagePublisher
}

func New(store messageStore, publisher messagePublisher) *Relay {
	return &Relay{store: store, publisher: publisher}
}

func (r *Relay) Run(ctx context.Context) error {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}

		r.drain(ctx)
	}
}

func (r *Relay) drain(ctx context.Context) {
	for {
		sent, err := r.publishBatch(ctx)
		if err != nil {
			if ctx.Err() == nil {
				slog.Error("relay outbox messages", "error", err)
			}
			return
		}

		if sent < batchSize {
			return
		}
	}
}

func (r *Relay) publishBatch(ctx context.Context) (int, error) {
	var sent int

	err := r.store.WithTx(ctx, func(ctx context.Context) error {
		messages, err := r.store.FetchOutboxMessages(ctx, batchSize)
		if err != nil {
			return err
		}
		if len(messages) == 0 {
			return nil
		}

		if err := r.publisher.Publish(ctx, messages); err != nil {
			return fmt.Errorf("publish messages: %w", err)
		}

		ids := make([]int64, 0, len(messages))
		for _, message := range messages {
			ids = append(ids, message.ID)
		}

		if err := r.store.DeleteOutboxMessages(ctx, ids); err != nil {
			return err
		}

		sent = len(messages)
		return nil
	})
	if err != nil {
		return 0, err
	}

	return sent, nil
}
