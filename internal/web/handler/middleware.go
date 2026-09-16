package handler

import (
	"context"
	"net/http"

	"pricemon/internal/httpx"
)

type userIDKey struct{}

func (h *Handler) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := httpx.BearerToken(r)
		if !ok {
			httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized)
			return
		}

		userID, err := h.service.ParseToken(token)
		if err != nil {
			httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey{}, userID)
		next(w, r.WithContext(ctx))
	}
}

func (h *Handler) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := contextUserID(r.Context())

		allowed, err := h.service.HasAdminPrivilege(r.Context(), userID)
		switch {
		case err != nil:
			httpx.WriteAppError(w, r, err)
		case !allowed:
			httpx.WriteError(w, http.StatusForbidden, httpx.CodeForbidden)
		default:
			next(w, r)
		}
	}
}

func contextUserID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(userIDKey{}).(string)
	return id, ok
}
