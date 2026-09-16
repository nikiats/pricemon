package service

import (
	"context"
	"fmt"
	"time"

	"pricemon/internal/dealmanager/model"
)

func (s *Service) ProcessDeal(ctx context.Context, deal model.Deal) (model.Rejection, error) {
	settings, err := s.repo.GetSettings(ctx)
	if err != nil {
		return "", fmt.Errorf("get settings: %w", err)
	}

	return settings.Evaluate(deal, time.Now()), nil
}
