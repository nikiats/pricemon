package http

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	model "pricemon/internal/domain"
)

const offerMaxBodyBytes = 4 << 20

// offerService определяет применение изменений предложений площадки.
type offerService interface {
	Apply(ctx context.Context, platformID uuid.UUID, changes model.OfferChanges) (model.OfferBatchResult, error)
	Get(ctx context.Context, platformID uuid.UUID, key model.OfferKey) (model.Offer, error)
}

// offerHandler обрабатывает предложения, отправленные сборщиками.
type offerHandler struct {
	service offerService
}

// newOfferHandler создает обработчик предложений.
func newOfferHandler(service offerService) *offerHandler {
	return &offerHandler{service: service}
}

type offerKeyBody struct {
	SKU  string `json:"sku"`
	Side string `json:"side"`
}

type offerBody struct {
	SKU   string `json:"sku"`
	Name  string `json:"name"`
	Side  string `json:"side"`
	Price int64  `json:"price"`
}

type offerInput struct {
	SKU   string `json:"sku"`
	Name  string `json:"name"`
	Side  string `json:"side"`
	Price *int64 `json:"price"`
}

type offerBatchResult struct {
	Created  int `json:"created"`
	Replaced int `json:"replaced"`
	Deleted  int `json:"deleted"`
}

// Get возвращает предложение предмета на площадке сборщика.
func (h *offerHandler) Get(w http.ResponseWriter, r *http.Request) {
	platformID, key, ok := h.offerAddress(w, r)
	if !ok {
		return
	}
	found, err := h.service.Get(r.Context(), platformID, key)
	if err != nil {
		WriteAppError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, offerBody{SKU: key.SKU, Name: found.Name, Side: string(key.Side), Price: found.Price})
}

// Put создает или заменяет предложение предмета на площадке сборщика.
func (h *offerHandler) Put(w http.ResponseWriter, r *http.Request) {
	platformID, key, ok := h.offerAddress(w, r)
	if !ok {
		return
	}

	var body struct {
		Name  string `json:"name"`
		Price *int64 `json:"price"`
	}
	if !DecodeJSON(w, r, offerMaxBodyBytes, &body) {
		return
	}

	if body.Price == nil {
		WriteError(w, http.StatusUnprocessableEntity, CodeInvalidRequest)
		return
	}
	set, err := model.NewOffer(key, *body.Price)
	if err != nil {
		WriteAppError(w, r, err)
		return
	}
	if body.Name != "" {
		name, err := model.NewName(body.Name)
		if err != nil {
			WriteAppError(w, r, err)
			return
		}
		set.Name = name.String()
	}

	result, err := h.service.Apply(r.Context(), platformID, model.OfferChanges{
		Set: []model.Offer{set},
	})
	if err != nil {
		WriteAppError(w, r, err)
		return
	}

	responseOffer, err := h.service.Get(r.Context(), platformID, key)
	if err != nil {
		WriteAppError(w, r, err)
		return
	}
	response := offerBody{SKU: key.SKU, Name: responseOffer.Name, Side: string(key.Side), Price: set.Price}
	if result.Created > 0 {
		w.Header().Set("Location", r.URL.EscapedPath())
		WriteJSON(w, http.StatusCreated, response)
		return
	}

	WriteJSON(w, http.StatusOK, response)
}

// Delete удаляет предложение предмета с площадки сборщика.
func (h *offerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	platformID, key, ok := h.offerAddress(w, r)
	if !ok {
		return
	}

	result, err := h.service.Apply(
		r.Context(),
		platformID,
		model.OfferChanges{Delete: []model.OfferKey{key}},
	)
	if err != nil {
		WriteAppError(w, r, err)
		return
	}

	if result.Deleted == 0 {
		WriteError(w, http.StatusNotFound, CodeNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// PostBatch применяет набор созданий, замен и удалений предложений площадки сборщика.
// Возвращает количество выполненных изменений каждого вида.
func (h *offerHandler) PostBatch(w http.ResponseWriter, r *http.Request) {
	platformID, ok := PlatformID(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, CodeUnauthorized)
		return
	}

	var body struct {
		Set    []offerInput   `json:"set"`
		Delete []offerKeyBody `json:"delete"`
	}
	if !DecodeJSON(w, r, offerMaxBodyBytes, &body) {
		return
	}

	if len(body.Set) == 0 && len(body.Delete) == 0 {
		WriteError(w, http.StatusUnprocessableEntity, CodeInvalidRequest)
		return
	}

	changes := model.OfferChanges{
		Set:    make([]model.Offer, 0, len(body.Set)),
		Delete: make([]model.OfferKey, 0, len(body.Delete)),
	}

	for _, item := range body.Set {
		if item.Price == nil {
			WriteError(w, http.StatusUnprocessableEntity, CodeInvalidRequest)
			return
		}
		key, err := offerKeyOf(item.SKU, item.Side)
		if err != nil {
			WriteAppError(w, r, err)
			return
		}

		set, err := model.NewOffer(key, *item.Price)
		if err != nil {
			WriteAppError(w, r, err)
			return
		}
		if item.Name != "" {
			name, err := model.NewName(item.Name)
			if err != nil {
				WriteAppError(w, r, err)
				return
			}
			set.Name = name.String()
		}

		changes.Set = append(changes.Set, set)
	}

	for _, item := range body.Delete {
		key, err := offerKeyOf(item.SKU, item.Side)
		if err != nil {
			WriteAppError(w, r, err)
			return
		}

		changes.Delete = append(changes.Delete, key)
	}

	result, err := h.service.Apply(r.Context(), platformID, changes)
	if err != nil {
		WriteAppError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusOK, offerBatchResult{
		Created:  result.Created,
		Replaced: result.Replaced,
		Deleted:  result.Deleted,
	})
}

// offerAddress извлекает площадку сборщика и ключ предложения из запроса.
// При ошибке записывает HTTP-ответ и возвращает false.
func (h *offerHandler) offerAddress(w http.ResponseWriter, r *http.Request) (uuid.UUID, model.OfferKey, bool) {
	platformID, ok := PlatformID(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, CodeUnauthorized)
		return uuid.Nil, model.OfferKey{}, false
	}

	key, err := offerKeyOf(r.PathValue("sku"), r.PathValue("side"))
	if err != nil {
		WriteError(w, http.StatusNotFound, CodeNotFound)
		return uuid.Nil, model.OfferKey{}, false
	}

	return platformID, key, true
}

// offerKeyOf проверяет SKU и сторону и создает ключ предложения.
func offerKeyOf(sku, side string) (model.OfferKey, error) {
	itemSKU, err := model.NewName(sku)
	if err != nil {
		return model.OfferKey{}, err
	}

	offerSide, err := model.ParseSide(side)
	if err != nil {
		return model.OfferKey{}, err
	}

	return model.OfferKey{SKU: itemSKU.String(), Side: offerSide}, nil
}
