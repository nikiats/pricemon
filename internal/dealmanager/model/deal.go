package model

import "time"

type Deal struct {
	Item         string
	BuyPlatform  string
	SellPlatform string
	BuyPrice     int64
	SellPrice    int64
	ActualAt     time.Time
}

func (d Deal) Profit() int64 {
	return d.SellPrice - d.BuyPrice
}

type DealOutcome string

const (
	DealOpened   DealOutcome = "opened"
	DealDeferred DealOutcome = "deferred"
	DealRejected DealOutcome = "rejected"
)

type DealResult struct {
	Outcome   DealOutcome
	Rejection Rejection
	TradeID   int64
}
