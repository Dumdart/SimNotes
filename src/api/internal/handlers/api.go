package handlers

import (
	"net/http"

	"github.com/Dumdart/SimNotes/src/api/internal/middleware"
	"github.com/go-chi/chi"
	chimiddleware "github.com/go-chi/chi/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

func Handler(r *chi.Mux) {
	r.Use(chimiddleware.StripSlashes) // Remove last slash from routes
	r.Use(middleware.Authorization)
}

func RegisterApiDocs(r *chi.Mux, openAPISpec []byte) {
	r.Get("/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		w.Write(openAPISpec)
	})

	r.Get("/docs", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/docs/index.html", http.StatusFound)
	})
	r.Get("/docs/*", httpSwagger.Handler(
		httpSwagger.URL("/openapi.yaml"),
	))
}
