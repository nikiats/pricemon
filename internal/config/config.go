package config

import (
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// Config содержит настройки сервера, базы данных и входа администратора.
type Config struct {
	Host           string        `env:"HTTP_HOST"`
	Port           string        `env:"PORT" envDefault:"8080"`
	DatabaseURL    string        `env:"DATABASE_URL,required"`
	Migrate        bool          `env:"DATABASE_MIGRATE" envDefault:"true"`
	Users          []string      `env:"USERS,required,notEmpty" envSeparator:","`
	JWTSecret      string        `env:"JWT_SECRET,required,notEmpty"`
	AccessTokenTTL time.Duration `env:"ACCESS_TOKEN_TTL" envDefault:"15m"`
}

// Load загружает настройки из переменных окружения и файла .env.
// Переменные окружения имеют приоритет над значениями из файла.
func Load() (Config, error) {
	_ = godotenv.Load()
	var cfg Config
	err := env.Parse(&cfg)
	return cfg, err
}
