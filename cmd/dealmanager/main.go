package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"

	"pricemon/internal/dealmanager/config"
	"pricemon/internal/dealmanager/consumer"
	"pricemon/internal/dealmanager/handler"
	"pricemon/internal/dealmanager/repository"
	"pricemon/internal/dealmanager/repository/migrations"
	"pricemon/internal/dealmanager/service"
	"pricemon/internal/migration"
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

	svc := service.New(repository.New(pool), []byte(cfg.Service.Token))

	c := consumer.New(cfg.Kafka.Brokers, cfg.Kafka.DealsTopic, cfg.Consumer.GroupID, svc)
	defer c.Close()

	go func() {
		if err := c.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			log.Fatal(err)
		}
	}()

	h := handler.New(svc)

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
