package models

import (
	"bytes"
	"encoding/json"
	"errors"
	"time"
)

type Note struct {
	Id         int64     `json:"id"`
	Content    string    `json:"content"`
	Is_checked bool      `json:"is_checked"`
	Created_at time.Time `json:"created_at"`
}

type NotesResponse struct {
	Notes []Note `json:"notes"`
}

type NoteResponse struct {
	Note Note `json:"note"`
}

type CheckList struct {
	Id         int64     `json:"id"`
	Name       string    `json:"name"`
	Created_at time.Time `json:"created_at"`
	Notes      []Note    `json:"notes"`
}

type ChecklistsResponse struct {
	Checklists []CheckList `json:"checklists"`
}

type ChecklistResponse struct {
	Checklist CheckList `json:"checklist"`
}

type CreateChecklistRequest struct {
	Name       string              `json:"name"`
	Notes      []CreateNoteRequest `json:"notes"`
	Created_at *time.Time          `json:"created_at"` // Date of (offline) creation
}

type CreateNoteRequest struct {
	Content   string     `json:"content"`
	IsChecked bool       `json:"is_checked"`
	CreatedAt *time.Time `json:"created_at,omitempty"` // Date of (offline) creation
}

func (n *CreateNoteRequest) UnmarshalJSON(data []byte) error {
	// Omission defaults to false. An explicit null clears the pointer.
	var input struct {
		Content   string     `json:"content"`
		IsChecked *bool      `json:"is_checked"`
		CreatedAt *time.Time `json:"created_at"`
	}
	input.IsChecked = new(bool)
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return err
	}
	if input.IsChecked == nil {
		return errors.New("is_checked cannot be null")
	}
	// Reject offsets that time.Time accepts but cannot encode in a response.
	if input.CreatedAt != nil {
		if _, err := input.CreatedAt.MarshalJSON(); err != nil {
			return err
		}
	}
	*n = CreateNoteRequest{Content: input.Content, IsChecked: *input.IsChecked, CreatedAt: input.CreatedAt}
	return nil
}

type PingReport struct {
	Status string `json:"status"`
}
