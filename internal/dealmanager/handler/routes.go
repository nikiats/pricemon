package handler

import "net/http"

const apiPrefix = "/v1"

type middleware func(http.HandlerFunc) http.HandlerFunc

func middlewareChain(middlewareFuncs ...middleware) middleware {
	return func(final http.HandlerFunc) http.HandlerFunc {
		for i := len(middlewareFuncs) - 1; i >= 0; i-- {
			final = middlewareFuncs[i](final)
		}
		return final
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	api := http.NewServeMux()
	h.registerAPI(api)

	mux.Handle(apiPrefix+"/", http.StripPrefix(apiPrefix, api))
}

func (h *Handler) registerAPI(mux *http.ServeMux) {
	web := middlewareChain(h.ServiceAuth)

	mux.HandleFunc("GET /settings", web(h.GetSettings))
	mux.HandleFunc("PUT /settings", web(h.PutSettings))
}
