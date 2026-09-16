package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"

	"pricemon/internal/migration"
	"pricemon/internal/pricemon/config"
	"pricemon/internal/pricemon/handler"
	"pricemon/internal/pricemon/outbox"
	"pricemon/internal/pricemon/publisher"
	"pricemon/internal/pricemon/repository"
	"pricemon/internal/pricemon/repository/migrations"
	"pricemon/internal/pricemon/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DB.URL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal(err)
	}

	var migrateOnStart bool
	if migrateOnStart, err = strconv.ParseBool(cfg.DB.MigrateOnStart); err != nil {
		log.Fatal(fmt.Errorf("could not parse DATABASE_MIGRATE: %w", err))
	}
	if migrateOnStart {
		if err = migration.Migrate(pool, migrations.MigrationsFS); err != nil {
			log.Fatal(err)
		}
	}

	repo := repository.New(pool)

	pub := publisher.New(cfg.Kafka.Brokers, cfg.Kafka.DealsTopic)
	defer pub.Close()

	relay := outbox.New(repo, pub)
	go func() {
		if err := relay.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			slog.Error("outbox relay stopped", "error", err)
		}
	}()

	h := handler.New(service.New(repo, []byte(cfg.Service.Token)))

	mux := http.NewServeMux()
	h.Register(mux)

	server := &http.Server{Addr: ":" + cfg.Server.Port, Handler: mux}
	go func() {
		<-ctx.Done()
		_ = server.Shutdown(context.Background())
	}()

	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
