package tools

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Dumdart/SimNotes/src/api/internal/models"
)

var (
	ErrChecklistNotFound    = errors.New("checklist not found")
	ErrNoteNotFound         = errors.New("note not found")
	ErrInvalidChecklistName = errors.New("checklist name is invalid")
	ErrInvalidNoteContent   = errors.New("note content is invalid")
)

type DatabaseInterface interface {
	GetAllNotes(ctx context.Context) (*[]models.Note, error)
	GetChecklists(ctx context.Context) ([]models.CheckList, error)
	CreateChecklist(ctx context.Context, data models.CreateChecklistRequest) (models.CheckList, error)
	GetChecklist(ctx context.Context, checklistID int64) (models.CheckList, error)
	UpdateChecklist(ctx context.Context, checklistID int64, name string) (models.CheckList, error)
	DeleteChecklist(ctx context.Context, checklistID int64) error
	GetChecklistNotes(ctx context.Context, checklistID int64) ([]models.Note, error)
	CreateNote(ctx context.Context, checklistID int64, data models.CreateNoteRequest) (models.Note, error)
	GetNote(ctx context.Context, checklistID, noteID int64) (models.Note, error)
	UpdateNote(ctx context.Context, checklistID, noteID int64, content string, isChecked bool) (models.Note, error)
	DeleteNote(ctx context.Context, checklistID, noteID int64) error
}

// The server replaces the mock store with SQLite before serving requests.
var sharedDatabase DatabaseInterface = newMockDB()

func NewDatabase() DatabaseInterface {
	return sharedDatabase
}

func validateChecklistName(name string) error {
	if strings.TrimSpace(name) == "" {
		return ErrInvalidChecklistName
	}
	return nil
}

func validateNoteContent(content string) error {
	if strings.TrimSpace(content) == "" {
		return ErrInvalidNoteContent
	}
	return nil
}

func newNote(id int64, data models.CreateNoteRequest, createdAt time.Time) models.Note {
	if data.CreatedAt != nil {
		createdAt = *data.CreatedAt
	}
	return models.Note{ID: id, Content: data.Content, Is_checked: data.IsChecked, Created_at: createdAt}
}
