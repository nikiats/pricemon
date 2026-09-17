package config

import (
	"log/slog"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Server struct {
	Host string `env:"HTTP_HOST"`
	Port string `env:"PORT" envDefault:"8080"`
}

func (s Server) Addr() string {
	return s.Host + ":" + s.Port
}

type Log struct {
	Level slog.Level `env:"LOG_LEVEL" envDefault:"info"`
}

type DB struct {
	URL            string `env:"DATABASE_URL,required"`
	MigrateOnStart bool   `env:"DATABASE_MIGRATE,required"`
}

type Kafka struct {
	Brokers    []string `env:"KAFKA_BROKERS,required" envSeparator:","`
	DealsTopic string   `env:"KAFKA_DEALS_TOPIC" envDefault:"deals"`
}

type Service struct {
	Tokens []string `env:"SERVICE_TOKEN,required" envSeparator:","`
}

func Load[T any](cfg *T) error {
	_ = godotenv.Load()
	return env.Parse(cfg)
}
