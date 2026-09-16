package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"pricemon/internal/dealmanager/model"
)

func (s *Service) ProcessDeal(ctx context.Context, deal model.Deal) error {
	settings, err := s.repo.GetSettings(ctx)
	if err != nil {
		return fmt.Errorf("get settings: %w", err)
	}

	age := time.Since(deal.ActualAt)
	switch {
	case deal.Profit() < settings.MinimumProfit:
		log.Printf("skip deal %q: profit %d is below minimum %d", deal.Item, deal.Profit(), settings.MinimumProfit)
	case deal.BuyPrice > settings.MaximumBuyPrice:
		log.Printf("skip deal %q: buy price %d exceeds maximum %d", deal.Item, deal.BuyPrice, settings.MaximumBuyPrice)
	case age > settings.MaximumDealAge:
		log.Printf("skip deal %q: age %s exceeds maximum %s", deal.Item, age.Round(time.Second), settings.MaximumDealAge)
	default:
		log.Printf(
			"take deal %q: buy on %q for %d, sell on %q for %d, profit %d",
			deal.Item,
			deal.BuyPlatform,
			deal.BuyPrice,
			deal.SellPlatform,
			deal.SellPrice,
			deal.Profit(),
		)
	}

	return nil
}
