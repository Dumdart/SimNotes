package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/go-chi/chi"
)

func TestDevDocsWithAPIKey(t *testing.T) {
	wantSpec, err := os.ReadFile("openapi.yml")
	if err != nil {
		t.Fatal(err)
	}
	if len(wantSpec) == 0 {
		t.Fatal("openapi.yml is empty")
	}

	router := chi.NewRouter()
	registerRoutes(router, "dev", "test-api-key")
	for _, tt := range []struct {
		path   string
		status int
	}{
		{"/docs", http.StatusFound},
		{"/docs/index.html", http.StatusOK},
		{"/docs/swagger-ui-bundle.js", http.StatusOK},
		{"/openapi.yaml", http.StatusOK},
	} {
		t.Run(tt.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if response.Code != tt.status {
				t.Fatalf("status = %d, want %d", response.Code, tt.status)
			}
			if tt.path == "/openapi.yaml" && !bytes.Equal(response.Body.Bytes(), wantSpec) {
				t.Error("served specification differs from openapi.yml")
			}
		})
	}

}

func TestAPIRoutesRequireConfiguredKey(t *testing.T) {
	const key = "test-api-key"
	router := chi.NewRouter()
	registerRoutes(router, "dev", key)
	for _, path := range []string{"/", "/notes", "/checklists"} {
		t.Run(path, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
			if response.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
			}
			var body struct {
				Code int `json:"Code"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil || body.Code != http.StatusUnauthorized {
				t.Errorf("expected a JSON error with code 401, got %q", response.Body.String())
			}
		})
	}

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Authorization", key)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("authenticated health status = %d, want %d", response.Code, http.StatusOK)
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil || body.Status != "ok" {
		t.Errorf("expected a JSON health response, got %q", response.Body.String())
	}
}
