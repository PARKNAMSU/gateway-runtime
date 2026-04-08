package grserver

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type RouterDeps struct {
	EnableMetrics bool
	EnablePprof   bool
}

func NewRouter(deps RouterDeps, h Handlers) http.Handler {
	r := chi.NewRouter()

	// middleware
	r.Use(Recoverer)
	r.Use(RequestID)
	r.Use(AccessLog)
	r.Use(MaxBody(10 << 20)) // 10MB default (override하려면 wiring에서 바꿔도 됨)

	// probes
	r.Get("/healthz", h.Healthz)
	r.Get("/readyz", h.Readyz)

	// optional
	if deps.EnableMetrics {
		r.Handle("/metrics", promhttp.Handler())
	}

	if deps.EnablePprof {
		// pprof는 별도 subrouter로 enable하는 패턴 권장
		mountPprof(r)
	}

	// gateway proxy entry
	r.Mount("/", h.ProxyRouter())

	return r
}