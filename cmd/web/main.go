package main

import (
	"context"
	"log"
	"net/http"

	"pricemon/internal/app"
	"pricemon/internal/web/config"
	"pricemon/internal/web/handler"
	"pricemon/internal/web/repository"
	"pricemon/internal/web/repository/migrations"
	"pricemon/internal/web/service"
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

	svc := service.New(
		repository.NewUserRepository(pool),
		[]byte(cfg.Auth.JWTSecret),
		cfg.Auth.AccessTokenTTL,
		cfg.Auth.BcryptCost,
	)

	h, err := handler.New(svc, cfg.Upstreams)
	if err != nil {
		return err
	}

	mux := http.NewServeMux()
	h.Register(mux)

	return app.Run(ctx, cfg.Server.Port, mux)
}
