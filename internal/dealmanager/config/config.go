package config

import (
	"pricemon/internal/config"
)

type Config struct {
	Server   config.Server
	Log      config.Log
	DB       config.DB
	Kafka    config.Kafka
	Consumer Consumer
	Service  config.Service
}

type Consumer struct {
	GroupID string `env:"KAFKA_GROUP_ID" envDefault:"dealmanager"`
}

func Load() (*Config, error) {
	cfg := &Config{}
	if err := config.Load(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
