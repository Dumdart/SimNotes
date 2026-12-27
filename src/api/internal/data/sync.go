package tools

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Dumdart/SimNotes/src/api/internal/models"
	"gorm.io/gorm"
)

var ErrSyncConflict = errors.New("sync conflict")

// Keep numeric CRUD IDs and creation timestamps intact. Triggers also cover
// cascades and edits made by the existing checklist and note routes.
func initSync(tx *gorm.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS sync_state (id INTEGER PRIMARY KEY CHECK(id=1), server_id TEXT NOT NULL, revision INTEGER NOT NULL)`,
		`INSERT OR IGNORE INTO sync_state VALUES (1, lower(hex(randomblob(16))), 1)`,
		`CREATE TABLE IF NOT EXISTS sync_clients (client_id TEXT PRIMARY KEY, sequence INTEGER NOT NULL, digest BLOB NOT NULL)`,
	}
	for _, table := range []string{"check_lists", "notes"} {
		statements = append(statements,
			fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %[1]s_sync (id INTEGER PRIMARY KEY REFERENCES %[1]s(id) ON DELETE CASCADE, uid TEXT NOT NULL UNIQUE)`, table),
			fmt.Sprintf(`INSERT OR IGNORE INTO %[1]s_sync SELECT id, lower(hex(randomblob(16))) FROM %[1]s`, table),
			fmt.Sprintf(`CREATE TRIGGER IF NOT EXISTS %[1]s_identity AFTER INSERT ON %[1]s BEGIN
 INSERT INTO %[1]s_sync VALUES (new.id, lower(hex(randomblob(16)))); END`, table))
		for _, op := range []string{"INSERT", "UPDATE", "DELETE"} {
			statements = append(statements, fmt.Sprintf(`CREATE TRIGGER IF NOT EXISTS %[1]s_revision_%[2]s AFTER %[2]s ON %[1]s BEGIN
 UPDATE sync_state SET revision=revision+1; END`, table, op))
		}
	}
	for _, statement := range statements {
		if err := tx.Exec(statement).Error; err != nil {
			return err
		}
	}
	return nil
}

// Sync returns a consistent snapshot, optionally applying a submitted edit first.
func Sync(ctx context.Context, input *models.Submission) (models.Snapshot, error) {
	var result models.Snapshot
	db, ok := sharedDatabase.(*sqliteDB)
	if !ok {
		return result, errors.New("sync requires SQLite")
	}
	err := db.data.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if input != nil {
			if err := applySubmission(tx, input); err != nil {
				return err
			}
		}
		if err := tx.Raw("SELECT server_id, revision FROM sync_state").Row().Scan(&result.ServerID, &result.Revision); err != nil {
			return err
		}
		rows, err := tx.Raw(`SELECT b.uid, c.name, s.uid, n.content, n.is_checked
 FROM check_lists c JOIN check_lists_sync b ON b.id=c.id
 LEFT JOIN notes n ON n.checklist_id=c.id LEFT JOIN notes_sync s ON s.id=n.id
 ORDER BY c.id,n.id`).Rows()
		if err != nil {
			return err
		}
		defer rows.Close()
		result.Notebooks = []models.Notebook{}
		var current *models.Notebook
		for rows.Next() {
			var id, name string
			var noteID, content *string
			var done *bool
			if err := rows.Scan(&id, &name, &noteID, &content, &done); err != nil {
				return err
			}
			if current == nil || current.ID != id {
				result.Notebooks = append(result.Notebooks, models.Notebook{ID: id, Name: name, Notes: []models.SyncNote{}})
				current = &result.Notebooks[len(result.Notebooks)-1]
			}
			if noteID != nil {
				current.Notes = append(current.Notes, models.SyncNote{ID: *noteID, Text: *content, Done: done})
			}
		}
		return rows.Err()
	})
	return result, err
}

func applySubmission(tx *gorm.DB, input *models.Submission) error {
	var server string
	var revision int64
	if err := tx.Raw("SELECT server_id, revision FROM sync_state").Row().Scan(&server, &revision); err != nil {
		return err
	}
	if input.ServerID != server {
		return ErrSyncConflict
	}
	payload, err := json.Marshal(input)
	if err != nil {
		return err
	}
	digest := sha256.Sum256(payload)
	var sequence int64
	var replay bool
	if err := tx.Raw(`SELECT COALESCE(MAX(sequence),0), COALESCE(MAX(digest=?),0)
 FROM sync_clients WHERE client_id=?`, digest[:], input.ClientID).Row().Scan(&sequence, &replay); err != nil {
		return err
	}
	if replay {
		return nil
	}
	if input.Revision != revision || input.Sequence != sequence+1 {
		return ErrSyncConflict
	}
	if err := replaceLibrary(tx, input.Notebooks); err != nil {
		return err
	}
	return tx.Exec(`INSERT OR REPLACE INTO sync_clients VALUES (?,?,?)`, input.ClientID, input.Sequence, digest[:]).Error
}

func identities(tx *gorm.DB, table string) (map[string]int64, error) {
	rows, err := tx.Raw("SELECT uid,id FROM " + table + "_sync").Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make(map[string]int64)
	for rows.Next() {
		var uid string
		var id int64
		if err := rows.Scan(&uid, &id); err != nil {
			return nil, err
		}
		ids[uid] = id
	}
	return ids, rows.Err()
}

func replaceLibrary(tx *gorm.DB, books []models.Notebook) error {
	lists, err := identities(tx, "check_lists")
	if err != nil {
		return err
	}
	notes, err := identities(tx, "notes")
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, book := range books {
		id, exists := lists[book.ID]
		if !exists {
			row := models.CheckList{Name: book.Name, Created_at: now}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
			id = row.ID
			if err := tx.Exec("UPDATE check_lists_sync SET uid=? WHERE id=?", book.ID, id).Error; err != nil {
				return err
			}
		} else if err := tx.Exec("UPDATE check_lists SET name=? WHERE id=? AND name<>?", book.Name, id, book.Name).Error; err != nil {
			return err
		}
		delete(lists, book.ID)
		for _, note := range book.Notes {
			noteID, exists := notes[note.ID]
			if !exists {
				row := models.Note{ChecklistID: id, Content: note.Text, Is_checked: *note.Done, Created_at: now}
				if err := tx.Create(&row).Error; err != nil {
					return err
				}
				if err := tx.Exec("UPDATE notes_sync SET uid=? WHERE id=?", note.ID, row.ID).Error; err != nil {
					return err
				}
			} else if err := tx.Exec(`UPDATE notes SET checklist_id=?,content=?,is_checked=? WHERE id=?
 AND (checklist_id<>? OR content<>? OR is_checked<>?)`, id, note.Text, *note.Done, noteID, id, note.Text, *note.Done).Error; err != nil {
				return err
			}
			delete(notes, note.ID)
		}
	}
	for _, id := range notes {
		if err := tx.Delete(&models.Note{}, id).Error; err != nil {
			return err
		}
	}
	for _, id := range lists {
		if err := tx.Delete(&models.CheckList{}, id).Error; err != nil {
			return err
		}
	}
	return nil
}
