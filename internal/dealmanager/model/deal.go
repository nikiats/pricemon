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
