package outbox

import (
	"context"
	"log/slog"
	"time"
)

const (
	batchSize    = 100
	pollInterval = time.Second
)

type Message struct {
	Key     string
	Payload []byte
}

type messageStore interface {
	ProcessMessages(ctx context.Context, limit int32, publish func(context.Context, []Message) error) (int, error)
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
		sent, err := r.store.ProcessMessages(ctx, batchSize, r.publisher.Publish)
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
