package model

import "time"

type Rejection string

const (
	Accepted             Rejection = ""
	RejectedLowProfit    Rejection = "profit_below_minimum"
	RejectedPriceTooHigh Rejection = "buy_price_above_maximum"
	RejectedStale        Rejection = "deal_too_old"
)

type Settings struct {
	MinimumProfit           int64
	MaximumBuyPrice         int64
	MaximumDealAge          time.Duration
	MaximumConcurrentTrades int
	TaskLease               time.Duration
}

func (s Settings) Valid() bool {
	return s.MinimumProfit >= 0 &&
		s.MaximumBuyPrice > 0 &&
		s.MaximumDealAge >= time.Second &&
		s.MaximumConcurrentTrades > 0 &&
		s.TaskLease >= time.Second
}

func (s Settings) Evaluate(deal Deal, now time.Time) Rejection {
	switch {
	case deal.Profit() < s.MinimumProfit:
		return RejectedLowProfit
	case deal.BuyPrice > s.MaximumBuyPrice:
		return RejectedPriceTooHigh
	case now.Sub(deal.ActualAt) > s.MaximumDealAge:
		return RejectedStale
	default:
		return Accepted
	}
}
