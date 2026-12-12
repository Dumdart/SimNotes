package models

import (
	"encoding/json"
	"testing"
	"time"
)

func TestResponseJSONKeys(t *testing.T) {
	for _, tc := range []struct {
		response any
		key      string
	}{
		{NoteResponse{}, "note"},
		{NotesResponse{}, "notes"},
		{ChecklistResponse{}, "checklist"},
		{ChecklistsResponse{}, "checklists"},
	} {
		t.Run(tc.key, func(t *testing.T) {
			data, err := json.Marshal(tc.response)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(data, &fields); err != nil {
				t.Fatal(err)
			}
			if len(fields) != 1 || fields[tc.key] == nil {
				t.Fatalf("want only key %q, got %s", tc.key, data)
			}
		})
	}
}

func TestCreateNoteRequestJSON(t *testing.T) {
	var note CreateNoteRequest
	if err := json.Unmarshal([]byte(`{"content":"Milk","is_checked":true,"created_at":"2026-11-15T10:00:00+01:00"}`), &note); err != nil {
		t.Fatal(err)
	}
	if note.Content != "Milk" || !note.IsChecked || note.CreatedAt == nil || !note.CreatedAt.Equal(time.Date(2026, 11, 15, 9, 0, 0, 0, time.UTC)) {
		t.Fatalf("offline request = %+v", note)
	}
	if err := json.Unmarshal([]byte(`{"content":"Tea"}`), &note); err != nil {
		t.Fatal(err)
	}
	if note != (CreateNoteRequest{Content: "Tea"}) {
		t.Fatalf("default request = %+v", note)
	}
}

func TestCreateNoteRequestRejectsInvalidFields(t *testing.T) {
	for _, body := range []string{
		`{"content":"Milk","id":1}`,
		`{"content":"Milk","is_checked":null}`,
		`{"content":"Milk","is_checked":"yes"}`,
		`{"content":"Milk","created_at":"2026-11-15T10:00:00+24:00"}`,
	} {
		var note CreateNoteRequest
		if err := json.Unmarshal([]byte(body), &note); err == nil {
			t.Errorf("accepted %s", body)
		}
	}
}
