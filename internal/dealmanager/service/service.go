package service

import (
	"context"
	"log"
	"time"

	"pricemon/internal/dealmanager/model"
)

type Service struct{}

func New() *Service {
	return &Service{}
}

func (s *Service) ProcessDeal(ctx context.Context, deal model.Deal) error {
	log.Printf(
		"deal %q: buy on %q for %d, sell on %q for %d, actual at %s",
		deal.Item,
		deal.BuyPlatform,
		deal.BuyPrice,
		deal.SellPlatform,
		deal.SellPrice,
		deal.ActualAt.Format(time.RFC3339),
	)

	return nil
}
