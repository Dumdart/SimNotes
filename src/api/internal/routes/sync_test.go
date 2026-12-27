package routes_test

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"testing"

	database "github.com/Dumdart/SimNotes/src/api/internal/data"
	"github.com/Dumdart/SimNotes/src/api/internal/middleware"
	"github.com/Dumdart/SimNotes/src/api/internal/models"
	"github.com/sirupsen/logrus"
)

func TestSyncAuthenticationAndReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "private", "sync.db")
	open := func() func() error {
		closeDB, err := database.InitSqliteDB(logrus.New(), path)
		if err != nil {
			t.Fatal(err)
		}
		return closeDB
	}
	closeDB := open()
	r := newRouter()
	protected := middleware.Authorization("test-key")(r)
	for _, method := range []string{"GET", "POST"} {
		request(t, protected, method, "/sync", "", 401)
	}
	req := httptest.NewRequest(http.MethodGet, "/sync", nil)
	req.Header.Set("Authorization", "test-key")
	w := httptest.NewRecorder()
	protected.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	initial := decode[snapshot](t, w)
	body := initial.submit(1, `[{"id":"a","name":"Travel","notes":[]}]`)
	accepted := decode[snapshot](t, request(t, r, "POST", "/sync", body, 200))
	if err := closeDB(); err != nil {
		t.Fatal(err)
	}
	closeDB = open()
	defer closeDB()
	got := decode[snapshot](t, request(t, r, "POST", "/sync", body, 200))
	if !reflect.DeepEqual(accepted, got) {
		t.Fatal("restart lost server identity, revision or replay state")
	}
}

func TestSyncRollsBackOnFailureAndAllowsRetry(t *testing.T) {
	path := useSQLite(t)
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r := newRouter()
	read := func() snapshot { return decode[snapshot](t, request(t, r, "GET", "/sync", "", 200)) }
	before := read()
	body := before.submit(1, `[{"id":"a","name":"New","notes":[{"id":"n","text":"Milk","isDone":false}]}]`)
	if _, err := db.Exec("CREATE TRIGGER reject_note BEFORE INSERT ON notes BEGIN SELECT RAISE(ABORT,'reject'); END"); err != nil {
		t.Fatal(err)
	}
	request(t, r, "POST", "/sync", body, 500)
	if !reflect.DeepEqual(before, read()) {
		t.Fatal("failed submission changed data or revision")
	}
	if _, err := db.Exec("DROP TRIGGER reject_note"); err != nil {
		t.Fatal(err)
	}
	request(t, r, "POST", "/sync", body, 200)
	if len(read().Books) != 1 {
		t.Fatal("retry did not save a notebook")
	}
}

type snapshot struct {
	Server   string `json:"serverId"`
	Revision int64  `json:"revision"`
	Books    []struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Notes []struct {
			ID   string `json:"id"`
			Text string `json:"text"`
			Done bool   `json:"isDone"`
		} `json:"notes"`
	} `json:"notebooks"`
}

func (s snapshot) submit(sequence int, books string) string {
	return fmt.Sprintf(`{"serverId":%q,"revision":%d,"clientId":"phone","sequence":%d,"notebooks":%s}`, s.Server, s.Revision, sequence, books)
}

func TestSyncRoundTripAndLostResponse(t *testing.T) {
	useSQLite(t)
	r := newRouter()
	read := func() snapshot { return decode[snapshot](t, request(t, r, "GET", "/sync", "", 200)) }
	initial := read()
	if initial.Server == "" || initial.Books == nil || len(initial.Books) != 0 {
		t.Fatal(initial)
	}
	body := initial.submit(1, `[{"id":"a","name":"Shopping","notes":[{"id":"x","text":"Milk","isDone":true},{"id":"y","text":"Bread","isDone":false}]}]`)
	saved := decode[snapshot](t, request(t, r, "POST", "/sync", body, 200))
	if saved.Revision <= initial.Revision || saved.Server != initial.Server || len(saved.Books) != 1 || saved.Books[0].ID != "a" || len(saved.Books[0].Notes) != 2 || !saved.Books[0].Notes[0].Done {
		t.Fatal(saved)
	}
	lists := decode[models.ChecklistsResponse](t, request(t, r, "GET", "/checklists", "", 200)).Checklists
	if len(lists) != 1 || len(lists[0].Notes) != 2 || lists[0].Notes[1].Content != "Bread" {
		t.Fatal(lists)
	}
	path := fmt.Sprintf("/checklists/%d/notes/%d", lists[0].ID, lists[0].Notes[0].ID)
	request(t, r, "PUT", path, `{"content":"Coffee","is_checked":false}`, 200)
	current := read()
	if current.Revision <= saved.Revision || current.Books[0].Notes[0].Text != "Coffee" {
		t.Fatal(current)
	}
	retry := decode[snapshot](t, request(t, r, "POST", "/sync", body, 200))
	if !reflect.DeepEqual(retry, current) {
		t.Fatal("replay overwrote another client's edit")
	}
	request(t, r, "POST", "/sync", saved.submit(2, "[]"), 409)
	wrong := current
	wrong.Server = "another"
	request(t, r, "POST", "/sync", wrong.submit(2, "[]"), 409)
	if !reflect.DeepEqual(current, read()) {
		t.Fatal("conflict changed the database")
	}
	current.Books[0].Notes = current.Books[0].Notes[:1]
	current.Books[0].Notes[0].Done = true
	books, _ := json.Marshal(current.Books)
	request(t, r, "POST", "/sync", current.submit(2, string(books)), 200)
	note := decode[models.NoteResponse](t, request(t, r, "GET", path, "", 200)).Note
	if !note.Is_checked || !note.Created_at.Equal(lists[0].Notes[0].Created_at) || len(read().Books[0].Notes) != 1 {
		t.Fatal(note)
	}
}

func TestSyncRejectsInvalidSnapshotsAtomically(t *testing.T) {
	useSQLite(t)
	r := newRouter()
	request(t, r, "POST", "/checklists", `{"name":"Keep","notes":[{"content":"Milk"}]}`, 201)
	read := func() snapshot { return decode[snapshot](t, request(t, r, "GET", "/sync", "", 200)) }
	before := read()
	if before.Books[0].ID == "" || before.Books[0].Notes[0].ID == "" {
		t.Fatal(before)
	}
	for _, books := range []string{"null", `[{"id":"a","name":"New","notes":[]},{"id":"a","name":"Duplicate","notes":[]}]`, `[{"id":"a","name":"New","notes":[{"id":"z","text":" ","isDone":false}]}]`, `[{"id":"a","name":"New"}]`} {
		request(t, r, "POST", "/sync", before.submit(1, books), 400)
		if !reflect.DeepEqual(before, read()) {
			t.Fatal("invalid snapshot changed data")
		}
	}
	request(t, r, "POST", "/sync", before.submit(1, "[]"), 200)
	if len(read().Books) != 0 {
		t.Fatal("deletion did not sync")
	}
}
