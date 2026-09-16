package deal

import (
	"context"
	"net/http"
	"time"

	"pricemon/internal/httpx"
	"pricemon/internal/pricemon/model"
)

type Service interface {
	ListDeals(ctx context.Context) ([]model.Deal, error)
}

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{service: service}
}

type item struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type platform struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type dealBody struct {
	Item         item      `json:"item"`
	BuyPlatform  platform  `json:"buyPlatform"`
	SellPlatform platform  `json:"sellPlatform"`
	BuyPrice     int64     `json:"buyPrice"`
	SellPrice    int64     `json:"sellPrice"`
	ActualAt     time.Time `json:"actualAt"`
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	found, err := h.service.ListDeals(r.Context())
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	deals := make([]dealBody, 0, len(found))
	for _, source := range found {
		deals = append(deals, dealBody{
			Item:         item{ID: source.Item.ID, Name: source.Item.Name.String()},
			BuyPlatform:  platform{ID: source.BuyPlatform.ID, Name: source.BuyPlatform.Name.String()},
			SellPlatform: platform{ID: source.SellPlatform.ID, Name: source.SellPlatform.Name.String()},
			BuyPrice:     source.BuyPrice,
			SellPrice:    source.SellPrice,
			ActualAt:     source.ActualAt,
		})
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"deals": deals})
}
