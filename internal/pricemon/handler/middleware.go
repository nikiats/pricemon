package handler

import (
	"context"
	"net/http"

	"pricemon/internal/httpx"
)

type platformIDKey struct{}

func (h *Handler) CollectorAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := httpx.BearerToken(r)
		if !ok {
			httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized)
			return
		}

		collector, err := h.service.ResolveCollector(r.Context(), token)
		if err != nil {
			httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), platformIDKey{}, collector.PlatformID)
		next(w, r.WithContext(ctx))
	}
}

func (h *Handler) ServiceAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := httpx.BearerToken(r)
		if !ok {
			httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized)
			return
		}

		if !h.service.IsServiceToken(token) {
			httpx.WriteError(w, http.StatusForbidden, httpx.CodeForbidden)
			return
		}

		next(w, r)
	}
}

func contextPlatformID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(platformIDKey{}).(int64)
	return id, ok
}
