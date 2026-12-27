package routes

import (
	"github.com/Dumdart/SimNotes/src/api/internal/handlers"
	"github.com/go-chi/chi"
)

func Routes(r chi.Router) {
	r.Get("/", handlers.PingRoute)
	r.Get("/sync", handlers.SyncRoute)
	r.Post("/sync", handlers.SyncRoute)

	r.Get("/notes", handlers.GetNotesRoute)
	r.Get("/checklists", handlers.GetCheckListsRoute)
	r.Post("/checklists", handlers.CreateChecklistRoute)
	r.Get("/checklists/{checklist_id}", handlers.GetChecklistRoute)
	r.Put("/checklists/{checklist_id}", handlers.UpdateChecklistRoute)
	r.Delete("/checklists/{checklist_id}", handlers.DeleteChecklistRoute)

	r.Get("/checklists/{checklist_id}/notes", handlers.GetChecklistNotesRoute)
	r.Post("/checklists/{checklist_id}/notes", handlers.CreateNoteRoute)
	r.Get("/checklists/{checklist_id}/notes/{note_id}", handlers.GetNoteRoute)
	r.Put("/checklists/{checklist_id}/notes/{note_id}", handlers.UpdateNoteRoute)
	r.Delete("/checklists/{checklist_id}/notes/{note_id}", handlers.DeleteNoteRoute)
}
