package http

import (
	"errors"
	"net/http"

	"pricemon/internal/service"
)

// sessionHandler обрабатывает вход и выход администратора.
type sessionHandler struct {
	sessions *service.Sessions
}

// Login проверяет учетные данные и выдает токен сессии.
func (h sessionHandler) Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	if !DecodeJSON(w, r, 1<<20, &body) {
		return
	}

	token, ttl, err := h.sessions.Login(r.Context(), body.Login, body.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidSession) {
			WriteError(w, http.StatusUnauthorized, CodeUnauthorized)
		} else {
			WriteAppError(w, r, err)
		}
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	WriteJSON(w, http.StatusOK, map[string]any{"accessToken": token, "expiresIn": ttl})
}

// Logout отзывает токен текущей сессии.
func (h sessionHandler) Logout(w http.ResponseWriter, r *http.Request) {
	token, _ := BearerToken(r)
	claims, err := h.sessions.Authorize(r.Context(), token)
	if err != nil {
		if errors.Is(err, service.ErrInvalidSession) {
			WriteError(w, http.StatusUnauthorized, CodeUnauthorized)
		} else {
			WriteAppError(w, r, err)
		}
		return
	}

	if err := h.sessions.Logout(r.Context(), claims); err != nil {
		WriteAppError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
