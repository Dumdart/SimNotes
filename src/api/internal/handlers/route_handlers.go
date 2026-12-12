package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Dumdart/SimNotes/src/api/api"
	"github.com/Dumdart/SimNotes/src/api/internal/models"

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
		handleDatabaseErrors(w, err)
		return
	}

	res := models.NotesResponse{
		Notes: *notes,
	}

	writeJson(w, http.StatusOK, res)
}

func GetCheckListsRoute(w http.ResponseWriter, r *http.Request) {
	db, err := database.NewDatabase()
	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	cl, err := (*db).GetChecklists()
	if err != nil {
		handleDatabaseErrors(w, err)
		return
	}

	res := models.ChecklistsResponse{
		Checklists: cl,
	}

	writeJson(w, http.StatusOK, res)
}

func CreateChecklistRoute(w http.ResponseWriter, r *http.Request) {
	db, err := database.NewDatabase()
	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	var data models.CreateChecklistRequest

	if !decodeRequest(r, &data) {
		api.UnprocessableContentHandler(w)
		return
	}

	// Decoding can accept timestamps that encoding rejects.
	if _, err := json.Marshal(data); err != nil {
		api.UnprocessableContentHandler(w)
		return
	}

	checklist, err := (*db).CreateChecklist(data)
	if err != nil {
		handleDatabaseErrors(w, err)
		return
	}

	writeJson(w, http.StatusCreated, models.ChecklistResponse{Checklist: checklist})
}

func GetChecklistRoute(w http.ResponseWriter, r *http.Request) {
	db, err := database.NewDatabase()
	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	id, err := checklistIDFromPath(r)

	if err != nil {
		api.BadRequestHandler(w, "Invalid checklist ID")
		return
	}

	checklist, err := (*db).GetChecklist(id)
	if err != nil {
		handleDatabaseErrors(w, err)
		return
	}

	writeJson(w, http.StatusOK, models.ChecklistResponse{Checklist: checklist})
}

func UpdateChecklistRoute(w http.ResponseWriter, r *http.Request) {
	db, err := database.NewDatabase()
	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	id, err := checklistIDFromPath(r)
	if err != nil {
		api.BadRequestHandler(w, "Invalid checklist ID")
		return
	}

	var data struct {
		Name string `json:"name"`
	}
	if !decodeRequest(r, &data) {
		api.UnprocessableContentHandler(w)
		return
	}

	checklist, err := (*db).UpdateChecklist(id, data.Name)
	if err != nil {
		handleDatabaseErrors(w, err)
		return
	}

	writeJson(w, http.StatusOK, models.ChecklistResponse{Checklist: checklist})
}

func DeleteChecklistRoute(w http.ResponseWriter, r *http.Request) {
	db, err := database.NewDatabase()
	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	id, err := checklistIDFromPath(r)
	if err != nil {
		api.BadRequestHandler(w, "Invalid checklist ID")
		return
	}

	if err := (*db).DeleteChecklist(id); err != nil {
		handleDatabaseErrors(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func GetChecklistNotesRoute(w http.ResponseWriter, r *http.Request) {
	db, err := database.NewDatabase()
	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	id, err := checklistIDFromPath(r)

	if err != nil {
		api.BadRequestHandler(w, "Invalid checklist ID")
		return
	}

	notes, err := (*db).GetChecklistNotes(id)
	if err != nil {
		handleDatabaseErrors(w, err)
		return
	}

	writeJson(w, http.StatusOK, models.NotesResponse{Notes: notes})
}

func CreateNoteRoute(w http.ResponseWriter, r *http.Request) {
	db, err := database.NewDatabase()
	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	clID, err := checklistIDFromPath(r)

	if err != nil {
		api.BadRequestHandler(w, "Invalid checklist id")
		return
	}

	var data models.CreateNoteRequest

	if !decodeRequest(r, &data) {
		api.UnprocessableContentHandler(w)
		return
	}

	note, err := (*db).CreateNote(clID, data)
	if err != nil {
		handleDatabaseErrors(w, err)
		return
	}

	writeJson(w, http.StatusCreated, models.NoteResponse{Note: note})
}

func GetNoteRoute(w http.ResponseWriter, r *http.Request) {
	db, err := database.NewDatabase()
	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	clID, err := checklistIDFromPath(r)

	if err != nil {
		api.BadRequestHandler(w, "Invalid checklist ID")
		return
	}

	noteID, err := noteIDFromPath(r)

	if err != nil {
		api.BadRequestHandler(w, "Invalid note ID")
		return
	}

	note, err := (*db).GetNote(clID, noteID)
	if err != nil {
		handleDatabaseErrors(w, err)
		return
	}

	writeJson(w, http.StatusOK, models.NoteResponse{Note: note})
}

func UpdateNoteRoute(w http.ResponseWriter, r *http.Request) {
	db, err := database.NewDatabase()
	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	clID, err := checklistIDFromPath(r)
	if err != nil {
		api.BadRequestHandler(w, "Invalid checklist ID")
		return
	}

	noteID, err := noteIDFromPath(r)
	if err != nil {
		api.BadRequestHandler(w, "Invalid note ID")
		return
	}

	var data struct {
		Content   string `json:"content"`
		IsChecked *bool  `json:"is_checked"`
	}
	// Omission defaults to false. An explicit null clears the pointer.
	data.IsChecked = new(bool)
	if !decodeRequest(r, &data) || data.IsChecked == nil {
		api.UnprocessableContentHandler(w)
		return
	}

	note, err := (*db).UpdateNote(clID, noteID, data.Content, *data.IsChecked)
	if err != nil {
		handleDatabaseErrors(w, err)
		return
	}

	writeJson(w, http.StatusOK, models.NoteResponse{Note: note})
}

func DeleteNoteRoute(w http.ResponseWriter, r *http.Request) {
	db, err := database.NewDatabase()
	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	clID, err := checklistIDFromPath(r)

	if err != nil {
		api.BadRequestHandler(w, "Invalid checklist ID")
		return
	}

	noteID, err := noteIDFromPath(r)

	if err != nil {
		api.BadRequestHandler(w, "Invalid note ID")
		return
	}

	if err := (*db).DeleteNote(clID, noteID); err != nil {
		handleDatabaseErrors(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func PingRoute(w http.ResponseWriter, r *http.Request) {
	p := models.PingReport{Status: "ok"}

	writeJson(w, http.StatusOK, p)
}
