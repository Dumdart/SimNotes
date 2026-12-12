package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Dumdart/SimNotes/src/api/internal/handlers"
	"github.com/Dumdart/SimNotes/src/api/internal/models"
)

func TestGetCheckListsResponse(t *testing.T) {
	response := httptest.NewRecorder()
	handlers.GetCheckListsRoute(response, httptest.NewRequest(http.MethodGet, "/checklists", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", contentType)
	}

	var body map[string]json.RawMessage
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response object: %v", err)
	}
	var checklists []models.CheckList
	if err := json.Unmarshal(body["checklists"], &checklists); err != nil {
		t.Fatalf("decode checklists field: %v", err)
	}
	if len(checklists) != 2 || checklists[0].Name != "Cooking" || checklists[1].Name != "Weekend tasks" {
		t.Fatalf("checklists = %+v, want Cooking and Weekend tasks", checklists)
	}
	if notes := checklists[0].Notes; len(notes) != 3 || notes[0].Content != "Milk" {
		t.Errorf("Cooking notes = %+v, want three notes starting with Milk", notes)
	}
}

func TestCreateChecklistRejectsInvalidBodies(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "trailing object", body: `{"name":"Shopping"}{}`},
		{name: "trailing null", body: `{"name":"Shopping"} null`},
		{name: "malformed trailing data", body: `{"name":"Shopping"} garbage`},
		{name: "missing name", body: `{}`},
		{name: "null name", body: `{"name":null}`},
		{name: "empty name", body: `{"name":""}`},
		{name: "blank name", body: `{"name":" \t\n "}`},
		{name: "non-string name", body: `{"name":42}`},
		{name: "missing note content", body: `{"name":"Shopping","notes":[{}]}`},
		{name: "blank note content", body: `{"name":"Shopping","notes":[{"content":"Milk"},{"content":" \t "}]}`},
		{name: "client-supplied note ID", body: `{"name":"Weekend ideas","notes":[{"id":42,"content":"Buy coffee"}]}`},
		{
			name: "checklist timestamp",
			body: `{"name":"Weekend ideas","created_at":"2026-11-15T09:00:00+24:00"}`,
		},
		{
			name: "initial note timestamp",
			body: `{"name":"Weekend ideas","notes":[{"content":"Buy coffee","created_at":"2026-11-15T09:00:00+24:00"}]}`,
		},
	}

	before := httptest.NewRecorder()
	handlers.GetCheckListsRoute(before, httptest.NewRequest(http.MethodGet, "/checklists", nil))
	if before.Code != http.StatusOK {
		t.Fatalf("list before create: status = %d, want %d", before.Code, http.StatusOK)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/checklists", strings.NewReader(tt.body))
			request.Header.Set("Content-Type", "application/json")
			handlers.CreateChecklistRoute(response, request)
			if response.Code != http.StatusUnprocessableEntity {
				t.Errorf("create status = %d, want %d, body = %s", response.Code, http.StatusUnprocessableEntity, response.Body)
			}

			after := httptest.NewRecorder()
			handlers.GetCheckListsRoute(after, httptest.NewRequest(http.MethodGet, "/checklists", nil))
			if after.Code != http.StatusOK || after.Body.String() != before.Body.String() {
				t.Fatalf("checklist list changed after rejected create: status = %d, body = %s", after.Code, after.Body)
			}
		})
	}
}
