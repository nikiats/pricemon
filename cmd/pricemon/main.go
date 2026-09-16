package main

import (
	"context"
	"log"
	"net/http"

	"pricemon/internal/app"
	"pricemon/internal/pricemon/config"
	"pricemon/internal/pricemon/handler"
	"pricemon/internal/pricemon/outbox"
	"pricemon/internal/pricemon/publisher"
	"pricemon/internal/pricemon/query"
	"pricemon/internal/pricemon/repository"
	"pricemon/internal/pricemon/repository/migrations"
	"pricemon/internal/pricemon/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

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
	handler.New(service.New(repo, []byte(cfg.Service.Token)), query.NewReader(pool)).Register(mux)

	return app.Run(ctx, cfg.Server.Port, mux, relay.Run)
}
