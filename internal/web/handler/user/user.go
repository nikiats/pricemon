package user

import (
	"context"
	"net/http"

	"pricemon/internal/httpx"
	"pricemon/internal/web/handler/auth"
	"pricemon/internal/web/model"
)

const maxBodyBytes = 1 << 20

type Service interface {
	CreateUser(ctx context.Context, email, password string) (model.User, error)
	User(ctx context.Context, id string) (model.User, error)
}

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{service: service}
}

type user struct {
	Email string `json:"email"`
	Admin bool   `json:"admin"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !httpx.DecodeJSON(w, r, maxBodyBytes, &body) {
		return
	}

	if _, err := h.service.CreateUser(r.Context(), body.Email, body.Password); err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	principal, ok := auth.Principal(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized)
		return
	}

	found, err := h.service.User(r.Context(), principal.UserID)
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, user{Email: found.Email, Admin: found.HasAdminPrivilege})
}
