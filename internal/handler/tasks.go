package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/angeleon/starsbeyond/internal/model"
	"github.com/angeleon/starsbeyond/internal/store"
)

// TaskCreate handles form submission to create a task.
// POST /projects/{id}/tasks
func (h *Handlers) TaskCreate(w http.ResponseWriter, r *http.Request) {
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

	var breakdownID *uuid.UUID
	if s := r.FormValue("breakdown_id"); s != "" {
		if bid, err := uuid.Parse(s); err == nil {
			breakdownID = &bid
		}
	}

	task, err := h.store.CreateTask(r.Context(), store.CreateTaskParams{
		ProjectID:   projectID,
		BreakdownID: breakdownID,
		Title:       r.FormValue("title"),
		Description: r.FormValue("description"),
		Verify:      r.FormValue("verify"),
		Acceptance:  r.FormValue("acceptance"),
		Priority:    priority,
	})
	if err != nil {
		http.Error(w, "failed to create task: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if isHTMX(r) {
		// For new tasks we have no breakdown title cache; fetch it if set.
		bdTitles := map[string]string{}
		if task.BreakdownID != nil {
			if bd, err := h.store.GetBreakdown(r.Context(), *task.BreakdownID); err == nil && bd != nil {
				bdTitles[bd.ID.String()] = bd.Title
			}
		}
		h.templates.ExecuteTemplate(w, "partials/task_row.html", map[string]any{
			"Task":            task,
			"BreakdownTitles": bdTitles,
		})
		return
	}
	http.Redirect(w, r, "/projects/"+projectID.String(), http.StatusSeeOther)
}

// TaskEditForm renders the edit form for a task.
// GET /tasks/{id}/edit
func (h *Handlers) TaskEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid task ID", http.StatusBadRequest)
		return
	}

	task, err := h.store.GetTask(r.Context(), id)
	if err != nil || task == nil {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}

	breakdowns, err := h.store.ListBreakdowns(r.Context(), task.ProjectID)
	if err != nil {
		http.Error(w, "failed to list breakdowns: "+err.Error(), http.StatusInternalServerError)
		return
	}

	h.templates.ExecuteTemplate(w, "task_edit.html", map[string]any{
		"Title":      "Edit Task",
		"Task":       task,
		"Breakdowns": breakdowns,
	})
}

// TaskUpdate handles form submission to update a task.
// POST /tasks/{id}/edit
func (h *Handlers) TaskUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid task ID", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	task, err := h.store.GetTask(r.Context(), id)
	if err != nil || task == nil {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}

	priority := model.Priority(r.FormValue("priority"))
	if priority == "" {
		priority = task.Priority
	}

	var breakdownID *uuid.UUID
	if s := r.FormValue("breakdown_id"); s != "" {
		if bid, err := uuid.Parse(s); err == nil {
			breakdownID = &bid
		}
	}

	if _, err := h.store.UpdateTask(r.Context(), store.UpdateTaskParams{
		ID:          id,
		BreakdownID: breakdownID,
		Title:       r.FormValue("title"),
		Description: r.FormValue("description"),
		Verify:      r.FormValue("verify"),
		Acceptance:  r.FormValue("acceptance"),
		Priority:    priority,
		Status:      task.Status,
	}); err != nil {
		http.Error(w, "failed to update task: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/projects/"+task.ProjectID.String(), http.StatusSeeOther)
}

// TaskDelete removes a task.
// DELETE /tasks/{id}
func (h *Handlers) TaskDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid task ID", http.StatusBadRequest)
		return
	}

	if err := h.store.DeleteTask(r.Context(), id); err != nil {
		http.Error(w, "failed to delete task: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
