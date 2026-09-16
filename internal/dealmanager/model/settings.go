package model

import "time"

type Settings struct {
	MinimumProfit          int64
	MaximumBuyPrice        int64
	MaximumDealAge         time.Duration
	MaximumConcurrentDeals int
}

func (s Settings) Valid() bool {
	return s.MinimumProfit >= 0 &&
		s.MaximumBuyPrice > 0 &&
		s.MaximumDealAge >= time.Second &&
		s.MaximumConcurrentDeals > 0
}
