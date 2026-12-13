package routes_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Dumdart/SimNotes/src/api/internal/handlers"
	"github.com/go-chi/chi"
)

func TestDocsRoutes(t *testing.T) {
	const spec = "openapi: 3.0.3\ninfo: {title: Test API, version: 1.0.0}\npaths: {}\n"
	router := chi.NewRouter()
	handlers.Handler(router)
	handlers.RegisterApiDocs(router, []byte(spec))

	for _, path := range []string{"/docs", "/docs/"} {
		t.Run(path, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
			if response.Code != http.StatusFound {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusFound)
			}
			if location := response.Header().Get("Location"); location != "/docs/index.html" {
				t.Errorf("Location = %q, want /docs/index.html", location)
			}
		})
	}

	t.Run("Swagger UI", func(t *testing.T) {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/docs/index.html", nil))
		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
		}
		html := strings.ReplaceAll(response.Body.String(), `\/`, `/`)
		if !strings.Contains(html, `url: "/openapi.yaml"`) {
			t.Error("Swagger UI does not reference /openapi.yaml")
		}
	})

	t.Run("OpenAPI spec", func(t *testing.T) {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/openapi.yaml", nil))
		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
		}
		if contentType := response.Header().Get("Content-Type"); contentType != "application/yaml" {
			t.Errorf("Content-Type = %q, want application/yaml", contentType)
		}
		if body := response.Body.String(); body != spec {
			t.Errorf("body = %q, want %q", body, spec)
		}
	})
}
