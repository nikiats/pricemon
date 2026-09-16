package outbox

import (
	"encoding/json"
	"fmt"

	"pricemon/internal/event"
	"pricemon/internal/pricemon/model"
)

func DealMessage(deal model.Deal) (Message, error) {
	payload, err := json.Marshal(event.Deal{
		Item:         deal.Item.Name,
		BuyPlatform:  deal.BuyPlatform.Name,
		SellPlatform: deal.SellPlatform.Name,
		BuyPrice:     deal.BuyPrice,
		SellPrice:    deal.SellPrice,
		ActualAt:     deal.ActualAt,
	})
	if err != nil {
		return Message{}, fmt.Errorf("marshal deal: %w", err)
	}

	return Message{Key: deal.Item.Name, Payload: payload}, nil
}
