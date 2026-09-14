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
