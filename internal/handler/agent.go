package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/angeleon/starsbeyond/internal/model"
	"github.com/angeleon/starsbeyond/internal/store"
)

// AgentGetProject returns a project as JSON.
// GET /api/projects/{id}
func (h *Handlers) AgentGetProject(w http.ResponseWriter, r *http.Request) {
	project, err := resolveProject(r.Context(), h.store, chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if project == nil {
		respondError(w, http.StatusNotFound, "project not found")
		return
	}
	respondJSON(w, http.StatusOK, project)
}

// AgentNextTask returns the highest-priority unclaimed task as JSON.
// GET /api/tasks/next?project={id|key}&language={lang}
func (h *Handlers) AgentNextTask(w http.ResponseWriter, r *http.Request) {
	f := store.ClaimFilter{}

	if s := r.URL.Query().Get("project"); s != "" {
		proj, err := resolveProject(r.Context(), h.store, s)
		if err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if proj != nil {
			f.ProjectID = &proj.ID
		}
	}
	if lang := r.URL.Query().Get("language"); lang != "" {
		f.Language = &lang
	}

	task, err := h.store.NextClaimableTask(r.Context(), f)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if task == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	respondJSON(w, http.StatusOK, task)
}

// AgentClaimTask atomically claims a task for an agent.
// POST /api/tasks/{id}/claim   body: {"agent":"junior-dev"}
func (h *Handlers) AgentClaimTask(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid task ID")
		return
	}

	var body struct {
		Agent string `json:"agent"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	task, err := h.store.ClaimTask(r.Context(), id, body.Agent)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if task == nil {
		respondError(w, http.StatusConflict, "task already claimed")
		return
	}
	respondJSON(w, http.StatusOK, task)
}

// AgentProgressTask appends a progress note to a task's result field.
// POST /api/tasks/{id}/progress   body: {"note":"..."}
func (h *Handlers) AgentProgressTask(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid task ID")
		return
	}

	var body struct {
		Note string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	task, err := h.store.ProgressTask(r.Context(), id, body.Note)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, task)
}

// AgentDoneTask marks a task as done with a result.
// POST /api/tasks/{id}/done   body: {"result":"..."}
func (h *Handlers) AgentDoneTask(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid task ID")
		return
	}

	var body struct {
		Result string `json:"result"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if _, err := h.store.CompleteTask(r.Context(), id, body.Result); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusOK)
}

// AgentFailTask marks a task as failed with an error message.
// POST /api/tasks/{id}/fail   body: {"error":"..."}
func (h *Handlers) AgentFailTask(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid task ID")
		return
	}

	var body struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if _, err := h.store.FailTask(r.Context(), id, body.Error); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusOK)
}

// AgentCreateTask lets the senior agent add a new task to a project.
// POST /api/projects/{id}/tasks
func (h *Handlers) AgentCreateTask(w http.ResponseWriter, r *http.Request) {
	proj, err := resolveProject(r.Context(), h.store, chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if proj == nil {
		respondError(w, http.StatusNotFound, "project not found")
		return
	}
	projectID := proj.ID

	var body struct {
		BreakdownID *string `json:"breakdown_id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Verify      string  `json:"verify"`
		Acceptance  string  `json:"acceptance"`
		Priority    string  `json:"priority"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	priority := model.Priority(body.Priority)
	if priority == "" {
		priority = model.PriorityMedium
	}

	var breakdownID *uuid.UUID
	if body.BreakdownID != nil && *body.BreakdownID != "" {
		if bid, err := uuid.Parse(*body.BreakdownID); err == nil {
			breakdownID = &bid
		}
	}

	task, err := h.store.CreateTask(r.Context(), store.CreateTaskParams{
		ProjectID:   projectID,
		BreakdownID: breakdownID,
		Title:       body.Title,
		Description: body.Description,
		Verify:      body.Verify,
		Acceptance:  body.Acceptance,
		Priority:    priority,
	})
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, task)
}
