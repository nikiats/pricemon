package handler

import (
	"context"
	"net/http"

	"pricemon/internal/httpx"
	"pricemon/internal/web/model"
)

type principalKey struct{}

func (h *Handler) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := httpx.BearerToken(r)
		if !ok {
			httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized)
			return
		}

		principal, err := h.service.AuthorizeToken(r.Context(), token)
		if err != nil {
			httpx.WriteAppError(w, r, err)
			return
		}

		ctx := context.WithValue(r.Context(), principalKey{}, principal)
		next(w, r.WithContext(httpx.WithActor(ctx, principal.UserID)))
	}
}

func (h *Handler) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		principal, _ := contextPrincipal(r.Context())

		allowed, err := h.service.HasAdminPrivilege(r.Context(), principal.UserID)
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

func contextPrincipal(ctx context.Context) (model.Principal, bool) {
	principal, ok := ctx.Value(principalKey{}).(model.Principal)
	return principal, ok
}
