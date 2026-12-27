package models

import "strings"

type SyncNote struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Done *bool  `json:"isDone"`
}

type Notebook struct {
	ID    string     `json:"id"`
	Name  string     `json:"name"`
	Notes []SyncNote `json:"notes"`
}

type Snapshot struct {
	ServerID  string     `json:"serverId"`
	Revision  int64      `json:"revision"`
	Notebooks []Notebook `json:"notebooks"`
}

type Submission struct {
	Snapshot
	ClientID string `json:"clientId"`
	Sequence int64  `json:"sequence"`
}

func (s Submission) Valid() bool {
	if s.ServerID == "" || s.Revision < 1 || strings.TrimSpace(s.ClientID) == "" || len(s.ClientID) > 128 || s.Sequence < 1 || s.Notebooks == nil {
		return false
	}
	seen := make(map[string]bool)
	unique := func(id string) bool {
		if strings.TrimSpace(id) == "" || len(id) > 128 || seen[id] {
			return false
		}
		seen[id] = true
		return true
	}
	for _, book := range s.Notebooks {
		if !unique(book.ID) || strings.TrimSpace(book.Name) == "" || book.Notes == nil {
			return false
		}
		for _, note := range book.Notes {
			if !unique(note.ID) || strings.TrimSpace(note.Text) == "" || note.Done == nil {
				return false
			}
		}
	}
	return true
}
