package grserver

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Handlers interface {
	Healthz(w http.ResponseWriter, r *http.Request)
	Readyz(w http.ResponseWriter, r *http.Request)
	ProxyRouter() chi.Router
}