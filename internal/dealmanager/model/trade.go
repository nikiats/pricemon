package model

import "time"

type TradeStatus string

const (
	TradeBuying    TradeStatus = "buying"
	TradeSelling   TradeStatus = "selling"
	TradeCompleted TradeStatus = "completed"
	TradeFailed    TradeStatus = "failed"
)

type TradeOutcome string

const (
	TradeOutcomeNone     TradeOutcome = "none"
	TradeOutcomeSell     TradeOutcome = "sell"
	TradeOutcomeComplete TradeOutcome = "complete"
	TradeOutcomeFail     TradeOutcome = "fail"
)

type Trade struct {
	ID           int64
	ItemName     string
	BuyPlatform  string
	SellPlatform string
	BuyPrice     int64
	SellPrice    int64
	Status       TradeStatus
	Error        string
	ActualAt     time.Time
	CreatedAt    time.Time
	FinishedAt   time.Time
}

func (t Trade) Profit() int64 {
	return t.SellPrice - t.BuyPrice
}

func (t Trade) Active() bool {
	return t.Status == TradeBuying || t.Status == TradeSelling
}

func (t Trade) Advance(task Task) TradeOutcome {
	switch {
	case task.Status == TaskFailed:
		return TradeOutcomeFail
	case task.Status != TaskCompleted:
		return TradeOutcomeNone
	case task.Action == TaskActionBuy:
		return TradeOutcomeSell
	case task.Action == TaskActionSell:
		return TradeOutcomeComplete
	default:
		return TradeOutcomeNone
	}
}
