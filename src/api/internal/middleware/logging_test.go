package middleware_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Dumdart/SimNotes/src/api/internal/middleware"
	"github.com/go-chi/chi"
	"github.com/sirupsen/logrus"
)

func TestLogRequestsRecordsResponseAndOmitsRequestData(t *testing.T) {
	var output bytes.Buffer
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.SetOutput(&output)
	router := chi.NewRouter()
	router.Use(middleware.LogRequests(logger))
	router.Post("/notes/{id}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte("private-response"))
	})

	seenIDs := make(map[string]bool)
	for _, tt := range []struct {
		method string
		path   string
		route  string
		status int
		bytes  int
		level  string
	}{
		{http.MethodPost, "/notes/private-id?token=private-query", "/notes/{id}", http.StatusCreated, len("private-response"), "info"},
		{http.MethodGet, "/private-path", "unmatched", http.StatusNotFound, len("404 page not found\n"), "warning"},
	} {
		output.Reset()
		request := httptest.NewRequest(tt.method, tt.path, strings.NewReader("private-body"))
		request.Header.Set("Authorization", "private-header")
		request.Header.Set("X-Request-ID", "private-request-id")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != tt.status {
			t.Fatalf("response status = %d, want %d", response.Code, tt.status)
		}
		if strings.Contains(output.String(), "private-") {
			t.Fatalf("log contains private data: %s", &output)
		}

		var entry struct {
			ID       string   `json:"request_id"`
			Method   string   `json:"method"`
			Route    string   `json:"route"`
			Status   int      `json:"status"`
			Bytes    int      `json:"bytes"`
			Duration *float64 `json:"duration_ms"`
			Level    string   `json:"level"`
		}
		if err := json.Unmarshal(output.Bytes(), &entry); err != nil {
			t.Fatal(err)
		}
		if entry.ID == "" || seenIDs[entry.ID] {
			t.Fatalf("request ID %q is empty or reused", entry.ID)
		}
		seenIDs[entry.ID] = true
		if entry.Method != tt.method || entry.Route != tt.route || entry.Status != tt.status || entry.Bytes != tt.bytes || entry.Level != tt.level || entry.Duration == nil || *entry.Duration < 0 {
			t.Fatalf("unexpected request log for %s %s: %s", tt.method, tt.path, &output)
		}
	}
}

func TestLogRequestsCorrelatesPanicsWithServerErrors(t *testing.T) {
	var output bytes.Buffer
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.SetOutput(&output)
	router := chi.NewRouter()
	router.Use(middleware.LogRequests(logger))
	router.Get("/panic", func(http.ResponseWriter, *http.Request) {
		panic("private-panic-message")
	})

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/panic", nil))
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("response status = %d, want 500", response.Code)
	}
	if strings.Contains(output.String(), "private-panic-message") || strings.Contains(response.Body.String(), "private-panic-message") {
		t.Fatal("panic value leaked")
	}

	decoder := json.NewDecoder(&output)
	var panicEntry, requestEntry struct {
		ID     string `json:"request_id"`
		Route  string `json:"route"`
		Status int    `json:"status"`
		Stack  string `json:"stack"`
		Level  string `json:"level"`
	}
	if err := decoder.Decode(&panicEntry); err != nil {
		t.Fatal(err)
	}
	if err := decoder.Decode(&requestEntry); err != nil {
		t.Fatal(err)
	}
	if panicEntry.ID == "" || panicEntry.ID != requestEntry.ID || panicEntry.Route != "/panic" || panicEntry.Stack == "" || panicEntry.Level != "error" || requestEntry.Status != http.StatusInternalServerError || requestEntry.Level != "error" {
		t.Fatalf("unexpected panic or completion records: %+v %+v", panicEntry, requestEntry)
	}
}
