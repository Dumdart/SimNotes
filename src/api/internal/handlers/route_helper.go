package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/Dumdart/SimNotes/src/api/api"
	database "github.com/Dumdart/SimNotes/src/api/internal/data"
	"github.com/go-chi/chi"
)

// Get checklistid from http-query
func checklistIDFromPath(r *http.Request) (int64, error) {
	rawID := chi.URLParam(r, "checklist_id")
	return strconv.ParseInt(rawID, 10, 64)
}

// Get noteid from http-query
func noteIDFromPath(r *http.Request) (int64, error) {
	rawID := chi.URLParam(r, "note_id")
	return strconv.ParseInt(rawID, 10, 64)
}

func decodeRequest(r *http.Request, data any) bool {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(data); err != nil {
		return false
	}
	return decoder.Decode(new(json.RawMessage)) == io.EOF
}

// Set content-type and status code
func writeJson(w http.ResponseWriter, status_code int, data any) {
	payload, err := json.Marshal(data)

	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status_code)
	w.Write(payload)
}

func handleDatabaseErrors(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, database.ErrChecklistNotFound):
		api.NotFoundHandler(w, "Checklist not found")
	case errors.Is(err, database.ErrNoteNotFound):
		api.NotFoundHandler(w, "Note not found")
	case errors.Is(err, database.ErrInvalidChecklistName):
		api.UnprocessableIdentityHandler(w, "Invalid checklist name")
	case errors.Is(err, database.ErrInvalidNoteContent):
		api.UnprocessableIdentityHandler(w, "Invalid note content")
	default:
		api.InternalErrorHandler(w)
	}
}
