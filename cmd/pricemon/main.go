package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"golang.org/x/crypto/bcrypt"
	"pricemon/internal/config"
	"pricemon/internal/domain"
	"pricemon/internal/repository/postgres"
	"pricemon/internal/service"
	transport "pricemon/internal/transport/http"
	"pricemon/migrations"
)

// main запускает приложение и завершает процесс при ошибке.
func main() {
	if err := run(); err != nil {
		slog.Error("pricemon stopped", "error", err)
		os.Exit(1)
	}
}

// run загружает настройки, подключается к базе и запускает HTTP-сервер.
// При необходимости применяет миграции, а при получении сигнала останавливает сервер.
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return err
	}
	if cfg.Migrate {
		db := stdlib.OpenDBFromPool(pool)
		goose.SetBaseFS(migrations.MigrationsFS)
		if err := goose.SetDialect("postgres"); err != nil {
			db.Close()
			return err
		}
		err = goose.Up(db, ".")
		db.Close()
		if err != nil {
			return err
		}
	}
	repo := postgres.New(pool)
	users, err := configuredUsers(cfg.Users)
	if err != nil {
		return err
	}
	if err := repo.ReplaceUsers(ctx, users); err != nil {
		return err
	}
	sessions := service.NewSessions(repo, cfg.JWTSecret, cfg.AccessTokenTTL)
	deals := service.NewDeal(repo)
	handler := transport.NewHandler(
		service.NewPlatform(repo, deals),
		service.NewCollector(repo),
		service.NewOffer(repo, deals),
		postgres.NewReader(pool),
		sessions,
		pool.Ping,
	)
	server := &http.Server{Addr: cfg.Host + ":" + cfg.Port, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdown)
	}()
	slog.Info("listening", "addr", server.Addr)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// configuredUsers считывает пары логин@пароль и создает хеши паролей.
func configuredUsers(entries []string) ([]domain.User, error) {
	users := make([]domain.User, 0, len(entries))
	logins := make(map[string]bool, len(entries))
	for _, entry := range entries {
		login, password, ok := strings.Cut(entry, "@")
		login = strings.TrimSpace(login)
		if !ok || login == "" || password == "" {
			return nil, errors.New("USERS must contain login@password pairs")
		}
		if logins[login] {
			return nil, fmt.Errorf("duplicate login in USERS: %s", login)
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
		if err != nil {
			return nil, fmt.Errorf("hash password for %s: %w", login, err)
		}
		users = append(users, domain.User{Login: login, PasswordHash: string(hash)})
		logins[login] = true
	}
	if len(users) == 0 {
		return nil, errors.New("USERS must not be empty")
	}
	return users, nil
}
