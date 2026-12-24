package middleware_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Dumdart/SimNotes/src/api/internal/middleware"
)

func TestAuthorization(t *testing.T) {
	const apiKey = "test-api-key"

	tests := []struct {
		name          string
		authorization string
		omitHeader    bool
		wantStatus    int
	}{
		{name: "valid key", authorization: apiKey, wantStatus: http.StatusNoContent},
		{name: "wrong key", authorization: "wrong-key", wantStatus: http.StatusUnauthorized},
		{name: "missing header", omitHeader: true, wantStatus: http.StatusUnauthorized},
		{name: "empty header", authorization: "", wantStatus: http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls++
				w.WriteHeader(http.StatusNoContent)
			})
			request := httptest.NewRequest(http.MethodGet, "/notes", nil)
			if !tt.omitHeader {
				request.Header.Set("Authorization", tt.authorization)
			}
			response := httptest.NewRecorder()
			middleware.Authorization(apiKey)(next).ServeHTTP(response, request)

			if response.Code != tt.wantStatus {
				t.Errorf("response status = %d, want %d", response.Code, tt.wantStatus)
			}
			if tt.wantStatus == http.StatusNoContent {
				if calls != 1 {
					t.Errorf("downstream handler called %d times, want 1", calls)
				}
				return
			}

			if calls != 0 {
				t.Errorf("downstream handler called %d times, want 0", calls)
			}
			var body struct {
				Code    int    `json:"Code"`
				Message string `json:"Message"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatalf("expected a JSON error response: %v", err)
			}
			if body.Code != http.StatusUnauthorized || body.Message == "" {
				t.Errorf("expected a JSON error with code 401 and an error message, got %+v", body)
			}
		})
	}
}
