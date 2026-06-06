package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/angeleon/starsbeyond/internal/store"
)

// ProjectContextFileCreate adds a context file to a project.
// POST /projects/{id}/context
func (h *Handlers) ProjectContextFileCreate(w http.ResponseWriter, r *http.Request) {
	project, err := resolveProject(r.Context(), h.store, chi.URLParam(r, "id"))
	if err != nil || project == nil {
		http.Error(w, "project not found", http.StatusNotFound)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	cf, err := h.store.CreateContextFile(r.Context(), store.CreateContextFileParams{
		ProjectID: &project.ID,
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
			"EditBase":    "/projects/" + project.ID.String() + "/context",
		})
		return
	}
	http.Redirect(w, r, "/projects/"+project.ID.String(), http.StatusSeeOther)
}

// ProjectContextFileEditForm renders the edit form for a project context file.
// GET /projects/{id}/context/{cfid}/edit
func (h *Handlers) ProjectContextFileEditForm(w http.ResponseWriter, r *http.Request) {
	project, err := resolveProject(r.Context(), h.store, chi.URLParam(r, "id"))
	if err != nil || project == nil {
		http.Error(w, "project not found", http.StatusNotFound)
		return
	}
	cfid, err := uuid.Parse(chi.URLParam(r, "cfid"))
	if err != nil {
		http.Error(w, "invalid ID", http.StatusBadRequest)
		return
	}
	cf, err := h.store.GetContextFile(r.Context(), cfid)
	if err != nil || cf == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	h.templates.ExecuteTemplate(w, "context_file_edit.html", map[string]any{
		"Title":       "Edit Context File",
		"ContextFile": cf,
		"FormAction":  "/projects/" + project.ID.String() + "/context/" + cfid.String() + "/edit",
		"CancelURL":   "/projects/" + project.ID.String(),
	})
}

// ProjectContextFileUpdate handles the edit form submission for a project context file.
// POST /projects/{id}/context/{cfid}/edit
func (h *Handlers) ProjectContextFileUpdate(w http.ResponseWriter, r *http.Request) {
	project, err := resolveProject(r.Context(), h.store, chi.URLParam(r, "id"))
	if err != nil || project == nil {
		http.Error(w, "project not found", http.StatusNotFound)
		return
	}
	cfid, err := uuid.Parse(chi.URLParam(r, "cfid"))
	if err != nil {
		http.Error(w, "invalid ID", http.StatusBadRequest)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	if _, err := h.store.UpdateContextFile(r.Context(), store.UpdateContextFileParams{
		ID:   cfid,
		Name: r.FormValue("name"),
		Body: r.FormValue("body"),
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/projects/"+project.ID.String(), http.StatusSeeOther)
}

// ProjectContextFileDelete deletes a project context file.
// DELETE /projects/{id}/context/{cfid}
func (h *Handlers) ProjectContextFileDelete(w http.ResponseWriter, r *http.Request) {
	cfid, err := uuid.Parse(chi.URLParam(r, "cfid"))
	if err != nil {
		http.Error(w, "invalid ID", http.StatusBadRequest)
		return
	}
	if err := h.store.DeleteContextFile(r.Context(), cfid); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// ProjectSkillCreate adds a skill to a project.
// POST /projects/{id}/skills
func (h *Handlers) ProjectSkillCreate(w http.ResponseWriter, r *http.Request) {
	project, err := resolveProject(r.Context(), h.store, chi.URLParam(r, "id"))
	if err != nil || project == nil {
		http.Error(w, "project not found", http.StatusNotFound)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	sk, err := h.store.CreateSkill(r.Context(), store.CreateSkillParams{
		ProjectID: &project.ID,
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
			"EditBase": "/projects/" + project.ID.String() + "/skills",
		})
		return
	}
	http.Redirect(w, r, "/projects/"+project.ID.String(), http.StatusSeeOther)
}

// ProjectSkillEditForm renders the edit form for a project skill.
// GET /projects/{id}/skills/{sid}/edit
func (h *Handlers) ProjectSkillEditForm(w http.ResponseWriter, r *http.Request) {
	project, err := resolveProject(r.Context(), h.store, chi.URLParam(r, "id"))
	if err != nil || project == nil {
		http.Error(w, "project not found", http.StatusNotFound)
		return
	}
	sid, err := uuid.Parse(chi.URLParam(r, "sid"))
	if err != nil {
		http.Error(w, "invalid ID", http.StatusBadRequest)
		return
	}
	sk, err := h.store.GetSkill(r.Context(), sid)
	if err != nil || sk == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	h.templates.ExecuteTemplate(w, "skill_edit.html", map[string]any{
		"Title":      "Edit Skill",
		"Skill":      sk,
		"FormAction": "/projects/" + project.ID.String() + "/skills/" + sid.String() + "/edit",
		"CancelURL":  "/projects/" + project.ID.String(),
	})
}

// ProjectSkillUpdate handles the edit form submission for a project skill.
// POST /projects/{id}/skills/{sid}/edit
func (h *Handlers) ProjectSkillUpdate(w http.ResponseWriter, r *http.Request) {
	project, err := resolveProject(r.Context(), h.store, chi.URLParam(r, "id"))
	if err != nil || project == nil {
		http.Error(w, "project not found", http.StatusNotFound)
		return
	}
	sid, err := uuid.Parse(chi.URLParam(r, "sid"))
	if err != nil {
		http.Error(w, "invalid ID", http.StatusBadRequest)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	if _, err := h.store.UpdateSkill(r.Context(), store.UpdateSkillParams{
		ID:   sid,
		Name: r.FormValue("name"),
		Body: r.FormValue("body"),
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/projects/"+project.ID.String(), http.StatusSeeOther)
}

// ProjectSkillDelete deletes a project skill.
// DELETE /projects/{id}/skills/{sid}
func (h *Handlers) ProjectSkillDelete(w http.ResponseWriter, r *http.Request) {
	sid, err := uuid.Parse(chi.URLParam(r, "sid"))
	if err != nil {
		http.Error(w, "invalid ID", http.StatusBadRequest)
		return
	}
	if err := h.store.DeleteSkill(r.Context(), sid); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
