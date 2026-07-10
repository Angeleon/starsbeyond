package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/angeleon/starsbeyond/internal/model"
	"github.com/angeleon/starsbeyond/internal/store"
)

// FeatureCreate handles form submission to create a feature under a project.
// POST /projects/{id}/features
func (h *Handlers) FeatureCreate(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.projectIDFromParam(r, "id")
	if err != nil || projectID == (uuid.UUID{}) {
		http.Error(w, "project not found", http.StatusNotFound)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	ft, err := h.store.CreateFeature(r.Context(), store.CreateFeatureParams{
		ProjectID:   projectID,
		Title:       r.FormValue("title"),
		Description: r.FormValue("description"),
	})
	if err != nil {
		http.Error(w, "failed to create feature: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if isHTMX(r) {
		h.templates.ExecuteTemplate(w, "partials/feature_row.html", ft)
		return
	}
	http.Redirect(w, r, "/projects/"+projectID.String(), http.StatusSeeOther)
}

// FeatureUpdateStatus updates a feature's status.
// POST /features/{id}/status
func (h *Handlers) FeatureUpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid feature ID", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	ft, err := h.store.GetFeature(r.Context(), id)
	if err != nil || ft == nil {
		http.Error(w, "feature not found", http.StatusNotFound)
		return
	}

	_, err = h.store.UpdateFeature(r.Context(), store.UpdateFeatureParams{
		ID:          id,
		Title:       ft.Title,
		Description: ft.Description,
		Position:    ft.Position,
		Status:      model.FeatureStatus(r.FormValue("status")),
	})
	if err != nil {
		http.Error(w, "failed to update feature: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/projects/"+ft.ProjectID.String(), http.StatusSeeOther)
}

// FeatureDelete removes a feature.
// DELETE /features/{id}
func (h *Handlers) FeatureDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid feature ID", http.StatusBadRequest)
		return
	}

	if err := h.store.DeleteFeature(r.Context(), id); err != nil {
		http.Error(w, "failed to delete feature: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
