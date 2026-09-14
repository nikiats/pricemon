package model

import "time"

type Deal struct {
	Item         Item
	BuyPlatform  Platform
	SellPlatform Platform
	BuyPrice     int64
	SellPrice    int64
	ActualAt     time.Time
}

func (d Deal) Profit() int64 {
	return d.SellPrice - d.BuyPrice
}

func FindBestDeal(item Item, offers []PlatformOffer) (Deal, bool) {
	var best Deal
	found := false

	for _, ask := range offers {
		if ask.Side != SideSell {
			continue
		}

		for _, bid := range offers {
			if bid.Side != SideBuy || bid.Platform.ID == ask.Platform.ID {
				continue
			}

			deal := Deal{
				Item:         item,
				BuyPlatform:  ask.Platform,
				SellPlatform: bid.Platform,
				BuyPrice:     ask.Price,
				SellPrice:    bid.Price,
				ActualAt:     ask.UpdatedAt,
			}
			if bid.UpdatedAt.Before(deal.ActualAt) {
				deal.ActualAt = bid.UpdatedAt
			}
			if deal.Profit() <= 0 {
				continue
			}
			if found && deal.Profit() <= best.Profit() {
				continue
			}

			best = deal
			found = true
		}
	}

	return best, found
}
