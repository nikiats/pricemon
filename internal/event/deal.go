package event

import "time"

type Deal struct {
	Item         string    `json:"item"`
	BuyPlatform  string    `json:"buyPlatform"`
	SellPlatform string    `json:"sellPlatform"`
	BuyPrice     int64     `json:"buyPrice"`
	SellPrice    int64     `json:"sellPrice"`
	ActualAt     time.Time `json:"actualAt"`
}
