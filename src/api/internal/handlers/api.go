package handlers

import (
	"net/http"
	"os"

	"github.com/Dumdart/SimNotes/src/api/internal/middleware"
	"github.com/go-chi/chi"
	chimiddleware "github.com/go-chi/chi/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

var openAPISpec []byte = loadAPISpec()

func Handler(r *chi.Mux) {
	r.Use(chimiddleware.StripSlashes) // Remove last slash from routes
	r.Use(middleware.Authorization)
}

func RegisterApiDocs(r *chi.Mux) {
	r.Get("/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		w.Write(openAPISpec)
	})

	r.Get("/docs/*", httpSwagger.Handler(
		httpSwagger.URL("/openapi.yaml"),
	))
}

func loadAPISpec() []byte {
	data, _ := os.ReadFile("cmd/api/openapi.yml")
	return data
}
