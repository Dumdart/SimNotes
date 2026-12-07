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

type CheckList struct {
	// Id   int
	Name  string `json:"name"`
	Notes []Note `json:"notes"`
	// Created_at time
}

type PingReport struct {
	Status string `json:"status"`
}
