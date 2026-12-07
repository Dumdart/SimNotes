package tools

import "github.com/Dumdart/SimNotes/src/api/internal/models"

type DatabaseInterface interface {
	GetAllNotes() *[]models.Note
	SetupDatabase() error
}

func NewDatabase() (*DatabaseInterface, error) {
	var db DatabaseInterface = &mockDB{}

	err := db.SetupDatabase()

	if err != nil {
		return nil, err
	}

	return &db, nil

}
