package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"pricemon/internal/app"
	"pricemon/internal/web/config"
	"pricemon/internal/web/handler"
	"pricemon/internal/web/repository"
	"pricemon/internal/web/repository/migrations"
	"pricemon/internal/web/service"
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

	return app.Run(ctx, app.Service{
		Port:    cfg.Server.Port,
		Handler: mux,
		Ready:   pool.Ping,
	})
}
