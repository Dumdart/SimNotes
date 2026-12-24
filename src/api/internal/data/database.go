package tools

import (
	"errors"

	"github.com/Dumdart/SimNotes/src/api/internal/models"
)

var (
	ErrChecklistNotFound    = errors.New("checklist not found")
	ErrNoteNotFound         = errors.New("note not found")
	ErrInvalidChecklistName = errors.New("checklist name is invalid")
	ErrInvalidNoteContent   = errors.New("note content is invalid")
	ErrLoggerNotDefined     = errors.New("confiure logger")
)

type DatabaseInterface interface {
	GetAllNotes() (*[]models.Note, error)
	GetChecklists() ([]models.CheckList, error)
	CreateChecklist(data models.CreateChecklistRequest) (models.CheckList, error)
	GetChecklist(checklistID int64) (models.CheckList, error)
	UpdateChecklist(checklistID int64, name string) (models.CheckList, error)
	DeleteChecklist(checklistID int64) error
	GetChecklistNotes(checklistID int64) ([]models.Note, error)
	CreateNote(checklistID int64, data models.CreateNoteRequest) (models.Note, error)
	GetNote(checklistID, noteID int64) (models.Note, error)
	UpdateNote(checklistID, noteID int64, content string, isChecked bool) (models.Note, error)
	DeleteNote(checklistID, noteID int64) error
	SetupDatabase() error
}

func NewDatabase() (*DatabaseInterface, error) {
	var db DatabaseInterface = sharedSqliteDB

	err := db.SetupDatabase()

	if err != nil {
		return nil, err
	}

	return &db, nil
}
