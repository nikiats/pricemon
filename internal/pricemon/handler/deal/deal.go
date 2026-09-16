package deal

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"pricemon/internal/httpx"
	"pricemon/internal/pricemon/query"
)

const (
	defaultLimit = 100
	maxLimit     = 500
)

type Reader interface {
	Deals(ctx context.Context, page query.Page) ([]query.Deal, error)
}

type Handler struct {
	reader Reader
}

func New(reader Reader) *Handler {
	return &Handler{reader: reader}
}

type platform struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type item struct {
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
	page, ok := requestedPage(r)
	if !ok {
		httpx.WriteError(w, http.StatusUnprocessableEntity, httpx.CodeInvalidRequest)
		return
	}

	found, err := h.reader.Deals(r.Context(), page)
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	deals := make([]dealBody, 0, len(found))
	for _, source := range found {
		deals = append(deals, dealBody{
			Item:         item{ID: source.ItemID, Name: source.ItemName},
			BuyPlatform:  platform{ID: source.BuyPlatform.ID, Name: source.BuyPlatform.Name},
			SellPlatform: platform{ID: source.SellPlatform.ID, Name: source.SellPlatform.Name},
			BuyPrice:     source.BuyPrice,
			SellPrice:    source.SellPrice,
			ActualAt:     source.ActualAt,
		})
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"deals": deals})
}

func requestedPage(r *http.Request) (query.Page, bool) {
	limit, ok := positiveQuery(r, "limit", defaultLimit)
	if !ok || limit > maxLimit {
		return query.Page{}, false
	}

	offset, ok := positiveQuery(r, "offset", 0)
	if !ok {
		return query.Page{}, false
	}

	return query.Page{Limit: limit, Offset: offset}, true
}

func positiveQuery(r *http.Request, name string, fallback int32) (int32, bool) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return fallback, true
	}

	value, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || value < 0 {
		return 0, false
	}

	return int32(value), true
}
