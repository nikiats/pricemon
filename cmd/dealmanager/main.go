package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"pricemon/internal/dealmanager/config"
	"pricemon/internal/dealmanager/consumer"
	"pricemon/internal/dealmanager/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	c := consumer.New(cfg.Kafka.Brokers, cfg.Kafka.DealsTopic, cfg.Consumer.GroupID, service.New())
	defer c.Close()

	if err := c.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}
