// "router" package contains function for creating `*chi.Mux` for metrics server.
package router

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/andidu/metrics/internal/handler"
)

// Creates a new metrics router.
func MetricsRouter(handler handler.Handler) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.SetHeader("Content-Type", "text/plain; charset=utf-8"))
	r.Get("/value/{type}/{name}", handler.HandleGet)
	r.Post("/value/", handler.Value)
	r.Post("/update/", handler.HandleUpdate)
	r.Post("/updates/", handler.HandleUpdates)
	r.HandleFunc("/update/{type}/{name}/{value}", handler.HandleUpdateTypeNameValue)
	r.Get("/ping", handler.HandlePing)
	r.HandleFunc("/", handler.HandleDefault)

	return r
}
