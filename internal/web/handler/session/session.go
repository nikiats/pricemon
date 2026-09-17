package session

import (
	"context"
	"net/http"

	"pricemon/internal/httpx"
	"pricemon/internal/web/handler/auth"
	"pricemon/internal/web/model"
)

const maxBodyBytes = 1 << 20

type Service interface {
	Authenticate(ctx context.Context, email, password string) (model.Session, error)
	RevokeToken(ctx context.Context, principal model.Principal) error
}

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{service: service}
}

type session struct {
	AccessToken string `json:"accessToken"`
	ExpiresIn   int64  `json:"expiresIn"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !httpx.DecodeJSON(w, r, maxBodyBytes, &body) {
		return
	}

	issued, err := h.service.Authenticate(r.Context(), body.Email, body.Password)
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, session{
		AccessToken: issued.AccessToken,
		ExpiresIn:   issued.ExpiresIn,
	})
}

func (h *Handler) DeleteCurrent(w http.ResponseWriter, r *http.Request) {
	principal, ok := auth.Principal(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized)
		return
	}

	if err := h.service.RevokeToken(r.Context(), principal); err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
