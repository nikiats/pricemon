package app

import (
	"context"
	"log/slog"
	"os"

	"pricemon/internal/config"
)

type requestIDKey struct{}

type contextHandler struct {
	slog.Handler
}

func (h contextHandler) Handle(ctx context.Context, record slog.Record) error {
	if id, ok := RequestID(ctx); ok {
		record.AddAttrs(slog.String("requestId", id))
	}

	return h.Handler.Handle(ctx, record)
}

func SetupLogging(cfg config.Log) {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.Level})
	slog.SetDefault(slog.New(contextHandler{Handler: handler}))
}

func withRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

func RequestID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDKey{}).(string)
	return id, ok
}
