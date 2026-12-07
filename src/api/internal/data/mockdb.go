package tools

import (
	"time"

	"github.com/Dumdart/SimNotes/src/api/internal/models"
)

type mockDB struct{}

var notes = map[string]models.Note{
	"1": {
		Id:         1,
		Content:    "Milk",
		Is_checked: false,
		Created_at: time.Now().Add(-time.Hour),
	},
	"2": {
		Id:         2,
		Content:    "Sausage",
		Is_checked: true,
		Created_at: time.Now(),
	},
	"3": {
		Id:         3,
		Content:    "Bread",
		Is_checked: false,
		Created_at: time.Now().Add(time.Hour),
	},
}

func (d *mockDB) GetAllNotes() *[]models.Note {
	time.Sleep(time.Second * 2)

	result := make([]models.Note, 0, len(notes))

	for _, note := range notes {
		result = append(result, note)
	}

	return &result
}

func (d *mockDB) SetupDatabase() error {
	return nil
}
