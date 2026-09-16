package app

import (
	"context"
	"log/slog"
	"os"

	"pricemon/internal/config"
	"pricemon/internal/httpx"
)

type contextHandler struct {
	slog.Handler
}

func (h contextHandler) Handle(ctx context.Context, record slog.Record) error {
	if id, ok := httpx.RequestID(ctx); ok {
		record.AddAttrs(slog.String("requestId", id))
	}
	if actor, ok := httpx.Actor(ctx); ok {
		record.AddAttrs(slog.String("actor", actor))
	}

	return h.Handler.Handle(ctx, record)
}

func SetupLogging(cfg config.Log) {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.Level})
	slog.SetDefault(slog.New(contextHandler{Handler: handler}))
}
