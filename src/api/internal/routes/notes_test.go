package routes_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Dumdart/SimNotes/src/api/internal/handlers"
	"github.com/Dumdart/SimNotes/src/api/internal/models"
	"github.com/Dumdart/SimNotes/src/api/internal/routes"
	"github.com/go-chi/chi"
)

func TestIndividualNoteRoutes(t *testing.T) {
	router := chi.NewRouter()
	routes.Routes(router)

	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		if !router.Match(chi.NewRouteContext(), method, "/checklists/1/notes/2") {
			t.Errorf("%s should match a note within a checklist", method)
		}
		if router.Match(chi.NewRouteContext(), method, "/notes/2") {
			t.Errorf("%s should not match a note without a checklist", method)
		}
	}
}

func TestGetNotesRoute(t *testing.T) {
	router := chi.NewRouter()
	handlers.Handler(router)
	routes.Routes(router)

	server := httptest.NewServer(router)
	defer server.Close()

	response, err := server.Client().Get(server.URL + "/notes")
	if err != nil {
		t.Fatalf("GET /notes: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusOK)
	}
	if contentType := response.Header.Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", contentType)
	}

	var body models.NotesResponse
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode notes response: %v", err)
	}

	expected := []models.Note{
		{Id: 1, Content: "Milk", Is_checked: true, Created_at: time.Date(2026, time.November, 15, 9, 1, 0, 0, time.UTC)},
		{Id: 2, Content: "Bread", Created_at: time.Date(2026, time.November, 15, 9, 2, 0, 0, time.UTC)},
		{Id: 3, Content: "Ginger", Created_at: time.Date(2026, time.November, 15, 9, 3, 0, 0, time.UTC)},
		{Id: 4, Content: "Do the laundry", Is_checked: true, Created_at: time.Date(2026, time.November, 15, 10, 1, 0, 0, time.UTC)},
		{Id: 5, Content: "Water the plants", Created_at: time.Date(2026, time.November, 15, 10, 2, 0, 0, time.UTC)},
		{Id: 6, Content: "Clean the kitchen", Created_at: time.Date(2026, time.November, 15, 10, 3, 0, 0, time.UTC)},
	}
	if len(body.Notes) != len(expected) {
		t.Fatalf("received %d notes, want %d", len(body.Notes), len(expected))
	}
	for i, want := range expected {
		got := body.Notes[i]
		if got.Id != want.Id || got.Content != want.Content || got.Is_checked != want.Is_checked || !got.Created_at.Equal(want.Created_at) {
			t.Errorf("notes[%d] = %+v, want %+v", i, got, want)
		}
	}
}

func TestNotesRouteRejectsPost(t *testing.T) {
	router := chi.NewRouter()
	handlers.Handler(router)
	routes.Routes(router)

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/notes", nil))

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
}
