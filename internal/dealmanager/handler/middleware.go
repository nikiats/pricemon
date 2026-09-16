package handler

import (
	"net/http"

	"pricemon/internal/httpx"
)

func (h *Handler) ServiceAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := httpx.BearerToken(r)
		if !ok {
			httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized)
			return
		}

		if !h.tokens.Match(token) {
			httpx.WriteError(w, http.StatusForbidden, httpx.CodeForbidden)
			return
		}

		ctx := r.Context()
		if actor := r.Header.Get(httpx.ActorHeader); actor != "" {
			ctx = httpx.WithActor(ctx, actor)
		}

		next(w, r.WithContext(ctx))
	}
}
