package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/angeleon/starsbeyond/internal/model"
	"github.com/angeleon/starsbeyond/internal/store"
)

// StoryDetail renders a story with its granular tasks.
// GET /stories/{id}
func (h *Handlers) StoryDetail(w http.ResponseWriter, r *http.Request) {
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

	tasks, err := h.store.ListTasks(r.Context(), store.TaskFilter{StoryID: &id})
	if err != nil {
		http.Error(w, "failed to list tasks: "+err.Error(), http.StatusInternalServerError)
		return
	}

	featureTitle := ""
	if story.FeatureID != nil {
		if ft, err := h.store.GetFeature(r.Context(), *story.FeatureID); err == nil && ft != nil {
			featureTitle = ft.Title
		}
	}

	h.templates.ExecuteTemplate(w, "story_detail.html", map[string]any{
		"Title":        story.Title,
		"Story":        story,
		"FeatureTitle": featureTitle,
		"Tasks":        tasks,
	})
}

// TaskCreate handles form submission to create a task within a story.
// POST /stories/{id}/tasks
func (h *Handlers) TaskCreate(w http.ResponseWriter, r *http.Request) {
	storyID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid story ID", http.StatusBadRequest)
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

	task, err := h.store.CreateTask(r.Context(), store.CreateTaskParams{
		StoryID:     storyID,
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
		h.templates.ExecuteTemplate(w, "partials/task_row.html", task)
		return
	}
	http.Redirect(w, r, "/stories/"+storyID.String(), http.StatusSeeOther)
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

	h.templates.ExecuteTemplate(w, "task_edit.html", map[string]any{
		"Title": "Edit Task",
		"Task":  task,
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

	if _, err := h.store.UpdateTask(r.Context(), store.UpdateTaskParams{
		ID:          id,
		Title:       r.FormValue("title"),
		Description: r.FormValue("description"),
		Verify:      r.FormValue("verify"),
		Acceptance:  r.FormValue("acceptance"),
		Priority:    priority,
		Status:      task.Status,
		Position:    task.Position,
	}); err != nil {
		http.Error(w, "failed to update task: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/stories/"+task.StoryID.String(), http.StatusSeeOther)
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
