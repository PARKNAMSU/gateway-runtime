package app

import (
	"net/http"

	"github.com/PARKNAMSU/gateway-runtime/internal/config"
	"github.com/PARKNAMSU/gateway-runtime/internal/grserver"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type App struct {
	Server *grserver.Server
	Log    *zap.Logger
}

type handlers struct {
	log   *zap.Logger
	proxy *grserver.Proxy
}

func (h *handlers) Healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func (h *handlers) Readyz(w http.ResponseWriter, r *http.Request) {
	// 예: policy store/redis 연결 확인 등을 여기에 추가
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ready"))
}

func (h *handlers) ProxyRouter() chi.Router {
	r := chi.NewRouter()
	r.Route("/api", func(r chi.Router) {
		r.Handle("/*", h.proxy.Handler())
	})
	return r
}

func New(cfg config.Config, log *zap.Logger) (*App, error) {
	proxy, err := grserver.NewProxy(cfg.UpstreamBase)
	if err != nil {
		return nil, err
	}

	h := &handlers{log: log, proxy: proxy}

	router := grserver.NewRouter(grserver.RouterDeps{
		EnableMetrics: cfg.EnableMetrics,
		EnablePprof:   cfg.EnablePprof,
	}, h)

	// logger를 context에 주입
	handler := grserver.WithLogger(log)(router)

	srv := grserver.New(cfg.HTTPAddr, handler, cfg.ReadTimeout, cfg.WriteTimeout, cfg.IdleTimeout)

	return &App{Server: srv, Log: log}, nil
}