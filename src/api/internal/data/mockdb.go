package tools

import (
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Dumdart/SimNotes/src/api/internal/models"
)

type mockDB struct {
	mu              sync.RWMutex
	checklists      []models.CheckList
	lastChecklistID int64
	lastNoteID      int64
}

var seedChecklists = []models.CheckList{
	{
		Id:         1,
		Name:       "Cooking",
		Created_at: time.Date(2026, time.November, 15, 9, 0, 0, 0, time.UTC),
		Notes: []models.Note{
			{
				Id:         1,
				Content:    "Milk",
				Is_checked: true,
				Created_at: time.Date(2026, time.November, 15, 9, 1, 0, 0, time.UTC),
			},
			{
				Id:         2,
				Content:    "Bread",
				Is_checked: false,
				Created_at: time.Date(2026, time.November, 15, 9, 2, 0, 0, time.UTC),
			},
			{
				Id:         3,
				Content:    "Ginger",
				Is_checked: false,
				Created_at: time.Date(2026, time.November, 15, 9, 3, 0, 0, time.UTC),
			},
		},
	},
	{
		Id:         2,
		Name:       "Weekend tasks",
		Created_at: time.Date(2026, time.November, 15, 10, 0, 0, 0, time.UTC),
		Notes: []models.Note{
			{
				Id:         4,
				Content:    "Do the laundry",
				Is_checked: true,
				Created_at: time.Date(2026, time.November, 15, 10, 1, 0, 0, time.UTC),
			},
			{
				Id:         5,
				Content:    "Water the plants",
				Is_checked: false,
				Created_at: time.Date(2026, time.November, 15, 10, 2, 0, 0, time.UTC),
			},
			{
				Id:         6,
				Content:    "Clean the kitchen",
				Is_checked: false,
				Created_at: time.Date(2026, time.November, 15, 10, 3, 0, 0, time.UTC),
			},
		},
	},
}

var sharedMockDB = newMockDB()

func newMockDB() *mockDB {
	db := &mockDB{checklists: cloneChecklists(seedChecklists)}
	for _, checklist := range db.checklists {
		db.lastChecklistID = max(db.lastChecklistID, checklist.Id)
		for _, note := range checklist.Notes {
			db.lastNoteID = max(db.lastNoteID, note.Id)
		}
	}
	return db
}

func (d *mockDB) GetAllNotes() (*[]models.Note, error) {
	time.Sleep(time.Second * 2)

	d.mu.RLock()
	defer d.mu.RUnlock()

	result := []models.Note{}
	for _, checklist := range d.checklists {
		result = append(result, checklist.Notes...)
	}

	return &result, nil
}

func (d *mockDB) GetChecklists() ([]models.CheckList, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	return cloneChecklists(d.checklists), nil
}

func (d *mockDB) CreateChecklist(data models.CreateChecklistRequest) (models.CheckList, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if err := validateChecklistName(data.Name); err != nil {
		return models.CheckList{}, err
	}
	for _, note := range data.Notes {
		if err := validateNoteContent(note.Content); err != nil {
			return models.CheckList{}, err
		}
	}

	now := time.Now().UTC()
	if data.Created_at == nil {
		data.Created_at = &now
	}

	d.lastChecklistID++
	notes := make([]models.Note, 0, len(data.Notes))
	for _, note := range data.Notes {
		d.lastNoteID++
		notes = append(notes, newNote(d.lastNoteID, note, now))
	}

	checklist := models.CheckList{
		Id:         d.lastChecklistID,
		Name:       data.Name,
		Notes:      notes,
		Created_at: *data.Created_at,
	}
	d.checklists = append(d.checklists, checklist)
	return cloneChecklist(checklist), nil
}

func (d *mockDB) GetChecklist(checklistID int64) (models.CheckList, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	index, err := d.checklistIndex(checklistID)
	if err != nil {
		return models.CheckList{}, err
	}
	return cloneChecklist(d.checklists[index]), nil
}

func (d *mockDB) UpdateChecklist(checklistID int64, name string) (models.CheckList, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	index, err := d.checklistIndex(checklistID)
	if err != nil {
		return models.CheckList{}, err
	}
	if err := validateChecklistName(name); err != nil {
		return models.CheckList{}, err
	}
	d.checklists[index].Name = name
	return cloneChecklist(d.checklists[index]), nil
}

func (d *mockDB) DeleteChecklist(checklistID int64) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	index, err := d.checklistIndex(checklistID)
	if err != nil {
		return err
	}
	d.checklists = slices.Delete(d.checklists, index, index+1)
	return nil
}

func (d *mockDB) GetChecklistNotes(checklistID int64) ([]models.Note, error) {
	checklist, err := d.GetChecklist(checklistID)
	return checklist.Notes, err
}

func newNote(id int64, data models.CreateNoteRequest, createdAt time.Time) models.Note {
	if data.CreatedAt != nil {
		createdAt = *data.CreatedAt
	}
	return models.Note{Id: id, Content: data.Content, Is_checked: data.IsChecked, Created_at: createdAt}
}

func (d *mockDB) CreateNote(checklistID int64, data models.CreateNoteRequest) (models.Note, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	index, err := d.checklistIndex(checklistID)
	if err != nil {
		return models.Note{}, err
	}
	if err := validateNoteContent(data.Content); err != nil {
		return models.Note{}, err
	}
	d.lastNoteID++
	note := newNote(d.lastNoteID, data, time.Now().UTC())

	checklist := &d.checklists[index]
	checklist.Notes = append(checklist.Notes, note)
	return note, nil
}

func (d *mockDB) GetNote(checklistID, noteID int64) (models.Note, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	checklist, index, err := d.findNote(checklistID, noteID)
	if err != nil {
		return models.Note{}, err
	}
	return checklist.Notes[index], nil
}

func (d *mockDB) UpdateNote(checklistID, noteID int64, content string, isChecked bool) (models.Note, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	checklist, index, err := d.findNote(checklistID, noteID)
	if err != nil {
		return models.Note{}, err
	}
	if err := validateNoteContent(content); err != nil {
		return models.Note{}, err
	}
	note := &checklist.Notes[index]
	note.Content = content
	note.Is_checked = isChecked
	return *note, nil
}

func (d *mockDB) DeleteNote(checklistID, noteID int64) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	checklist, index, err := d.findNote(checklistID, noteID)
	if err != nil {
		if _, err := d.checklistIndex(checklistID); err != nil {
			return ErrChecklistNotFound
		}

		return ErrNoteNotFound
	}
	checklist.Notes = slices.Delete(checklist.Notes, index, index+1)
	return nil
}

// Callers hold the store lock while looking up or using slice indices.
func (d *mockDB) checklistIndex(checklistID int64) (int, error) {
	for i := range d.checklists {
		if d.checklists[i].Id == checklistID {
			return i, nil
		}
	}
	return 0, ErrChecklistNotFound
}

func (d *mockDB) findNote(checklistID, noteID int64) (*models.CheckList, int, error) {
	index, err := d.checklistIndex(checklistID)
	if err != nil {
		return nil, 0, err
	}
	checklist := &d.checklists[index]
	for i := range checklist.Notes {
		if checklist.Notes[i].Id == noteID {
			return checklist, i, nil
		}
	}
	return nil, 0, ErrNoteNotFound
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

func cloneChecklist(checklist models.CheckList) models.CheckList {
	checklist.Notes = slices.Clone(checklist.Notes)
	return checklist
}

func cloneChecklists(checklists []models.CheckList) []models.CheckList {
	result := make([]models.CheckList, len(checklists))
	for i, checklist := range checklists {
		result[i] = cloneChecklist(checklist)
	}
	return result
}

func (d *mockDB) SetupDatabase() error {
	return nil
}
