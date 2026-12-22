package http

import (
	"context"
	"net/http"

	"pricemon/internal/service"
	"pricemon/web"
)

// NewHandler создает HTTP-обработчик API и веб-интерфейса.
func NewHandler(platformService platformService, collectorsService collectorsAPI, offerService offerService, reader Reader, sessions *service.Sessions, ready func(context.Context) error) http.Handler {
	platforms := newPlatformHandler(platformService)
	collectors := newCollectorHandler(collectorsService)
	offers := newOfferHandler(offerService)
	deals := newDealHandler(reader)
	session := sessionHandler{sessions: sessions}
	auth := authentication{sessions: sessions, collectors: collectorsService}
	health := readinessHandler{check: ready}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/sessions", session.Login)
	mux.HandleFunc("DELETE /v1/sessions/current", auth.session(session.Logout))

	mux.HandleFunc("GET /v1/items/{sku}/offers/{side}", auth.collector(offers.Get))
	mux.HandleFunc("PUT /v1/items/{sku}/offers/{side}", auth.collector(offers.Put))
	mux.HandleFunc("DELETE /v1/items/{sku}/offers/{side}", auth.collector(offers.Delete))
	mux.HandleFunc("POST /v1/offers/batch", auth.collector(offers.PostBatch))

	mux.HandleFunc("GET /v1/deals", auth.session(deals.List))
	mux.HandleFunc("GET /v1/platforms", auth.session(platforms.List))
	mux.HandleFunc("GET /v1/platforms/{platformId}", auth.session(platforms.Get))
	mux.HandleFunc("POST /v1/platforms", auth.session(platforms.Create))
	mux.HandleFunc("DELETE /v1/platforms/{platformId}", auth.session(platforms.Delete))
	mux.HandleFunc("GET /v1/collectors", auth.session(collectors.List))
	mux.HandleFunc("GET /v1/collectors/{collectorId}", auth.session(collectors.Get))
	mux.HandleFunc("POST /v1/collectors", auth.session(collectors.Create))
	mux.HandleFunc("DELETE /v1/collectors/{collectorId}", auth.session(collectors.Delete))
	mux.HandleFunc("POST /v1/collectors/{collectorId}/api-key", auth.session(collectors.RotateAPIKey))

	mux.HandleFunc("GET /{$}", web.Page("index.html"))
	mux.HandleFunc("GET /login", web.Page("login.html"))
	mux.HandleFunc("GET /menu", web.Page("menu.html"))
	mux.HandleFunc("GET /summary", web.Page("summary.html"))
	mux.HandleFunc("GET /admin", web.Page("admin.html"))
	mux.HandleFunc("GET /admin/platforms", web.Page("platforms.html"))
	mux.HandleFunc("GET /admin/collectors", web.Page("collectors.html"))
	mux.HandleFunc("GET /css/", web.Assets("/css/", "css"))
	mux.HandleFunc("GET /js/", web.Assets("/js/", "js"))
	mux.Handle("GET /readyz", health)

	return mux
}

// readinessHandler проверяет готовность приложения к обработке запросов.
type readinessHandler struct {
	check func(context.Context) error
}

// ServeHTTP возвращает состояние готовности приложения.
func (h readinessHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := h.check(r.Context()); err != nil {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
}
