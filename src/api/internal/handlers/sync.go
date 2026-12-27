package handlers

import (
	"errors"
	"net/http"

	"github.com/Dumdart/SimNotes/src/api/api"
	database "github.com/Dumdart/SimNotes/src/api/internal/data"
	"github.com/Dumdart/SimNotes/src/api/internal/models"
)

func SyncRoute(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var input *models.Submission
	if r.Method == http.MethodPost {
		input = &models.Submission{}
		if !decodeRequest(r, input) || !input.Valid() {
			api.BadRequestHandler(w, "Invalid sync submission")
			return
		}
	}
	snapshot, err := database.Sync(r.Context(), input)
	if errors.Is(err, database.ErrSyncConflict) {
		api.CustomErrorHandler(w, http.StatusConflict, "Sync conflict")
		return
	}
	if err != nil {
		api.InternalErrorHandler(w)
		return
	}
	writeJson(w, http.StatusOK, snapshot)
}
