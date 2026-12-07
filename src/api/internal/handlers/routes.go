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

	res := models.NotesResponse{
		Notes: *(*db).GetAllNotes(),
	}

	payload, err := json.Marshal(res)

	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(payload)
}

func PingRoute(w http.ResponseWriter, r *http.Request) {
	p := models.PingReport{Status: "ok"}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)

	json.NewEncoder(w).Encode(p)
}
