package tools

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/Dumdart/SimNotes/src/api/internal/models"
)

func TestNewDatabaseSharesMockStore(t *testing.T) {
	first := NewDatabase()
	second := NewDatabase()
	if first != second {
		t.Fatal("NewDatabase returned separate mock stores")
	}
}

func TestMockChecklistLifecycle(t *testing.T) {
	db := newMockDB()
	checklist, err := db.CreateChecklist(t.Context(), models.CreateChecklistRequest{Name: "Shopping"})
	if err != nil {
		t.Fatal(err)
	}
	if checklist.ID <= 2 || checklist.Created_at.IsZero() || checklist.Notes == nil || len(checklist.Notes) != 0 {
		t.Fatalf("new checklist = %+v, want a new ID, timestamp, and empty notes", checklist)
	}

	list, err := db.GetChecklists(t.Context())
	if err != nil || len(list) != 3 || list[2].ID != checklist.ID {
		t.Fatalf("checklists = %+v, err = %v, want two fixtures and the new checklist", list, err)
	}

	updated, err := db.UpdateChecklist(t.Context(), checklist.ID, "Groceries")
	if err != nil || updated.Name != "Groceries" || updated.ID != checklist.ID || !updated.Created_at.Equal(checklist.Created_at) {
		t.Fatalf("updated checklist = %+v, err = %v, want only the name changed", updated, err)
	}
	got, err := db.GetChecklist(t.Context(), checklist.ID)
	if err != nil || got.Name != updated.Name {
		t.Fatalf("get updated checklist = %+v, err = %v", got, err)
	}

	if err := db.DeleteChecklist(t.Context(), checklist.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.GetChecklist(t.Context(), checklist.ID); !errors.Is(err, ErrChecklistNotFound) {
		t.Fatalf("get deleted checklist: %v, want ErrChecklistNotFound", err)
	}
	next, err := db.CreateChecklist(t.Context(), models.CreateChecklistRequest{Name: "Errands"})
	if err != nil || next.ID <= checklist.ID {
		t.Fatalf("next checklist = %+v, err = %v, want ID greater than %d", next, err, checklist.ID)
	}
}

func TestMockChecklistWritesRejectBlankName(t *testing.T) {
	tests := []struct {
		label string
		name  string
	}{
		{label: "empty", name: ""},
		{label: "spaces and tabs", name: " \t\n "},
		{label: "unicode whitespace", name: "\u00a0\u2003"},
	}

	for _, tt := range tests {
		t.Run(tt.label, func(t *testing.T) {
			db := newMockDB()
			before, err := db.GetChecklists(t.Context())
			if err != nil {
				t.Fatal(err)
			}

			_, err = db.CreateChecklist(t.Context(), models.CreateChecklistRequest{Name: tt.name})
			if !errors.Is(err, ErrInvalidChecklistName) {
				t.Fatalf("create checklist with name %q: %v, want ErrInvalidChecklistName", tt.name, err)
			}

			_, err = db.UpdateChecklist(t.Context(), before[0].ID, tt.name)
			if !errors.Is(err, ErrInvalidChecklistName) {
				t.Fatalf("rename checklist to %q: %v, want ErrInvalidChecklistName", tt.name, err)
			}

			after, err := db.GetChecklists(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if len(after) != len(before) {
				t.Fatalf("checklist count after rejection = %d, want %d", len(after), len(before))
			}
			if after[0].Name != before[0].Name {
				t.Fatalf("checklist name after rejected rename = %q, want %q", after[0].Name, before[0].Name)
			}
		})
	}
}

func TestMockCreateChecklistRejectsBlankInitialNote(t *testing.T) {
	db := newMockDB()
	checklistCount := len(db.checklists)
	lastChecklistID, lastNoteID := db.lastChecklistID, db.lastNoteID

	_, err := db.CreateChecklist(t.Context(), models.CreateChecklistRequest{
		Name:  "Shopping",
		Notes: []models.CreateNoteRequest{{Content: "Milk"}, {Content: " \t\n "}},
	})
	if !errors.Is(err, ErrInvalidNoteContent) {
		t.Fatalf("create checklist with a blank note: %v, want ErrInvalidNoteContent", err)
	}

	checklists, err := db.GetChecklists(t.Context())
	if err != nil || len(checklists) != checklistCount {
		t.Fatalf("checklists after rejection = %d, err = %v, want %d", len(checklists), err, checklistCount)
	}
	if db.lastChecklistID != lastChecklistID || db.lastNoteID != lastNoteID {
		t.Fatalf("last checklist and note IDs after rejection = %d, %d, want %d, %d",
			db.lastChecklistID, db.lastNoteID, lastChecklistID, lastNoteID)
	}
}

func TestMockCreateChecklistWithInitialNotes(t *testing.T) {
	db := newMockDB()
	createdAt := time.Date(2026, time.November, 15, 9, 0, 0, 0, time.FixedZone("UTC+01", 3600))
	noteCreatedAt := createdAt.Add(15 * time.Minute)
	checklist, err := db.CreateChecklist(t.Context(), models.CreateChecklistRequest{
		Name:       "Weekend ideas",
		Created_at: &createdAt,
		Notes: []models.CreateNoteRequest{
			{Content: "Buy coffee", IsChecked: true, CreatedAt: &noteCreatedAt},
			{Content: "Pack lunch"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if checklist.Name != "Weekend ideas" || !checklist.Created_at.Equal(createdAt) {
		t.Fatalf("created checklist = %+v, want name and timestamp from the request", checklist)
	}
	if len(checklist.Notes) != 2 {
		t.Fatalf("created checklist has %d notes, want 2", len(checklist.Notes))
	}
	first := checklist.Notes[0]
	if first.Content != "Buy coffee" || !first.Is_checked || !first.Created_at.Equal(noteCreatedAt) {
		t.Errorf("first note = %+v, want content, checked status, and timestamp from the request", first)
	}
	second := checklist.Notes[1]
	if second.Content != "Pack lunch" || second.Is_checked || second.Created_at.IsZero() {
		t.Errorf("second note = %+v, want the requested content, unchecked, with a default timestamp", second)
	}

	stored, err := db.GetChecklist(t.Context(), checklist.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !stored.Created_at.Equal(createdAt) {
		t.Errorf("stored timestamp = %v, want %v", stored.Created_at, createdAt)
	}
	if !slices.Equal(stored.Notes, checklist.Notes) {
		t.Errorf("stored notes = %+v, want %+v", stored.Notes, checklist.Notes)
	}

	checklist.Notes[0].Content = "Changed returned note"
	got, err := db.GetNote(t.Context(), checklist.ID, first.ID)
	if err != nil || got != first {
		t.Fatalf("get note after mutating create response = %+v, err = %v, want %+v", got, err, first)
	}
}

func TestMockNoteWritesRejectBlankContent(t *testing.T) {
	db := newMockDB()
	before, err := db.GetChecklistNotes(t.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.CreateNote(t.Context(), 1, models.CreateNoteRequest{Content: ""}); !errors.Is(err, ErrInvalidNoteContent) {
		t.Errorf("create blank note: %v, want ErrInvalidNoteContent", err)
	}
	if _, err := db.UpdateNote(t.Context(), 1, before[0].ID, "\u00a0\u2003", false); !errors.Is(err, ErrInvalidNoteContent) {
		t.Errorf("update note with whitespace: %v, want ErrInvalidNoteContent", err)
	}

	after, err := db.GetChecklistNotes(t.Context(), 1)
	if err != nil || !slices.Equal(after, before) {
		t.Fatalf("notes after rejected writes = %+v, err = %v, want %+v", after, err, before)
	}
}

func TestMockNoteLifecycle(t *testing.T) {
	db := newMockDB()
	checklist, err := db.CreateChecklist(t.Context(), models.CreateChecklistRequest{Name: "Shopping"})
	if err != nil {
		t.Fatal(err)
	}
	note, err := db.CreateNote(t.Context(), checklist.ID, models.CreateNoteRequest{Content: "Eggs"})
	if err != nil {
		t.Fatal(err)
	}
	if note.ID <= 6 || note.Created_at.IsZero() || note.Is_checked {
		t.Fatalf("new note = %+v, want a new ID and timestamp, unchecked", note)
	}

	got, err := db.GetNote(t.Context(), checklist.ID, note.ID)
	if err != nil || got != note {
		t.Fatalf("get new note = %+v, err = %v, want %+v", got, err, note)
	}
	if _, err := db.UpdateNote(t.Context(), 1, note.ID, "Wrong parent", true); !errors.Is(err, ErrNoteNotFound) {
		t.Fatalf("update under wrong checklist: %v, want ErrNoteNotFound", err)
	}
	if err := db.DeleteNote(t.Context(), 1, note.ID); !errors.Is(err, ErrNoteNotFound) {
		t.Fatalf("delete under wrong checklist: %v, want ErrNoteNotFound", err)
	}

	updated, err := db.UpdateNote(t.Context(), checklist.ID, note.ID, "Six eggs", true)
	if err != nil || updated.Content != "Six eggs" || !updated.Is_checked || updated.ID != note.ID || !updated.Created_at.Equal(note.Created_at) {
		t.Fatalf("updated note = %+v, err = %v, want only content and checked status changed", updated, err)
	}
	notes, err := db.GetChecklistNotes(t.Context(), checklist.ID)
	if err != nil || len(notes) != 1 || notes[0] != updated {
		t.Fatalf("checklist notes = %+v, err = %v, want just %+v", notes, err, updated)
	}

	if err := db.DeleteNote(t.Context(), checklist.ID, note.ID); err != nil {
		t.Fatal(err)
	}
	notes, err = db.GetChecklistNotes(t.Context(), checklist.ID)
	if err != nil || notes == nil || len(notes) != 0 {
		t.Fatalf("notes after deletion = %+v, err = %v, want an empty slice", notes, err)
	}
	next, err := db.CreateNote(t.Context(), checklist.ID, models.CreateNoteRequest{Content: "Bread", IsChecked: true})
	if err != nil || next.ID <= note.ID {
		t.Fatalf("next note = %+v, err = %v, want ID greater than %d", next, err, note.ID)
	}
	if err := db.DeleteChecklist(t.Context(), checklist.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.GetNote(t.Context(), checklist.ID, next.ID); !errors.Is(err, ErrChecklistNotFound) {
		t.Fatalf("get note under deleted checklist: %v, want ErrChecklistNotFound", err)
	}
	allNotes, err := db.GetAllNotes(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, remaining := range *allNotes {
		if remaining.ID == note.ID || remaining.ID == next.ID {
			t.Errorf("deleted note %d still in all notes", remaining.ID)
		}
	}
}

func TestMockChecklistReadsReturnSnapshots(t *testing.T) {
	db := newMockDB()
	list, err := db.GetChecklists(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	list[0].Name = "Changed list name"
	list[0].Notes[0].Content = "Changed list note"

	checklist, err := db.GetChecklist(t.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if checklist.Name != "Cooking" || checklist.Notes[0].Content != "Milk" {
		t.Fatalf("list mutation changed the store: %+v", checklist)
	}
	checklist.Notes[0].Content = "Changed checklist note"

	notes, err := db.GetChecklistNotes(t.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	notes[0].Content = "Changed notes list"

	note, err := db.GetNote(t.Context(), 1, 1)
	if err != nil || note.Content != "Milk" {
		t.Fatalf("snapshot mutation changed the store: %+v, err = %v", note, err)
	}
}

func TestMockConcurrentNoteCreates(t *testing.T) {
	db := newMockDB()
	const count = 16
	type result struct {
		note models.Note
		err  error
	}
	results := make(chan result, count)
	for range count {
		go func() {
			note, err := db.CreateNote(t.Context(), 1, models.CreateNoteRequest{Content: "Bananas"})
			results <- result{note: note, err: err}
		}()
	}
	ids := make(map[int64]bool, count)
	for range count {
		got := <-results
		if got.err != nil {
			t.Error(got.err)
		}
		if ids[got.note.ID] {
			t.Errorf("duplicate note ID %d", got.note.ID)
		}
		ids[got.note.ID] = true
	}
	notes, err := db.GetChecklistNotes(t.Context(), 1)
	if err != nil || len(notes) != 3+count {
		t.Fatalf("got %d notes, err = %v, want %d notes", len(notes), err, 3+count)
	}
}

func TestMockMissingResources(t *testing.T) {
	db := newMockDB()
	before, err := db.GetChecklists(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	check := func(operation string, got, want error) {
		t.Helper()
		if !errors.Is(got, want) {
			t.Errorf("%s: got %v, want %v", operation, got, want)
		}
	}
	_, err = db.GetChecklist(t.Context(), 999)
	check("read checklist", err, ErrChecklistNotFound)
	_, err = db.UpdateChecklist(t.Context(), 999, "Shopping")
	check("rename checklist", err, ErrChecklistNotFound)
	check("delete checklist", db.DeleteChecklist(t.Context(), 999), ErrChecklistNotFound)
	_, err = db.GetChecklistNotes(t.Context(), 999)
	check("list notes", err, ErrChecklistNotFound)
	_, err = db.CreateNote(t.Context(), 999, models.CreateNoteRequest{Content: "Milk", IsChecked: true})
	check("create note", err, ErrChecklistNotFound)

	for _, tc := range []struct {
		name         string
		parent, note int64
		want         error
	}{
		{"missing parent", 999, 1, ErrChecklistNotFound},
		{"missing note", 1, 999, ErrNoteNotFound},
		{"wrong parent", 1, 4, ErrNoteNotFound},
	} {
		_, err = db.GetNote(t.Context(), tc.parent, tc.note)
		check(tc.name+" read", err, tc.want)
		_, err = db.UpdateNote(t.Context(), tc.parent, tc.note, "Changed", false)
		check(tc.name+" update", err, tc.want)
		check(tc.name+" delete", db.DeleteNote(t.Context(), tc.parent, tc.note), tc.want)
	}
	after, err := db.GetChecklists(t.Context())
	if err != nil || !reflect.DeepEqual(after, before) {
		t.Fatalf("store after rejected operations = %+v, err = %v, want %+v", after, err, before)
	}
}

func TestMockRenamePreservesNotes(t *testing.T) {
	db := newMockDB()
	want, err := db.GetChecklist(t.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	want.Name = "Recipes"
	got, err := db.UpdateChecklist(t.Context(), 1, want.Name)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("rename = %+v, err = %v, want %+v", got, err, want)
	}
	got.Notes[0].Content = "Changed copy"
	stored, err := db.GetChecklist(t.Context(), 1)
	if err != nil || !reflect.DeepEqual(stored, want) {
		t.Fatalf("stored = %+v, err = %v, want %+v", stored, err, want)
	}
}

func TestMockNoteIDsSpanChecklists(t *testing.T) {
	db := newMockDB()
	list, err := db.CreateChecklist(t.Context(), models.CreateChecklistRequest{
		Name: "Shopping", Notes: []models.CreateNoteRequest{{Content: "Tea"}, {Content: "Coffee"}},
	})
	if err != nil || len(list.Notes) != 2 {
		t.Fatalf("create = %+v, err = %v", list, err)
	}
	first, last := list.Notes[0].ID, list.Notes[1].ID
	if first <= 6 || last <= first {
		t.Fatalf("initial note IDs = %d, %d, want increasing IDs after 6", first, last)
	}
	if err := db.DeleteChecklist(t.Context(), list.ID); err != nil {
		t.Fatal(err)
	}
	next, err := db.CreateNote(t.Context(), 1, models.CreateNoteRequest{Content: "Juice", IsChecked: true})
	if err != nil || next.ID <= last || !next.Is_checked || next.Created_at.Location() != time.UTC {
		t.Fatalf("next note = %+v, err = %v, want checked, UTC and ID above %d", next, err, last)
	}
}

func TestMockCreateOfflineNote(t *testing.T) {
	db := newMockDB()
	created := time.Date(2026, 11, 15, 12, 30, 0, 0, time.FixedZone("UTC+01", 3600))
	note, err := db.CreateNote(t.Context(), 1, models.CreateNoteRequest{Content: "Coffee", IsChecked: true, CreatedAt: &created})
	if err != nil || !note.Created_at.Equal(created) || !note.Is_checked || note.Content != "Coffee" {
		t.Fatalf("offline note = %+v, err = %v, want checked Coffee created at %v", note, err, created)
	}
	stored, err := db.GetNote(t.Context(), 1, note.ID)
	if err != nil || stored != note {
		t.Fatalf("stored = %+v, err = %v, want %+v", stored, err, note)
	}
}
