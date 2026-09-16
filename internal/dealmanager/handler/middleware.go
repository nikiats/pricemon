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

		if !h.service.IsServiceToken(token) {
			httpx.WriteError(w, http.StatusForbidden, httpx.CodeForbidden)
			return
		}

		next(w, r)
	}
}
