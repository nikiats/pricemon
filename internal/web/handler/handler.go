package handler

import (
	"context"
	"net/http"

	"pricemon/internal/httpx"
	"pricemon/internal/web/config"
	"pricemon/internal/web/model"
)

const maxBodyBytes = 1 << 20

type webService interface {
	CreateUser(ctx context.Context, email string, password string) (model.User, error)
	Authenticate(ctx context.Context, email string, password string) (model.Session, error)
	AuthorizeToken(ctx context.Context, token string) (model.Principal, error)
	RevokeToken(ctx context.Context, principal model.Principal) error
	HasAdminPrivilege(ctx context.Context, userID string) (bool, error)
}

type Handler struct {
	service     webService
	pricemon    http.Handler
	dealmanager http.Handler
}

func New(service webService, upstreams config.Upstreams) (*Handler, error) {
	pricemon, err := newProxy(upstreams.Pricemon, upstreams.PricemonToken)
	if err != nil {
		return nil, err
	}

	dealmanager, err := newProxy(upstreams.Dealmanager, upstreams.DealmanagerToken)
	if err != nil {
		return nil, err
	}

	return &Handler{
		service:     service,
		pricemon:    pricemon,
		dealmanager: dealmanager,
	}, nil
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type session struct {
	AccessToken string `json:"accessToken"`
	ExpiresIn   int64  `json:"expiresIn"`
}

func decodeCredentials(w http.ResponseWriter, r *http.Request) (credentials, bool) {
	var body credentials
	if !httpx.DecodeJSON(w, r, maxBodyBytes, &body) {
		return body, false
	}

	return body, true
}

func (h *Handler) Signup(w http.ResponseWriter, r *http.Request) {
	body, ok := decodeCredentials(w, r)
	if !ok {
		return
	}

	_, err := h.service.CreateUser(r.Context(), body.Email, body.Password)
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	body, ok := decodeCredentials(w, r)
	if !ok {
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

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	principal, ok := contextPrincipal(r.Context())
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
