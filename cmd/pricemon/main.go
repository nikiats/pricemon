package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"pricemon/internal/app"
	"pricemon/internal/httpx"
	"pricemon/internal/pricemon/config"
	"pricemon/internal/pricemon/handler"
	"pricemon/internal/pricemon/outbox"
	"pricemon/internal/pricemon/publisher"
	"pricemon/internal/pricemon/query"
	"pricemon/internal/pricemon/repository"
	"pricemon/internal/pricemon/repository/migrations"
	"pricemon/internal/pricemon/service/collector"
	"pricemon/internal/pricemon/service/deal"
	"pricemon/internal/pricemon/service/offer"
	"pricemon/internal/pricemon/service/platform"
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

	pub := publisher.New(cfg.Kafka.Brokers, cfg.Kafka.DealsTopic)
	defer func() { _ = pub.Close() }()

	relay := outbox.New(repo, pub)

	mux := http.NewServeMux()
	deals := deal.New(repo)

	handler.New(
		platform.New(repo, deals),
		collector.New(repo),
		offer.New(repo, deals),
		query.NewReader(pool),
		httpx.NewServiceTokens(cfg.Service.Tokens),
	).Register(mux)

	return app.Run(ctx, app.Service{
		Server:  cfg.Server,
		Handler: mux,
		Ready:   pool.Ping,
		Workers: []app.Worker{relay.Run},
	})
}
