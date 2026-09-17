package proxy

import (
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"

	"pricemon/internal/httpx"
)

const codeUpstreamUnavailable = "upstream_unavailable"

type Upstream struct {
	proxy  *httputil.ReverseProxy
	prefix string
}

func New(rawURL, serviceToken, prefix string) (*Upstream, error) {
	target, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}

	proxy := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.Out.Host = target.Host
			r.SetXForwarded()
			r.Out.Header.Del(httpx.ActorHeader)
			if actor, ok := httpx.Actor(r.In.Context()); ok {
				r.Out.Header.Set(httpx.ActorHeader, actor)
			}
			r.Out.Header.Set("Authorization", "Bearer "+serviceToken)
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			slog.ErrorContext(r.Context(), "upstream failed",
				"method", r.Method, "path", r.URL.Path, "error", err)
			httpx.WriteError(w, http.StatusBadGateway, codeUpstreamUnavailable)
		},
	}

	return &Upstream{proxy: proxy, prefix: prefix}, nil
}

func (u *Upstream) Forward(w http.ResponseWriter, r *http.Request) {
	r.URL.Path = u.prefix + r.URL.Path
	u.proxy.ServeHTTP(w, r)
}
