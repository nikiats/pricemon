package handler

import (
	"net/http"
	"strings"
)

func bearerToken(r *http.Request) (string, bool) {
	parts := strings.Fields(r.Header.Get("Authorization"))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}

	return parts[1], true
}

func (h *Handler) ServiceAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := bearerToken(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, codeUnauthorized)
			return
		}

		if !h.service.IsServiceToken(token) {
			writeError(w, http.StatusForbidden, codeForbidden)
			return
		}

		next(w, r)
	}
}
