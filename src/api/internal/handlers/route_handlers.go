package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/Dumdart/SimNotes/src/api/api"
	"github.com/Dumdart/SimNotes/src/api/internal/models"
	"github.com/go-chi/chi"

	database "github.com/Dumdart/SimNotes/src/api/internal/data"
)

func GetNotesRoute(w http.ResponseWriter, r *http.Request) {
	db, err := database.NewDatabase()
	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	notes, err := (*db).GetAllNotes()
	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	res := models.NotesResponse{
		Notes: *notes,
	}

	payload, err := json.Marshal(res)

	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(payload)
}

func GetCheckLists(w http.ResponseWriter, r *http.Request) {
	db, err := database.NewDatabase()
	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	cl, err := (*db).GetChecklists()

	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	res := models.ChecklistsResponse{
		Checklists: cl,
	}

	payload, err := json.Marshal(res)

	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(payload)
}

func CreateChecklist(w http.ResponseWriter, r *http.Request) {
	db, err := database.NewDatabase()

	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	var data = models.CreateChecklistRequest{}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&data); err != nil {
		api.UnprocessableContentHandler(w)
		return
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		api.UnprocessableContentHandler(w)
		return
	}

	// Decoding can accept timestamps that encoding rejects.
	if _, err := json.Marshal(data); err != nil {
		api.UnprocessableContentHandler(w)
		return
	}

	res, err := (*db).CreateChecklist(data)
	if err != nil {
		switch {
		case errors.Is(err, database.ErrInvalidChecklistName):
			api.CustomErrorHandler(w, http.StatusUnprocessableEntity, "Invalid checklist name")
		case errors.Is(err, database.ErrInvalidNoteContent):
			api.CustomErrorHandler(w, http.StatusUnprocessableEntity, "Invalid note content")
		default:
			api.BadRequestHandler(w, "Unable to create checklist")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)

	json.NewEncoder(w).Encode(res)
}

func GetChecklist(w http.ResponseWriter, r *http.Request) {
	db, err := database.NewDatabase()

	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	rawId := chi.URLParam(r, "checklist_id")
	id, err := strconv.ParseInt(rawId, 10, 64)

	if err != nil {
		api.BadRequestHandler(w, "Invalid checklist ID")
		return
	}

	res, err := (*db).GetChecklist(id)

	if err != nil {
		api.NotFoundHandler(w, "Checklist not found")
		return
	}

	payload, err := json.Marshal(res)

	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(payload)
}

func Update_checklist(w http.ResponseWriter, r *http.Request) {

}

func DeleteChecklist(w http.ResponseWriter, r *http.Request) {

}

func GetChecklistNotes(w http.ResponseWriter, r *http.Request) {
	return
}

func CreateNote(w http.ResponseWriter, r *http.Request) {
	return
}

func GetNote(w http.ResponseWriter, r *http.Request) {
	return
}

func UpdateNote(w http.ResponseWriter, r *http.Request) {
	return
}

func DeleteNote(w http.ResponseWriter, r *http.Request) {
	return
}

func PingRoute(w http.ResponseWriter, r *http.Request) {
	p := models.PingReport{Status: "ok"}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)

	json.NewEncoder(w).Encode(p)
}
