package http

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	query "pricemon/internal/repository/postgres"
)

const (
	defaultLimit = 100
	maxLimit     = 500
)

// Reader определяет чтение страниц сохраненных сделок.
type Reader interface {
	Deals(ctx context.Context, page query.Page) ([]query.Deal, error)
}

// dealHandler обрабатывает запросы списка лучших сделок.
type dealHandler struct {
	reader Reader
}

// newDealHandler создает обработчик запросов сделок.
func newDealHandler(reader Reader) *dealHandler {
	return &dealHandler{reader: reader}
}

type dealPlatform struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type item struct {
	ID  int64  `json:"id"`
	SKU string `json:"sku"`
}

type dealBody struct {
	Item         item         `json:"item"`
	BuyPlatform  dealPlatform `json:"buyPlatform"`
	SellPlatform dealPlatform `json:"sellPlatform"`
	BuyPrice     int64        `json:"buyPrice"`
	SellPrice    int64        `json:"sellPrice"`
	BuyQuantity  *int64       `json:"buyQuantity"`
	SellQuantity *int64       `json:"sellQuantity"`
	ActualAt     time.Time    `json:"actualAt"`
}

// List возвращает страницу лучших сделок с параметрами limit и offset.
func (h *dealHandler) List(w http.ResponseWriter, r *http.Request) {
	page, ok := requestedPage(r)
	if !ok {
		WriteError(w, http.StatusUnprocessableEntity, CodeInvalidRequest)
		return
	}

	found, err := h.reader.Deals(r.Context(), page)
	if err != nil {
		WriteAppError(w, r, err)
		return
	}

	deals := make([]dealBody, 0, len(found))
	for _, source := range found {
		deals = append(deals, dealBody{
			Item:         item{ID: source.ItemID, SKU: source.ItemSKU},
			BuyPlatform:  dealPlatform{ID: source.BuyPlatform.ID, Name: source.BuyPlatform.Name},
			SellPlatform: dealPlatform{ID: source.SellPlatform.ID, Name: source.SellPlatform.Name},
			BuyPrice:     source.BuyPrice,
			SellPrice:    source.SellPrice,
			BuyQuantity:  source.BuyQuantity,
			SellQuantity: source.SellQuantity,
			ActualAt:     source.ActualAt,
		})
	}

	WriteJSON(w, http.StatusOK, map[string]any{"deals": deals})
}

// requestedPage разбирает и проверяет параметры страницы сделок.
func requestedPage(r *http.Request) (query.Page, bool) {
	limit, ok := positiveQuery(r, "limit", defaultLimit)
	if !ok || limit > maxLimit {
		return query.Page{}, false
	}

	offset, ok := positiveQuery(r, "offset", 0)
	if !ok {
		return query.Page{}, false
	}

	var maxAge pgtype.Int4
	if raw := r.URL.Query().Get("maxAgeSeconds"); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || value < 0 {
			return query.Page{}, false
		}
		maxAge = pgtype.Int4{Int32: int32(value), Valid: true}
	}

	return query.Page{Limit: limit, Offset: offset, MaxAgeSeconds: maxAge}, true
}

// positiveQuery считывает неотрицательный параметр запроса или возвращает значение по умолчанию.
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
