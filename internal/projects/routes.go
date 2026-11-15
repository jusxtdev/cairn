package projects

import "github.com/go-chi/chi/v5"

func (h *ProjectsHandler)ProtectedRoutes(r chi.Router) {
	r.Post("/", h.CreateProject)
}