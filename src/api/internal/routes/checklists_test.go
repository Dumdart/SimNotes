package routes_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	database "github.com/Dumdart/SimNotes/src/api/internal/data"
	"github.com/Dumdart/SimNotes/src/api/internal/handlers"
	"github.com/Dumdart/SimNotes/src/api/internal/models"
	"github.com/Dumdart/SimNotes/src/api/internal/routes"
	"github.com/go-chi/chi"
)

func newRouter() *chi.Mux {
	r := chi.NewRouter()
	handlers.Handler(r)
	routes.Routes(r)
	return r
}

func request(t *testing.T, r http.Handler, method, path, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != status {
		t.Fatalf("%s %s: got %d, want %d, body = %s", method, path, w.Code, status, w.Body)
	}
	if status == http.StatusNoContent && w.Body.Len() != 0 {
		t.Fatalf("%s %s: unexpected body %q", method, path, w.Body)
	}
	return w
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	var result T
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode %q: %v", w.Body, err)
	}
	return result
}

func wantError(t *testing.T, w *httptest.ResponseRecorder, message string) {
	t.Helper()
	got := decode[map[string]any](t, w)
	want := map[string]any{"Code": float64(w.Code), "Message": message}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("error = %v, want %v", got, want)
	}
}

func TestHealthRoute(t *testing.T) {
	got := decode[map[string]string](t, request(t, newRouter(), "GET", "/", "", 200))
	if len(got) != 1 || got["status"] != "ok" {
		t.Fatalf("health = %v, want status ok", got)
	}
}

func TestRoutingErrors(t *testing.T) {
	r := newRouter()
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{"POST", "/", 405}, {"PATCH", "/checklists", 405}, {"POST", "/checklists/1", 405},
		{"GET", "/temp_web.html", 404}, {"GET", "/static/temp_web.html", 404}, {"GET", "/notes/1", 404},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) { request(t, r, tc.method, tc.path, "", tc.status) })
	}
}

func TestChecklistReadRoutes(t *testing.T) {
	r := newRouter()
	lists := decode[models.ChecklistsResponse](t, request(t, r, "GET", "/checklists/", "", 200)).Checklists
	if len(lists) != 2 || lists[0].Name != "Cooking" || lists[1].Name != "Weekend tasks" {
		t.Fatalf("unexpected checklists: %+v", lists)
	}
	for i, want := range lists {
		path := fmt.Sprintf("/checklists/%d", i+1)
		w := request(t, r, "GET", path, "", 200)
		got := decode[models.ChecklistResponse](t, w).Checklist
		if got.Id != int64(i+1) || got.Created_at.IsZero() || len(got.Notes) != 3 || !reflect.DeepEqual(got, want) {
			t.Fatalf("%s = %+v, want %+v", path, got, want)
		}
	}
}

func TestChecklistJSONFields(t *testing.T) {
	w := request(t, newRouter(), "GET", "/checklists/1", "", 200)
	got := decode[map[string]map[string]any](t, w)["checklist"]
	notes, ok := got["notes"].([]any)
	if !ok || len(notes) != 3 || got["id"] != float64(1) || got["name"] != "Cooking" || got["created_at"] != "2026-11-15T09:00:00Z" {
		t.Fatalf("unexpected checklist JSON: %s", w.Body)
	}
	want := map[string]any{"id": float64(2), "content": "Bread", "is_checked": false, "created_at": "2026-11-15T09:02:00Z"}
	if !reflect.DeepEqual(notes[1], want) {
		t.Fatalf("unchecked note = %v, want %v", notes[1], want)
	}
}

func TestChecklistIDErrors(t *testing.T) {
	r := newRouter()
	for _, id := range []string{"abc", "1.5", "9223372036854775808"} {
		wantError(t, request(t, r, "GET", "/checklists/"+id, "", 400), "Invalid checklist ID")
	}
	for _, id := range []string{"0", "-1", "999"} {
		wantError(t, request(t, r, "GET", "/checklists/"+id, "", 404), "Checklist not found")
	}
}

// The router shares the process-wide mock store, even across fresh routers.
func createChecklist(t *testing.T, r http.Handler, body string) models.CheckList {
	t.Helper()
	db, err := database.NewDatabase()
	if err != nil {
		t.Fatal(err)
	}
	w := request(t, r, "POST", "/checklists", body, 201)
	list := decode[models.ChecklistResponse](t, w).Checklist
	if list.Id <= 2 {
		t.Fatalf("unexpected created ID %d", list.Id)
	}
	t.Cleanup(func() {
		if err := (*db).DeleteChecklist(list.Id); err != nil && err != database.ErrChecklistNotFound {
			t.Error(err)
		}
	})
	path := fmt.Sprintf("/checklists/%d", list.Id)
	got := decode[models.ChecklistResponse](t, request(t, r, "GET", path, "", 200)).Checklist
	if !reflect.DeepEqual(got, list) {
		t.Fatalf("stored = %+v, want %+v", got, list)
	}
	lists := decode[models.ChecklistsResponse](t, request(t, r, "GET", "/checklists", "", 200))
	if !slices.ContainsFunc(lists.Checklists, func(c models.CheckList) bool { return reflect.DeepEqual(c, list) }) {
		t.Fatalf("created checklist missing from list: %+v", lists)
	}
	return list
}

func TestCreateChecklistRoute(t *testing.T) {
	r := newRouter()
	list := createChecklist(t, r, `{"name":"Shopping"}`)
	if list.Name != "Shopping" || list.Created_at.IsZero() || list.Created_at.Location() != time.UTC || list.Notes == nil || len(list.Notes) != 0 {
		t.Fatalf("want Shopping with UTC creation time and empty notes, got %+v", list)
	}
}

func TestCreateOfflineChecklistRoute(t *testing.T) {
	r := newRouter()
	list := createChecklist(t, r, `{"name":"Trip","created_at":"2026-11-15T10:00:00+01:00","notes":[
 {"content":"Pack","is_checked":true,"created_at":"2026-11-15T10:15:00+01:00"},{"content":"Leave"}]}`)
	created := time.Date(2026, 11, 15, 9, 0, 0, 0, time.UTC)
	if list.Name != "Trip" || !list.Created_at.Equal(created) || len(list.Notes) != 2 {
		t.Fatalf("offline checklist = %+v", list)
	}
	a, b := list.Notes[0], list.Notes[1]
	if a.Id <= 6 || a.Content != "Pack" || !a.Is_checked || !a.Created_at.Equal(created.Add(15*time.Minute)) {
		t.Errorf("first note = %+v", a)
	}
	if b.Id <= a.Id || b.Content != "Leave" || b.Is_checked || b.Created_at.IsZero() || b.Created_at.Location() != time.UTC {
		t.Errorf("second note = %+v", b)
	}
}

func TestCreateChecklistErrors(t *testing.T) {
	r := newRouter()
	for _, tc := range []struct{ body, message string }{
		{"", "Unprocessable JSON Content"},
		{`{`, "Unprocessable JSON Content"},
		{`[]`, "Unprocessable JSON Content"},
		{`{"name":"Trip","id":7}`, "Unprocessable JSON Content"},
		{`{"name":"Trip","created_at":"yesterday"}`, "Unprocessable JSON Content"},
		{`{"name":"Trip","notes":[{"content":"Pack","is_checked":"yes"}]}`, "Unprocessable JSON Content"},
		{`{"name":" "}`, "Invalid checklist name"},
		{`{"name":"Trip","notes":[{"content":""}]}`, "Invalid note content"},
	} {
		t.Run(tc.body, func(t *testing.T) {
			before := request(t, r, "GET", "/checklists", "", 200)
			w := request(t, r, "POST", "/checklists", tc.body, 422)
			wantError(t, w, tc.message)
			after := request(t, r, "GET", "/checklists", "", 200)
			if before.Body.String() != after.Body.String() {
				t.Fatal("rejected create changed checklists")
			}
		})
	}
}

func TestRenameChecklistRoute(t *testing.T) {
	r := newRouter()
	wantError(t, request(t, r, "PUT", "/checklists/bad", `{"name":"X"}`, 400), "Invalid checklist ID")
	want := createChecklist(t, r, `{"name":"Shopping","notes":[{"content":"Milk"}]}`)
	path := fmt.Sprintf("/checklists/%d", want.Id)
	want.Name = "Groceries"
	updated := decode[models.ChecklistResponse](t, request(t, r, "PUT", path, `{"name":"Groceries"}`, 200)).Checklist
	stored := decode[models.ChecklistResponse](t, request(t, r, "GET", path, "", 200)).Checklist
	if !reflect.DeepEqual(updated, want) || !reflect.DeepEqual(stored, want) {
		t.Fatalf("updated = %+v, stored = %+v, want %+v", updated, stored, want)
	}
	for _, body := range []string{`{`, `{}`, `{"name":null}`, `{"name":" "}`, `{"name":"X","id":7}`, `{"name":"X"}{}`} {
		request(t, r, "PUT", path, body, 422)
		got := decode[models.ChecklistResponse](t, request(t, r, "GET", path, "", 200)).Checklist
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("invalid PUT %s changed checklist to %+v", body, got)
		}
	}
	wantError(t, request(t, r, "PUT", "/checklists/999", `{"name":"X"}`, 404), "Checklist not found")
}

func TestDeleteChecklistRoute(t *testing.T) {
	r := newRouter()
	wantError(t, request(t, r, "DELETE", "/checklists/bad", "", 400), "Invalid checklist ID")
	list := createChecklist(t, r, `{"name":"Shopping","notes":[{"content":"Eggs"}]}`)
	path := fmt.Sprintf("/checklists/%d", list.Id)
	request(t, r, "DELETE", path, "", 204)
	for _, method := range []string{"GET", "DELETE"} {
		wantError(t, request(t, r, method, path, "", 404), "Checklist not found")
	}
	all := decode[models.NotesResponse](t, request(t, r, "GET", "/notes", "", 200))
	if len(all.Notes) != 6 || slices.Contains(all.Notes, list.Notes[0]) {
		t.Fatalf("notes after cascade = %+v", all)
	}
	next := createChecklist(t, r, `{"name":"Errands"}`)
	if next.Id <= list.Id {
		t.Fatalf("ID %d reused after deleting %d", next.Id, list.Id)
	}
}

func TestListChecklistNotesRoute(t *testing.T) {
	r := newRouter()
	for _, body := range []string{`{"name":"Empty"}`, `{"name":"Trip","notes":[{"content":"Pack"}]}`} {
		list := createChecklist(t, r, body)
		path := fmt.Sprintf("/checklists/%d/notes", list.Id)
		got := decode[models.NotesResponse](t, request(t, r, "GET", path, "", 200)).Notes
		if !reflect.DeepEqual(got, list.Notes) {
			t.Fatalf("notes = %#v, want %#v", got, list.Notes)
		}
	}
	wantError(t, request(t, r, "GET", "/checklists/999/notes", "", 404), "Checklist not found")
}

func TestCreateNoteRoute(t *testing.T) {
	r := newRouter()
	list := createChecklist(t, r, `{"name":"Shopping"}`)
	path := fmt.Sprintf("/checklists/%d", list.Id)
	note := decode[models.NoteResponse](t, request(t, r, "POST", path+"/notes", `{"content":"Eggs"}`, 201)).Note
	if note.Id <= 6 || note.Content != "Eggs" || note.Is_checked || note.Created_at.IsZero() || note.Created_at.Location() != time.UTC {
		t.Fatalf("new note = %+v", note)
	}
	stored := decode[models.ChecklistResponse](t, request(t, r, "GET", path, "", 200)).Checklist
	if !slices.Equal(stored.Notes, []models.Note{note}) {
		t.Fatalf("stored notes = %+v, want only %+v", stored.Notes, note)
	}
	wantError(t, request(t, r, "POST", "/checklists/999/notes", `{"content":"Eggs"}`, 404), "Checklist not found")
	wantError(t, request(t, r, "POST", path+"/notes", `{"content":" "}`, 422), "Invalid note content")
}

func TestReadNoteRoute(t *testing.T) {
	r := newRouter()
	list := decode[models.ChecklistResponse](t, request(t, r, "GET", "/checklists/2", "", 200)).Checklist
	got := decode[models.NoteResponse](t, request(t, r, "GET", "/checklists/2/notes/4", "", 200)).Note
	if got != list.Notes[0] {
		t.Fatalf("note = %+v, want %+v", got, list.Notes[0])
	}
	wantError(t, request(t, r, "GET", "/checklists/1/notes/bad", "", 400), "Invalid note ID")
	wantError(t, request(t, r, "GET", "/checklists/999/notes/1", "", 404), "Checklist not found")
	wantError(t, request(t, r, "GET", "/checklists/1/notes/4", "", 404), "Note not found")
}

func TestReplaceNoteRoute(t *testing.T) {
	r := newRouter()
	wantError(t, request(t, r, "PUT", "/checklists/bad/notes/1", `{"content":"X"}`, 400), "Invalid checklist ID")
	wantError(t, request(t, r, "PUT", "/checklists/1/notes/bad", `{"content":"X"}`, 400), "Invalid note ID")
	list := createChecklist(t, r, `{"name":"Shopping","notes":[{"content":"Milk"}]}`)
	parent := fmt.Sprintf("/checklists/%d", list.Id)
	want := list.Notes[0]
	path := fmt.Sprintf("%s/notes/%d", parent, want.Id)
	request(t, r, "PUT", path, `{"content":"X","created_at":"2026-11-15T09:00:00Z"}`, 422)
	for _, tc := range []struct {
		body, content string
		checked       bool
	}{
		{`{"content":"Eggs","is_checked":true}`, "Eggs", true},
		{`{"content":"Six eggs"}`, "Six eggs", false},
	} {
		want.Content, want.Is_checked = tc.content, tc.checked
		got := decode[models.NoteResponse](t, request(t, r, "PUT", path, tc.body, 200)).Note
		stored := decode[models.ChecklistResponse](t, request(t, r, "GET", parent, "", 200)).Checklist
		if got != want || !slices.Equal(stored.Notes, []models.Note{want}) {
			t.Fatalf("updated = %+v, stored = %+v, want %+v", got, stored.Notes, want)
		}
	}
	all := decode[models.NotesResponse](t, request(t, r, "GET", "/notes", "", 200))
	if !slices.Contains(all.Notes, want) {
		t.Fatalf("missing updated note %+v in %+v", want, all)
	}
}

func TestDeleteNoteRoute(t *testing.T) {
	r := newRouter()
	list := createChecklist(t, r, `{"name":"Trip","notes":[{"content":"Pack"},{"content":"Leave"}]}`)
	parent := fmt.Sprintf("/checklists/%d", list.Id)
	path := fmt.Sprintf("%s/notes/%d", parent, list.Notes[0].Id)
	request(t, r, "DELETE", path, "", 204)
	wantError(t, request(t, r, "DELETE", path, "", 404), "Note not found")
	stored := decode[models.ChecklistResponse](t, request(t, r, "GET", parent, "", 200)).Checklist
	if !slices.Equal(stored.Notes, list.Notes[1:]) {
		t.Fatalf("remaining notes = %+v, want %+v", stored.Notes, list.Notes[1:])
	}
}

func TestNoteLookupErrors(t *testing.T) {
	r := newRouter()
	for _, method := range []string{"GET", "PUT", "DELETE"} {
		t.Run(method, func(t *testing.T) {
			body := ""
			if method == "PUT" {
				body = `{"content":"Changed"}`
			}
			before := request(t, r, "GET", "/checklists", "", 200)
			wantError(t, request(t, r, method, "/checklists/999/notes/1", body, 404), "Checklist not found")
			for _, path := range []string{"/checklists/1/notes/999", "/checklists/1/notes/4"} {
				wantError(t, request(t, r, method, path, body, 404), "Note not found")
			}
			if after := request(t, r, "GET", "/checklists", "", 200); after.Body.String() != before.Body.String() {
				t.Fatal("failed lookup changed checklists")
			}
		})
	}
}

func TestInvalidNoteBodies(t *testing.T) {
	r := newRouter()
	list := createChecklist(t, r, `{"name":"Shopping","notes":[{"content":"Milk"}]}`)
	parent := fmt.Sprintf("/checklists/%d", list.Id)
	for _, method := range []string{"POST", "PUT"} {
		path := parent + "/notes"
		if method == "PUT" {
			path += fmt.Sprintf("/%d", list.Notes[0].Id)
		}
		for _, body := range []string{`{`, `{}`, `{"content":" "}`, `{"content":null}`, `{"content":1}`, `{"content":"X","id":7}`, `{"content":"X","is_checked":null}`, `{"content":"X","is_checked":"invalid"}`, `{"content":"X"}{}`} {
			t.Run(method+" "+body, func(t *testing.T) {
				w := request(t, r, method, path, body, 422)
				problem := decode[struct {
					Code    int
					Message string
				}](t, w)
				if problem.Code != 422 || problem.Message == "" {
					t.Fatalf("validation error = %+v", problem)
				}
				stored := decode[models.ChecklistResponse](t, request(t, r, "GET", parent, "", 200)).Checklist
				if !reflect.DeepEqual(stored, list) {
					t.Fatalf("invalid write changed checklist to %+v", stored)
				}
			})
		}
	}
}
