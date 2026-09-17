package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"pricemon/internal/app"
	"pricemon/internal/dealmanager/config"
	"pricemon/internal/dealmanager/consumer"
	"pricemon/internal/dealmanager/handler"
	"pricemon/internal/dealmanager/repository"
	"pricemon/internal/dealmanager/repository/migrations"
	"pricemon/internal/dealmanager/service/executor"
	"pricemon/internal/dealmanager/service/settings"
	"pricemon/internal/dealmanager/service/trading"
	"pricemon/internal/httpx"
)

func main() {
	if err := run(); err != nil {
		slog.Error("service stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	app.SetupLogging(cfg.Log)

	ctx := context.Background()

	pool, err := app.Postgres(ctx, cfg.DB, migrations.MigrationsFS)
	if err != nil {
		return err
	}
	defer pool.Close()

	repo := repository.New(pool)
	trades := trading.New(repo)

	deals := consumer.New(cfg.Kafka.Brokers, cfg.Kafka.DealsTopic, cfg.Consumer.GroupID, trades)
	defer func() { _ = deals.Close() }()

	mux := http.NewServeMux()
	handler.New(
		settings.New(repo),
		executor.New(repo),
		trades,
		httpx.NewServiceTokens(cfg.Service.Tokens),
	).Register(mux)

	return app.Run(ctx, app.Service{
		Server:  cfg.Server,
		Handler: mux,
		Ready:   pool.Ping,
		Workers: []app.Worker{deals.Run},
	})
}
