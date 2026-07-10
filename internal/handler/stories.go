package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/angeleon/starsbeyond/internal/model"
	"github.com/angeleon/starsbeyond/internal/store"
)

// StoryCreate handles form submission to create a story.
// POST /projects/{id}/stories
func (h *Handlers) StoryCreate(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.projectIDFromParam(r, "id")
	if err != nil || projectID == (uuid.UUID{}) {
		http.Error(w, "project not found", http.StatusNotFound)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	priority := model.Priority(r.FormValue("priority"))
	if priority == "" {
		priority = model.PriorityMedium
	}

	var featureID *uuid.UUID
	if s := r.FormValue("feature_id"); s != "" {
		if bid, err := uuid.Parse(s); err == nil {
			featureID = &bid
		}
	}

	story, err := h.store.CreateStory(r.Context(), store.CreateStoryParams{
		ProjectID:   projectID,
		FeatureID: featureID,
		Title:       r.FormValue("title"),
		Description: r.FormValue("description"),
		Verify:      r.FormValue("verify"),
		Acceptance:  r.FormValue("acceptance"),
		Priority:    priority,
	})
	if err != nil {
		http.Error(w, "failed to create story: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if isHTMX(r) {
		// For new stories we have no feature title cache; fetch it if set.
		featureTitles := map[string]string{}
		if story.FeatureID != nil {
			if ft, err := h.store.GetFeature(r.Context(), *story.FeatureID); err == nil && ft != nil {
				featureTitles[ft.ID.String()] = ft.Title
			}
		}
		h.templates.ExecuteTemplate(w, "partials/story_row.html", map[string]any{
			"Story":            story,
			"FeatureTitles": featureTitles,
		})
		return
	}
	http.Redirect(w, r, "/projects/"+projectID.String(), http.StatusSeeOther)
}

// StoryEditForm renders the edit form for a story.
// GET /stories/{id}/edit
func (h *Handlers) StoryEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid story ID", http.StatusBadRequest)
		return
	}

	story, err := h.store.GetStory(r.Context(), id)
	if err != nil || story == nil {
		http.Error(w, "story not found", http.StatusNotFound)
		return
	}

	features, err := h.store.ListFeatures(r.Context(), story.ProjectID)
	if err != nil {
		http.Error(w, "failed to list features: "+err.Error(), http.StatusInternalServerError)
		return
	}

	h.templates.ExecuteTemplate(w, "story_edit.html", map[string]any{
		"Title":      "Edit Story",
		"Story":       story,
		"Features": features,
	})
}

// StoryUpdate handles form submission to update a story.
// POST /stories/{id}/edit
func (h *Handlers) StoryUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid story ID", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	story, err := h.store.GetStory(r.Context(), id)
	if err != nil || story == nil {
		http.Error(w, "story not found", http.StatusNotFound)
		return
	}

	priority := model.Priority(r.FormValue("priority"))
	if priority == "" {
		priority = story.Priority
	}

	var featureID *uuid.UUID
	if s := r.FormValue("feature_id"); s != "" {
		if bid, err := uuid.Parse(s); err == nil {
			featureID = &bid
		}
	}

	if _, err := h.store.UpdateStory(r.Context(), store.UpdateStoryParams{
		ID:          id,
		FeatureID: featureID,
		Title:       r.FormValue("title"),
		Description: r.FormValue("description"),
		Verify:      r.FormValue("verify"),
		Acceptance:  r.FormValue("acceptance"),
		Priority:    priority,
		Status:      story.Status,
	}); err != nil {
		http.Error(w, "failed to update story: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/projects/"+story.ProjectID.String(), http.StatusSeeOther)
}

// StoryDelete removes a story.
// DELETE /stories/{id}
func (h *Handlers) StoryDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid story ID", http.StatusBadRequest)
		return
	}

	if err := h.store.DeleteStory(r.Context(), id); err != nil {
		http.Error(w, "failed to delete story: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
