package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/angeleon/starsbeyond/internal/model"
	"github.com/angeleon/starsbeyond/internal/store"
)

// BreakdownCreate handles form submission to create a breakdown under a project.
// POST /projects/{id}/breakdowns
func (h *Handlers) BreakdownCreate(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.projectIDFromParam(r, "id")
	if err != nil || projectID == (uuid.UUID{}) {
		http.Error(w, "project not found", http.StatusNotFound)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	bd, err := h.store.CreateBreakdown(r.Context(), store.CreateBreakdownParams{
		ProjectID:   projectID,
		Title:       r.FormValue("title"),
		Description: r.FormValue("description"),
	})
	if err != nil {
		http.Error(w, "failed to create breakdown: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if isHTMX(r) {
		h.templates.ExecuteTemplate(w, "partials/breakdown_row.html", bd)
		return
	}
	http.Redirect(w, r, "/projects/"+projectID.String(), http.StatusSeeOther)
}

// BreakdownUpdateStatus updates a breakdown's status.
// POST /breakdowns/{id}/status
func (h *Handlers) BreakdownUpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid breakdown ID", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	bd, err := h.store.GetBreakdown(r.Context(), id)
	if err != nil || bd == nil {
		http.Error(w, "breakdown not found", http.StatusNotFound)
		return
	}

	_, err = h.store.UpdateBreakdown(r.Context(), store.UpdateBreakdownParams{
		ID:          id,
		Title:       bd.Title,
		Description: bd.Description,
		Position:    bd.Position,
		Status:      model.BreakdownStatus(r.FormValue("status")),
	})
	if err != nil {
		http.Error(w, "failed to update breakdown: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/projects/"+bd.ProjectID.String(), http.StatusSeeOther)
}

// BreakdownDelete removes a breakdown.
// DELETE /breakdowns/{id}
func (h *Handlers) BreakdownDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid breakdown ID", http.StatusBadRequest)
		return
	}

	if err := h.store.DeleteBreakdown(r.Context(), id); err != nil {
		http.Error(w, "failed to delete breakdown: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
