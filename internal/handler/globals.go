package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/angeleon/starsbeyond/internal/store"
)

// GlobalsPage renders the globals management page.
// GET /globals
func (h *Handlers) GlobalsPage(w http.ResponseWriter, r *http.Request) {
	contextFiles, err := h.store.ListContextFiles(r.Context(), nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	skills, err := h.store.ListSkills(r.Context(), nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.templates.ExecuteTemplate(w, "globals.html", map[string]any{
		"Title":        "Global Context & Skills",
		"ContextFiles": contextFiles,
		"Skills":       skills,
	})
}

// GlobalContextFileCreate handles adding a new global context file.
// POST /globals/context
func (h *Handlers) GlobalContextFileCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	cf, err := h.store.CreateContextFile(r.Context(), store.CreateContextFileParams{
		ProjectID: nil,
		Name:      r.FormValue("name"),
		Body:      r.FormValue("body"),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if isHTMX(r) {
		h.templates.ExecuteTemplate(w, "partials/context_file_row.html", map[string]any{
			"ContextFile": cf,
			"EditBase":    "/globals/context",
		})
		return
	}
	http.Redirect(w, r, "/globals", http.StatusSeeOther)
}

// GlobalContextFileEditForm renders the edit form for a global context file.
// GET /globals/context/{id}/edit
func (h *Handlers) GlobalContextFileEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid ID", http.StatusBadRequest)
		return
	}
	cf, err := h.store.GetContextFile(r.Context(), id)
	if err != nil || cf == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	h.templates.ExecuteTemplate(w, "context_file_edit.html", map[string]any{
		"Title":       "Edit Context File",
		"ContextFile": cf,
		"FormAction":  "/globals/context/" + id.String() + "/edit",
		"CancelURL":   "/globals",
	})
}

// GlobalContextFileUpdate handles the edit form submission for a global context file.
// POST /globals/context/{id}/edit
func (h *Handlers) GlobalContextFileUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid ID", http.StatusBadRequest)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	if _, err := h.store.UpdateContextFile(r.Context(), store.UpdateContextFileParams{
		ID:   id,
		Name: r.FormValue("name"),
		Body: r.FormValue("body"),
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/globals", http.StatusSeeOther)
}

// GlobalContextFileDelete deletes a global context file.
// DELETE /globals/context/{id}
func (h *Handlers) GlobalContextFileDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid ID", http.StatusBadRequest)
		return
	}
	if err := h.store.DeleteContextFile(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// GlobalSkillCreate handles adding a new global skill.
// POST /globals/skills
func (h *Handlers) GlobalSkillCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	sk, err := h.store.CreateSkill(r.Context(), store.CreateSkillParams{
		ProjectID: nil,
		Name:      r.FormValue("name"),
		Body:      r.FormValue("body"),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if isHTMX(r) {
		h.templates.ExecuteTemplate(w, "partials/skill_row.html", map[string]any{
			"Skill":    sk,
			"EditBase": "/globals/skills",
		})
		return
	}
	http.Redirect(w, r, "/globals", http.StatusSeeOther)
}

// GlobalSkillEditForm renders the edit form for a global skill.
// GET /globals/skills/{id}/edit
func (h *Handlers) GlobalSkillEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid ID", http.StatusBadRequest)
		return
	}
	sk, err := h.store.GetSkill(r.Context(), id)
	if err != nil || sk == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	h.templates.ExecuteTemplate(w, "skill_edit.html", map[string]any{
		"Title":     "Edit Skill",
		"Skill":     sk,
		"FormAction": "/globals/skills/" + id.String() + "/edit",
		"CancelURL": "/globals",
	})
}

// GlobalSkillUpdate handles the edit form submission for a global skill.
// POST /globals/skills/{id}/edit
func (h *Handlers) GlobalSkillUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid ID", http.StatusBadRequest)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	if _, err := h.store.UpdateSkill(r.Context(), store.UpdateSkillParams{
		ID:   id,
		Name: r.FormValue("name"),
		Body: r.FormValue("body"),
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/globals", http.StatusSeeOther)
}

// GlobalSkillDelete deletes a global skill.
// DELETE /globals/skills/{id}
func (h *Handlers) GlobalSkillDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid ID", http.StatusBadRequest)
		return
	}
	if err := h.store.DeleteSkill(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
