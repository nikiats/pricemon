package domain

import "time"

// Deal содержит возможную сделку между двумя площадками.
// ActualAt равен времени обновления более старого из двух предложений.
type Deal struct {
	Item         Item
	BuyPlatform  Platform
	SellPlatform Platform
	BuyPrice     int64
	SellPrice    int64
	ActualAt     time.Time
}

// Profit возвращает разницу между ценами продажи и покупки.
func (d Deal) Profit() int64 {
	return d.SellPrice - d.BuyPrice
}

// FindBestDeal находит наиболее выгодную сделку по предложениям предмета.
// Покупка и продажа должны происходить на разных площадках, а прибыль — быть положительной.
// Если подходящей пары нет, возвращает false.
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
