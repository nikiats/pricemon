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
	"pricemon/internal/dealmanager/service"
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

	svc := service.New(repository.New(pool))

	deals := consumer.New(cfg.Kafka.Brokers, cfg.Kafka.DealsTopic, cfg.Consumer.GroupID, svc)
	defer func() { _ = deals.Close() }()

	mux := http.NewServeMux()
	handler.New(svc, httpx.NewServiceTokens(cfg.Service.Tokens)).Register(mux)

	return app.Run(ctx, app.Service{
		Port:    cfg.Server.Port,
		Handler: mux,
		Ready:   pool.Ping,
		Workers: []app.Worker{deals.Run},
	})
}
