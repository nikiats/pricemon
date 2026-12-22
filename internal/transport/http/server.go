package http

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"pricemon/internal/domain"
	"pricemon/internal/service"
	"pricemon/web"
)

type platformIDKey struct{}

// PlatformID возвращает ID площадки сборщика из контекста запроса.
func PlatformID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(platformIDKey{}).(uuid.UUID)
	return id, ok
}

// collectorsAPI определяет действия со сборщиками и поиск сборщика по ключу.
type collectorsAPI interface {
	collectorService
	Resolve(context.Context, string) (domain.Collector, error)
}

// NewHandler создает HTTP-обработчик API и веб-интерфейса.
// Запросы сборщиков проверяются по ключу доступа, запросы администратора — по токену сессии.
// ready проверяет готовность приложения к обработке запросов.
func NewHandler(platformService platformService, collectorsService collectorsAPI, offerService offerService, reader Reader, sessions *service.Sessions, ready func(context.Context) error) http.Handler {
	platforms := newPlatformHandler(platformService)
	collectors := newCollectorHandler(collectorsService)
	offers := newOfferHandler(offerService)
	dealReader := newDealHandler(reader)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/sessions", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Login    string `json:"login"`
			Password string `json:"password"`
		}
		if !DecodeJSON(w, r, 1<<20, &body) {
			return
		}
		token, ttl, err := sessions.Login(r.Context(), body.Login, body.Password)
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
	})
	authorized := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			token, ok := BearerToken(r)
			if !ok {
				WriteError(w, 401, CodeUnauthorized)
				return
			}
			_, err := sessions.Authorize(r.Context(), token)
			if err != nil {
				if errors.Is(err, service.ErrInvalidSession) {
					WriteError(w, http.StatusUnauthorized, CodeUnauthorized)
				} else {
					WriteAppError(w, r, err)
				}
				return
			}
			next(w, r)
		}
	}
	collector := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			token, ok := BearerToken(r)
			if !ok {
				WriteError(w, 401, CodeUnauthorized)
				return
			}
			found, err := collectorsService.Resolve(r.Context(), token)
			if err != nil {
				if errors.Is(err, service.ErrCollectorNotFound) {
					WriteError(w, http.StatusUnauthorized, CodeUnauthorized)
				} else {
					WriteAppError(w, r, err)
				}
				return
			}
			next(w, r.WithContext(context.WithValue(r.Context(), platformIDKey{}, found.PlatformID)))
		}
	}
	mux.HandleFunc("DELETE /v1/sessions/current", authorized(func(w http.ResponseWriter, r *http.Request) {
		token, _ := BearerToken(r)
		claims, err := sessions.Authorize(r.Context(), token)
		if err != nil {
			if errors.Is(err, service.ErrInvalidSession) {
				WriteError(w, http.StatusUnauthorized, CodeUnauthorized)
			} else {
				WriteAppError(w, r, err)
			}
			return
		}
		if err := sessions.Logout(r.Context(), claims); err != nil {
			WriteAppError(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("GET /v1/items/{itemName}/offers/{side}", collector(offers.Get))
	mux.HandleFunc("PUT /v1/items/{itemName}/offers/{side}", collector(offers.Put))
	mux.HandleFunc("DELETE /v1/items/{itemName}/offers/{side}", collector(offers.Delete))
	mux.HandleFunc("POST /v1/offers/batch", collector(offers.PostBatch))
	mux.HandleFunc("GET /v1/deals", authorized(dealReader.List))
	mux.HandleFunc("GET /v1/platforms", authorized(platforms.List))
	mux.HandleFunc("GET /v1/platforms/{platformId}", authorized(platforms.Get))
	mux.HandleFunc("POST /v1/platforms", authorized(platforms.Create))
	mux.HandleFunc("DELETE /v1/platforms/{platformId}", authorized(platforms.Delete))
	mux.HandleFunc("GET /v1/collectors", authorized(collectors.List))
	mux.HandleFunc("GET /v1/collectors/{collectorId}", authorized(collectors.Get))
	mux.HandleFunc("POST /v1/collectors", authorized(collectors.Create))
	mux.HandleFunc("DELETE /v1/collectors/{collectorId}", authorized(collectors.Delete))
	mux.HandleFunc("POST /v1/collectors/{collectorId}/api-key", authorized(collectors.RotateAPIKey))
	for route, page := range map[string]string{"/{$}": "index.html", "/login": "login.html", "/menu": "menu.html", "/summary": "summary.html", "/admin": "admin.html", "/admin/platforms": "platforms.html", "/admin/collectors": "collectors.html"} {
		mux.HandleFunc("GET "+route, web.Page(page))
	}
	mux.HandleFunc("GET /css/", web.Assets("/css/", "css"))
	mux.HandleFunc("GET /js/", web.Assets("/js/", "js"))
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := ready(r.Context()); err != nil {
			http.Error(w, "unavailable", 503)
			return
		}
		w.WriteHeader(200)
	})
	return mux
}
