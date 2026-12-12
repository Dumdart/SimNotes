package routes

import (
	"github.com/Dumdart/SimNotes/src/api/internal/handlers"
	"github.com/go-chi/chi"
)

func Routes(r *chi.Mux) {
	r.Get("/", handlers.PingRoute)
	r.Get("/notes", handlers.GetNotesRoute)

	r.Get("/checklists", handlers.GetCheckLists)
	r.Post("/checklists", handlers.CreateChecklist)
	r.Get("/checklists/{checklist_id}", handlers.GetChecklist)
}
