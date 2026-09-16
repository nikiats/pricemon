package offer

import (
	"context"
	"net/http"

	"pricemon/internal/httpx"
	"pricemon/internal/pricemon/handler/auth"
	"pricemon/internal/pricemon/model"
)

const maxBodyBytes = 4 << 20

type Service interface {
	ApplyOfferChanges(ctx context.Context, platformID int64, changes model.OfferChanges) (model.OfferBatchResult, error)
}

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{service: service}
}

type offerKeyBody struct {
	Name string `json:"name"`
	Side string `json:"side"`
}

type offerBody struct {
	Name  string `json:"name"`
	Side  string `json:"side"`
	Price int64  `json:"price"`
}

type offerBatchResult struct {
	Created  int `json:"created"`
	Replaced int `json:"replaced"`
	Deleted  int `json:"deleted"`
}

func (h *Handler) Put(w http.ResponseWriter, r *http.Request) {
	platformID, key, ok := h.offerAddress(w, r)
	if !ok {
		return
	}

	var body struct {
		Price int64 `json:"price"`
	}
	if !httpx.DecodeJSON(w, r, maxBodyBytes, &body) {
		return
	}

	set, err := model.NewOffer(key, body.Price)
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	result, err := h.service.ApplyOfferChanges(r.Context(), platformID, model.OfferChanges{
		Set: []model.Offer{set},
	})
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	response := offerBody{Name: key.ItemName.String(), Side: string(key.Side), Price: set.Price}
	if result.Created > 0 {
		w.Header().Set("Location", r.URL.Path)
		httpx.WriteJSON(w, http.StatusCreated, response)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, response)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	platformID, key, ok := h.offerAddress(w, r)
	if !ok {
		return
	}

	result, err := h.service.ApplyOfferChanges(
		r.Context(),
		platformID,
		model.OfferChanges{Delete: []model.OfferKey{key}},
	)
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	if result.Deleted == 0 {
		httpx.WriteError(w, http.StatusNotFound, httpx.CodeNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) PostBatch(w http.ResponseWriter, r *http.Request) {
	platformID, ok := auth.PlatformID(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized)
		return
	}

	var body struct {
		Set    []offerBody    `json:"set"`
		Delete []offerKeyBody `json:"delete"`
	}
	if !httpx.DecodeJSON(w, r, maxBodyBytes, &body) {
		return
	}

	if len(body.Set) == 0 && len(body.Delete) == 0 {
		httpx.WriteError(w, http.StatusUnprocessableEntity, httpx.CodeInvalidRequest)
		return
	}

	changes := model.OfferChanges{
		Set:    make([]model.Offer, 0, len(body.Set)),
		Delete: make([]model.OfferKey, 0, len(body.Delete)),
	}

	for _, item := range body.Set {
		key, err := offerKeyOf(item.Name, item.Side)
		if err != nil {
			httpx.WriteAppError(w, r, err)
			return
		}

		set, err := model.NewOffer(key, item.Price)
		if err != nil {
			httpx.WriteAppError(w, r, err)
			return
		}

		changes.Set = append(changes.Set, set)
	}

	for _, item := range body.Delete {
		key, err := offerKeyOf(item.Name, item.Side)
		if err != nil {
			httpx.WriteAppError(w, r, err)
			return
		}

		changes.Delete = append(changes.Delete, key)
	}

	result, err := h.service.ApplyOfferChanges(r.Context(), platformID, changes)
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, offerBatchResult{
		Created:  result.Created,
		Replaced: result.Replaced,
		Deleted:  result.Deleted,
	})
}

func (h *Handler) offerAddress(w http.ResponseWriter, r *http.Request) (int64, model.OfferKey, bool) {
	platformID, ok := auth.PlatformID(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized)
		return 0, model.OfferKey{}, false
	}

	key, err := offerKeyOf(r.PathValue("itemName"), r.PathValue("side"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, httpx.CodeNotFound)
		return 0, model.OfferKey{}, false
	}

	return platformID, key, true
}

func offerKeyOf(name, side string) (model.OfferKey, error) {
	itemName, err := model.NewName(name)
	if err != nil {
		return model.OfferKey{}, err
	}

	offerSide, err := model.ParseSide(side)
	if err != nil {
		return model.OfferKey{}, err
	}

	return model.OfferKey{ItemName: itemName, Side: offerSide}, nil
}
