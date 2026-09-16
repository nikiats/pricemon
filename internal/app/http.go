package app

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"

	"pricemon/internal/httpx"
)

const (
	requestIDHeader = "X-Request-Id"
	probeTimeout    = 2 * time.Second
)

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func rootHandler(handler http.Handler, ready func(ctx context.Context) error) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /readyz", readyHandler(ready))
	mux.Handle("/", handler)

	return observe(mux)
}

func readyHandler(ready func(ctx context.Context) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if ready == nil {
			w.WriteHeader(http.StatusOK)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), probeTimeout)
		defer cancel()

		if err := ready(ctx); err != nil {
			slog.WarnContext(ctx, "readiness probe failed", "error", err)
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}

func observe(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(requestIDHeader)
		if id == "" {
			id = uuid.NewString()
		}

		ctx := httpx.WithRequestID(r.Context(), id)
		w.Header().Set(requestIDHeader, id)

		writer := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		started := time.Now()

		defer func() {
			if recovered := recover(); recovered != nil {
				slog.ErrorContext(ctx, "handler panicked",
					"method", r.Method, "path", r.URL.Path, "panic", recovered)

				if writer.status == http.StatusOK {
					writer.WriteHeader(http.StatusInternalServerError)
				}
			}

			slog.InfoContext(ctx, "request handled",
				"method", r.Method,
				"path", r.URL.Path,
				"status", writer.status,
				"duration", time.Since(started).String(),
			)
		}()

		next.ServeHTTP(writer, r.WithContext(ctx))
	})
}
