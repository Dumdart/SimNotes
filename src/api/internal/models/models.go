package models

import "time"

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
	Checklist CheckList `json:"note"`
}

type CreateChecklistRequest struct {
	Name       string              `json:"name"`
	Notes      []CreateNoteRequest `json:"notes"`
	Created_at *time.Time          `json:"created_at"` // Date of (offline) creation
}

type CreateNoteRequest struct {
	Content    string     `json:"content"`
	Is_checked bool       `json:"is_checked"`
	Created_at *time.Time `json:"created_at"` // Date of (offline) creation
}

type PingReport struct {
	Status string `json:"status"`
}
