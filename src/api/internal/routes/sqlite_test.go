package routes_test

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	database "github.com/Dumdart/SimNotes/src/api/internal/data"
	"github.com/Dumdart/SimNotes/src/api/internal/models"
	"github.com/sirupsen/logrus"
)

func TestSQLiteListsManyChecklists(t *testing.T) {
	path := useSQLite(t)
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	const count = 32767
	const timestamp = "2026-04-04T10:00:00Z"
	_, err = db.ExecContext(t.Context(), `WITH RECURSIVE seq(id) AS (
		SELECT 1 UNION ALL SELECT id + 1 FROM seq WHERE id < ?
	) INSERT INTO check_lists (id, name, created_at) SELECT id, 'Shopping', ? FROM seq`, count, timestamp)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(t.Context(), `INSERT INTO notes (id, checklist_id, content, is_checked, created_at)
		VALUES (1, 1, 'Milk', 0, ?), (2, ?, 'Bread', 1, ?), (3, ?, 'Eggs', 0, ?)`,
		timestamp, count, timestamp, count, timestamp)
	if err != nil {
		t.Fatal(err)
	}

	var indexColumn string
	if err := db.QueryRowContext(t.Context(), `SELECT name FROM pragma_index_info('idx_notes_checklist_id')`).Scan(&indexColumn); err != nil {
		t.Fatal(err)
	}
	if indexColumn != "checklist_id" {
		t.Fatalf("indexed column = %q, want checklist_id", indexColumn)
	}

	w := request(t, newRouter(), http.MethodGet, "/checklists", "", http.StatusOK)
	lists := decode[models.ChecklistsResponse](t, w).Checklists
	if len(lists) != count {
		t.Fatalf("got %d checklists, want %d", len(lists), count)
	}
	created := time.Date(2026, 4, 4, 10, 0, 0, 0, time.UTC)
	for i, list := range lists {
		if list.ID != int64(i+1) || list.Name != "Shopping" || !list.Created_at.Equal(created) || list.Notes == nil {
			t.Fatalf("checklist %d = %+v", i+1, list)
		}
		wantNotes := []models.Note{}
		switch i {
		case 0:
			wantNotes = append(wantNotes, models.Note{ID: 1, Content: "Milk", Created_at: created})
		case count - 1:
			wantNotes = append(wantNotes,
				models.Note{ID: 2, Content: "Bread", Is_checked: true, Created_at: created},
				models.Note{ID: 3, Content: "Eggs", Created_at: created})
		}
		if !reflect.DeepEqual(list.Notes, wantNotes) {
			t.Fatalf("checklist %d notes = %+v, want %+v", list.ID, list.Notes, wantNotes)
		}
	}
}

func TestSQLiteCreatesChecklistWithManyNotes(t *testing.T) {
	useSQLite(t)
	r := newRouter()
	const count = 8192
	created := time.Date(2026, 4, 4, 10, 0, 0, 0, time.UTC)
	input := models.CreateChecklistRequest{
		Name: "Shopping", Created_at: &created, Notes: make([]models.CreateNoteRequest, count),
	}
	for i := range input.Notes {
		input.Notes[i] = models.CreateNoteRequest{
			Content: fmt.Sprintf("Note %d", i+1), IsChecked: i%2 == 0, CreatedAt: &created,
		}
	}
	body, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}

	w := request(t, r, http.MethodPost, "/checklists", string(body), http.StatusCreated)
	list := decode[models.ChecklistResponse](t, w).Checklist
	if list.ID <= 0 || list.Name != input.Name || !list.Created_at.Equal(created) || len(list.Notes) != count {
		t.Fatalf("checklist id = %d, name = %q, created_at = %v, note count = %d",
			list.ID, list.Name, list.Created_at, len(list.Notes))
	}
	var lastID int64
	for i, note := range list.Notes {
		want := input.Notes[i]
		if note.ID <= lastID || note.Content != want.Content || note.Is_checked != want.IsChecked ||
			!note.Created_at.Equal(*want.CreatedAt) {
			t.Fatalf("note %d = %+v", i+1, note)
		}
		lastID = note.ID
	}
	path := fmt.Sprintf("/checklists/%d", list.ID)
	stored := decode[models.ChecklistResponse](t, request(t, r, http.MethodGet, path, "", http.StatusOK)).Checklist
	if !reflect.DeepEqual(stored, list) {
		t.Fatal("stored checklist differs from the creation response")
	}
}

func useSQLite(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "private data", "notes #1%.db")
	logger := logrus.New()
	logger.SetOutput(io.Discard)
	closeDB, err := database.InitSqliteDB(logger, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := closeDB(); err != nil {
			t.Error(err)
		}
	})
	return path
}
