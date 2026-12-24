package tools

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"

	"github.com/Dumdart/SimNotes/src/api/internal/models"
	"github.com/sirupsen/logrus"
)

func TestSQLiteDirectoryPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix directory permissions")
	}

	root := t.TempDir()
	defaultDir := filepath.Join(root, "db")
	apiDir := filepath.Join(root, "api")
	for _, dir := range []string{defaultDir, apiDir} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(defaultDir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(apiDir)

	path, err := prepareSQLitePath("")
	if err != nil || path != filepath.Join(defaultDir, "sim_notes.db") {
		t.Fatalf("default path = %q, error = %v", path, err)
	}

	customDir := filepath.Join(root, "custom")
	customPath := filepath.Join(customDir, "notes.db")
	if _, err := prepareSQLitePath(customPath); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{defaultDir, customDir} {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o700 {
			t.Errorf("%s mode = %o, want 700", dir, info.Mode().Perm())
		}
	}
	if err := os.Chmod(customDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := prepareSQLitePath(customPath); err == nil {
		t.Fatal("expected a shared custom directory to be rejected")
	}
}

func TestSQLiteChecklistAndNoteLifecycle(t *testing.T) {
	ctx := t.Context()
	uri := sqliteTestURI(t)
	db, pool := openTestSQLite(t, uri)
	lists, err := db.GetChecklists(ctx)
	if err != nil || lists == nil || len(lists) != 0 {
		t.Fatalf("new database lists = %+v, error = %v", lists, err)
	}
	allNotes, err := db.GetAllNotes(ctx)
	if err != nil || allNotes == nil || *allNotes == nil || len(*allNotes) != 0 {
		t.Fatalf("GetAllNotes on a new database = %v, error = %v, want an empty slice", allNotes, err)
	}

	created := time.Date(2026, 11, 15, 9, 2, 0, 123, time.FixedZone("UTC+01", 3600))
	initialNoteTime := created.Add(2 * time.Minute)
	checklist, err := db.CreateChecklist(ctx, models.CreateChecklistRequest{
		Name:       "Shopping",
		Created_at: &created,
		Notes:      []models.CreateNoteRequest{{Content: "Milk", IsChecked: true, CreatedAt: &initialNoteTime}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if checklist.ID <= 0 || checklist.Name != "Shopping" || !checklist.Created_at.Equal(created) || len(checklist.Notes) != 1 {
		t.Fatalf("created checklist = %+v, want the supplied name and timestamp with one note", checklist)
	}
	initialNote := checklist.Notes[0]
	if initialNote.ID <= 0 || initialNote.Content != "Milk" || !initialNote.Is_checked || !initialNote.Created_at.Equal(initialNoteTime) {
		t.Fatalf("initial note = %+v, want an assigned ID and the supplied fields", initialNote)
	}
	noteID := initialNote.ID
	other, err := db.CreateChecklist(ctx, models.CreateChecklistRequest{Name: "Errands"})
	if err != nil {
		t.Fatal(err)
	}
	if other.ID <= 0 || other.ID == checklist.ID || other.Created_at.IsZero() || other.Notes == nil || len(other.Notes) != 0 {
		t.Fatalf("created empty checklist = %+v, want a distinct ID, default timestamp, and empty notes", other)
	}
	notes, err := db.GetChecklistNotes(ctx, other.ID)
	if err != nil || notes == nil || len(notes) != 0 {
		t.Fatalf("empty checklist notes = %+v, error = %v", notes, err)
	}
	added, err := db.CreateNote(ctx, checklist.ID, models.CreateNoteRequest{Content: "Bread"})
	if err != nil || added.ID <= 0 || added.ID == noteID || added.Content != "Bread" || added.Is_checked || added.Created_at.IsZero() {
		t.Fatalf("created note = %+v, error = %v", added, err)
	}
	offlineTime := created.Add(-time.Hour)
	otherNote, err := db.CreateNote(ctx, other.ID, models.CreateNoteRequest{
		Content: "Café d'Oslo", IsChecked: true, CreatedAt: &offlineTime,
	})
	if err != nil || otherNote.ID <= 0 || otherNote.ID == noteID || otherNote.ID == added.ID ||
		otherNote.Content != "Café d'Oslo" || !otherNote.Is_checked || !otherNote.Created_at.Equal(offlineTime) {
		t.Fatalf("created offline note = %+v, error = %v, want a distinct ID and the supplied fields", otherNote, err)
	}

	updated, err := db.UpdateNote(ctx, checklist.ID, noteID, "Oat milk", false)
	if err != nil || updated.ID != noteID || updated.Content != "Oat milk" || updated.Is_checked || !updated.Created_at.Equal(initialNoteTime) {
		t.Fatalf("updated note = %+v, error = %v, want changed content and checked status", updated, err)
	}
	renamed, err := db.UpdateChecklist(ctx, checklist.ID, "Groceries")
	if err != nil || renamed.Name != "Groceries" || len(renamed.Notes) != 2 {
		t.Fatalf("renamed checklist = %+v, error = %v", renamed, err)
	}
	if err := db.DeleteNote(ctx, checklist.ID, added.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.GetNote(ctx, checklist.ID, added.ID); !errors.Is(err, ErrNoteNotFound) {
		t.Fatalf("deleted note lookup: %v", err)
	}
	if err := db.DeleteNote(ctx, checklist.ID, added.ID); !errors.Is(err, ErrNoteNotFound) {
		t.Fatalf("delete note twice: got %v, want %v", err, ErrNoteNotFound)
	}

	if err := pool.Close(); err != nil {
		t.Fatal(err)
	}
	db, _ = openTestSQLite(t, uri)
	stored, err := db.GetChecklist(ctx, checklist.ID)
	if err != nil || stored.Name != "Groceries" || !stored.Created_at.Equal(created) || len(stored.Notes) != 1 {
		t.Fatalf("reopened checklist = %+v, error = %v", stored, err)
	}
	note := stored.Notes[0]
	if note.ID != noteID || !note.Created_at.Equal(initialNoteTime) || note.Content != "Oat milk" || note.Is_checked {
		t.Fatalf("reopened note = %+v", note)
	}
	got, err := db.GetNote(ctx, checklist.ID, noteID)
	if err != nil || got.ID != noteID || !got.Created_at.Equal(initialNoteTime) || got.Content != "Oat milk" || got.Is_checked {
		t.Fatalf("GetNote after reopening = %+v, error = %v, want the saved unchecked note", got, err)
	}

	if err := db.DeleteChecklist(ctx, checklist.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.GetChecklist(ctx, checklist.ID); !errors.Is(err, ErrChecklistNotFound) {
		t.Fatalf("deleted checklist lookup: %v", err)
	}
	if err := db.DeleteChecklist(ctx, checklist.ID); !errors.Is(err, ErrChecklistNotFound) {
		t.Fatalf("delete checklist twice: got %v, want %v", err, ErrChecklistNotFound)
	}
	lists, err = db.GetChecklists(ctx)
	if err != nil || len(lists) != 1 || lists[0].ID != other.ID || lists[0].Name != "Errands" ||
		len(lists[0].Notes) != 1 || lists[0].Notes[0].ID != otherNote.ID {
		t.Fatalf("checklists after deletion = %+v, error = %v, want the other checklist with its note", lists, err)
	}
	allNotes, err = db.GetAllNotes(ctx)
	if err != nil || allNotes == nil || len(*allNotes) != 1 {
		t.Fatalf("GetAllNotes after checklist deletion = %v, error = %v, want one remaining note", allNotes, err)
	}
	remaining := (*allNotes)[0]
	if remaining.ID != otherNote.ID || remaining.Content != "Café d'Oslo" || !remaining.Is_checked || !remaining.Created_at.Equal(offlineTime) {
		t.Fatalf("remaining note = %+v, want the offline note unchanged", remaining)
	}
}

func TestSQLiteRejectsBlankChecklistNamesAndNoteContent(t *testing.T) {
	for _, blank := range []struct {
		name  string
		value string
	}{
		{name: "empty"},
		{name: "ASCII whitespace", value: " \t\n"},
		{name: "Unicode whitespace", value: "\u00a0\u2003"},
	} {
		t.Run(blank.name, func(t *testing.T) {
			ctx := t.Context()
			db, _ := openTestSQLite(t, sqliteTestURI(t))
			checklist, err := db.CreateChecklist(ctx, models.CreateChecklistRequest{
				Name:  "Shopping",
				Notes: []models.CreateNoteRequest{{Content: "Milk", IsChecked: true}},
			})
			if err != nil || len(checklist.Notes) != 1 {
				t.Fatalf("create fixture checklist = %+v, error = %v", checklist, err)
			}
			before, err := db.GetChecklists(ctx)
			if err != nil {
				t.Fatal(err)
			}
			notesBefore, err := db.GetAllNotes(ctx)
			if err != nil || notesBefore == nil || len(*notesBefore) != 1 {
				t.Fatalf("GetAllNotes before rejected writes = %v, error = %v", notesBefore, err)
			}

			_, err = db.CreateChecklist(ctx, models.CreateChecklistRequest{Name: blank.value})
			assertSQLiteError(t, "create checklist with blank name", err, ErrInvalidChecklistName)
			_, err = db.UpdateChecklist(ctx, checklist.ID, blank.value)
			assertSQLiteError(t, "rename checklist to blank name", err, ErrInvalidChecklistName)
			_, err = db.CreateChecklist(ctx, models.CreateChecklistRequest{
				Name:  "Errands",
				Notes: []models.CreateNoteRequest{{Content: "Bread"}, {Content: blank.value}},
			})
			assertSQLiteError(t, "create checklist with a blank initial note", err, ErrInvalidNoteContent)
			_, err = db.CreateNote(ctx, checklist.ID, models.CreateNoteRequest{Content: blank.value})
			assertSQLiteError(t, "create blank note", err, ErrInvalidNoteContent)
			_, err = db.UpdateNote(ctx, checklist.ID, checklist.Notes[0].ID, blank.value, false)
			assertSQLiteError(t, "update note with blank content", err, ErrInvalidNoteContent)

			after, err := db.GetChecklists(ctx)
			if err != nil || !reflect.DeepEqual(after, before) {
				t.Fatalf("checklists after rejected writes = %+v, error = %v, want %+v", after, err, before)
			}
			notesAfter, err := db.GetAllNotes(ctx)
			if err != nil || !reflect.DeepEqual(notesAfter, notesBefore) {
				t.Fatalf("all notes after rejected writes = %v, error = %v, want %v", notesAfter, err, notesBefore)
			}
		})
	}
}

func TestSQLiteMissingResources(t *testing.T) {
	ctx := t.Context()
	db, _ := openTestSQLite(t, sqliteTestURI(t))
	owner, err := db.CreateChecklist(ctx, models.CreateChecklistRequest{
		Name: "Shopping", Notes: []models.CreateNoteRequest{{Content: "Milk", IsChecked: true}},
	})
	if err != nil || len(owner.Notes) != 1 {
		t.Fatalf("create owner checklist = %+v, error = %v", owner, err)
	}
	other, err := db.CreateChecklist(ctx, models.CreateChecklistRequest{Name: "Errands"})
	if err != nil {
		t.Fatal(err)
	}
	before, err := db.GetChecklists(ctx)
	if err != nil {
		t.Fatal(err)
	}

	const missingID int64 = -1
	_, err = db.GetChecklist(ctx, missingID)
	assertSQLiteError(t, "get missing checklist", err, ErrChecklistNotFound)
	_, err = db.UpdateChecklist(ctx, missingID, "Groceries")
	assertSQLiteError(t, "rename missing checklist", err, ErrChecklistNotFound)
	assertSQLiteError(t, "delete missing checklist", db.DeleteChecklist(ctx, missingID), ErrChecklistNotFound)
	_, err = db.GetChecklistNotes(ctx, missingID)
	assertSQLiteError(t, "list notes in missing checklist", err, ErrChecklistNotFound)
	_, err = db.CreateNote(ctx, missingID, models.CreateNoteRequest{Content: "Bread"})
	assertSQLiteError(t, "create note in missing checklist", err, ErrChecklistNotFound)

	for _, test := range []struct {
		name        string
		checklistID int64
		noteID      int64
		want        error
	}{
		{name: "missing checklist", checklistID: missingID, noteID: owner.Notes[0].ID, want: ErrChecklistNotFound},
		{name: "missing note", checklistID: owner.ID, noteID: missingID, want: ErrNoteNotFound},
		{name: "wrong checklist", checklistID: other.ID, noteID: owner.Notes[0].ID, want: ErrNoteNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := t.Context()
			_, err := db.GetNote(ctx, test.checklistID, test.noteID)
			assertSQLiteError(t, "get note", err, test.want)
			_, err = db.UpdateNote(ctx, test.checklistID, test.noteID, "Changed", false)
			assertSQLiteError(t, "update note", err, test.want)
			assertSQLiteError(t, "delete note", db.DeleteNote(ctx, test.checklistID, test.noteID), test.want)
		})
	}

	after, err := db.GetChecklists(ctx)
	if err != nil || !reflect.DeepEqual(after, before) {
		t.Fatalf("checklists after missing-resource operations = %+v, error = %v, want %+v", after, err, before)
	}
	allNotes, err := db.GetAllNotes(ctx)
	if err != nil || allNotes == nil || len(*allNotes) != 1 || (*allNotes)[0].ID != owner.Notes[0].ID {
		t.Fatalf("all notes after missing-resource operations = %v, error = %v, want the original note", allNotes, err)
	}
}

func TestSQLiteCanceledContextRejectsReadAndWrite(t *testing.T) {
	db, _ := openTestSQLite(t, sqliteTestURI(t))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := db.GetChecklists(ctx)
	assertSQLiteError(t, "list checklists with canceled context", err, context.Canceled)
	_, err = db.CreateChecklist(ctx, models.CreateChecklistRequest{
		Name: "Shopping", Notes: []models.CreateNoteRequest{{Content: "Milk"}},
	})
	assertSQLiteError(t, "create checklist with canceled context", err, context.Canceled)

	lists, err := db.GetChecklists(t.Context())
	if err != nil || len(lists) != 0 {
		t.Fatalf("checklists after canceled write = %+v, error = %v, want none", lists, err)
	}
	notes, err := db.GetAllNotes(t.Context())
	if err != nil || notes == nil || len(*notes) != 0 {
		t.Fatalf("notes after canceled write = %v, error = %v, want none", notes, err)
	}
}

func assertSQLiteError(t *testing.T, operation string, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Errorf("%s: got %v, want %v", operation, got, want)
	}
}

func TestSQLiteCreateChecklistRollsBackOnNoteInsertError(t *testing.T) {
	db, pool := openTestSQLite(t, sqliteTestURI(t))
	_, err := pool.ExecContext(t.Context(), `CREATE TRIGGER reject_note BEFORE INSERT ON notes
		WHEN NEW.content = 'Rejected' BEGIN SELECT RAISE(ABORT, 'rejected'); END`)
	if err != nil {
		t.Fatal(err)
	}

	initialNotes := make([]models.CreateNoteRequest, sqliteBatchSize+1)
	for i := range initialNotes {
		initialNotes[i].Content = "Milk"
	}
	initialNotes[sqliteBatchSize].Content = "Rejected"
	_, err = db.CreateChecklist(t.Context(), models.CreateChecklistRequest{Name: "Shopping", Notes: initialNotes})
	if err == nil {
		t.Fatal("expected note insert to fail")
	}
	lists, err := db.GetChecklists(t.Context())
	if err != nil || len(lists) != 0 {
		t.Fatalf("checklists after failed insert = %+v, error = %v", lists, err)
	}
	notes, err := db.GetAllNotes(t.Context())
	if err != nil || notes == nil || len(*notes) != 0 {
		t.Fatalf("notes after failed insert = %v, error = %v, want no partially saved notes", notes, err)
	}
}

func TestSQLiteRequestContextCancelsBlockedWrite(t *testing.T) {
	db, pool := openTestSQLite(t, sqliteTestURI(t))
	pool.SetMaxOpenConns(1)
	conn, err := pool.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	_, err = db.CreateChecklist(ctx, models.CreateChecklistRequest{Name: "Shopping"})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("blocked create: %v", err)
	}
}

func sqliteTestURI(t *testing.T) string {
	t.Helper()
	return "file:" + filepath.ToSlash(filepath.Join(t.TempDir(), "notes.db"))
}

func openTestSQLite(t *testing.T, uri string) (DatabaseInterface, *sql.DB) {
	t.Helper()
	logger := logrus.New()
	logger.SetOutput(io.Discard)
	db, err := openSqliteDB(logger, uri)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.data.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := pool.Close(); err != nil {
			t.Error(err)
		}
	})
	return db, pool
}
