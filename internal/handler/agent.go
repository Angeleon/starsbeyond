package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/angeleon/starsbeyond/internal/agentsmd"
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

// AgentClaimTask atomically claims a task for an agent. The parent story
// moves to in_progress. The response carries the context the session has not
// seen yet — full on the first claim, deltas afterwards.
// POST /api/tasks/{id}/claim   body: {"agent":"junior-dev","session":"conv-42"}
func (h *Handlers) AgentClaimTask(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid task ID")
		return
	}

	var body struct {
		Agent   string `json:"agent"`
		Session string `json:"session"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if body.Session == "" {
		body.Session = body.Agent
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

	resp := map[string]any{"task": task}
	// The claim already happened — context delivery is best effort.
	delta, derr := h.store.DeliverTaskContext(r.Context(), body.Session, body.Agent, task)
	if derr != nil {
		resp["context_error"] = derr.Error()
	} else {
		workflow := ""
		if delta.FullProject {
			workflow = agentsmd.WorkflowHTTP(delta.Overview)
		}
		resp["context"] = map[string]any{
			"full_project_context": delta.FullProject,
			"markdown":             agentsmd.BuildDelta(delta, workflow),
		}
	}
	respondJSON(w, http.StatusOK, resp)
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

// AgentDoneTask marks a task as done with a result. When the last open task
// of a story completes, the story is marked done automatically.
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

// AgentFailTask marks a task as failed with an error message. The parent
// story is not auto-failed; a planner resolves it.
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

// AgentGetContext returns everything an agent needs to start working on a project.
// GET /api/projects/{id}/context
func (h *Handlers) AgentGetContext(w http.ResponseWriter, r *http.Request) {
	project, err := resolveProject(r.Context(), h.store, chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if project == nil {
		respondError(w, http.StatusNotFound, "project not found")
		return
	}

	globalContext, err := h.store.ListContextFiles(r.Context(), nil)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	projectContext, err := h.store.ListContextFiles(r.Context(), &project.ID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	globalSkills, err := h.store.ListSkills(r.Context(), nil)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	projectSkills, err := h.store.ListSkills(r.Context(), &project.ID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if session := r.URL.Query().Get("session"); session != "" {
		agent := r.URL.Query().Get("agent")
		if err := h.store.RecordProjectContextDelivery(r.Context(), session, agent, project.ID); err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	type section struct {
		ContextFiles []model.ContextFile `json:"context_files"`
		Skills       []model.Skill       `json:"skills"`
	}
	respondJSON(w, http.StatusOK, map[string]any{
		"project": project,
		"global": section{
			ContextFiles: globalContext,
			Skills:       globalSkills,
		},
		"project_specific": section{
			ContextFiles: projectContext,
			Skills:       projectSkills,
		},
		"agents_md": agentsmd.BuildFull(project, globalContext, projectContext, globalSkills, projectSkills, agentsmd.WorkflowHTTP(project)),
	})
}

// AgentCreateTask lets an agent add a granular task to a story.
// POST /api/stories/{id}/tasks
func (h *Handlers) AgentCreateTask(w http.ResponseWriter, r *http.Request) {
	storyID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid story ID")
		return
	}

	var body struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Verify      string `json:"verify"`
		Acceptance  string `json:"acceptance"`
		Priority    string `json:"priority"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	priority := model.Priority(body.Priority)
	if priority == "" {
		priority = model.PriorityMedium
	}

	task, err := h.store.CreateTask(r.Context(), store.CreateTaskParams{
		StoryID:     storyID,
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
