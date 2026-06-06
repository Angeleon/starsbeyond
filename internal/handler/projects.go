package handler

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/angeleon/starsbeyond/internal/model"
	"github.com/angeleon/starsbeyond/internal/store"
)

// ProjectList renders the dashboard with all projects and their task counts.
// GET /
func (h *Handlers) ProjectList(w http.ResponseWriter, r *http.Request) {
	projects, err := h.store.ListProjects(r.Context())
	if err != nil {
		http.Error(w, "failed to list projects: "+err.Error(), http.StatusInternalServerError)
		return
	}
	h.templates.ExecuteTemplate(w, "index.html", map[string]any{"Projects": projects})
}

// ProjectDetail renders a single project with its breakdowns and tasks.
// GET /projects/{id}
func (h *Handlers) ProjectDetail(w http.ResponseWriter, r *http.Request) {
	project, err := resolveProject(r.Context(), h.store, chi.URLParam(r, "id"))
	if err != nil || project == nil {
		http.Error(w, "project not found", http.StatusNotFound)
		return
	}

	breakdowns, err := h.store.ListBreakdowns(r.Context(), project.ID)
	if err != nil {
		http.Error(w, "failed to list breakdowns: "+err.Error(), http.StatusInternalServerError)
		return
	}

	tasks, err := h.store.ListTasks(r.Context(), store.TaskFilter{ProjectID: &project.ID})
	if err != nil {
		http.Error(w, "failed to list tasks: "+err.Error(), http.StatusInternalServerError)
		return
	}

	bdTitles := make(map[string]string, len(breakdowns))
	for _, bd := range breakdowns {
		bdTitles[bd.ID.String()] = bd.Title
	}

	contextFiles, err := h.store.ListContextFiles(r.Context(), &project.ID)
	if err != nil {
		http.Error(w, "failed to list context files: "+err.Error(), http.StatusInternalServerError)
		return
	}

	skills, err := h.store.ListSkills(r.Context(), &project.ID)
	if err != nil {
		http.Error(w, "failed to list skills: "+err.Error(), http.StatusInternalServerError)
		return
	}

	h.templates.ExecuteTemplate(w, "project.html", map[string]any{
		"Title":           project.Name,
		"Project":         project,
		"Breakdowns":      breakdowns,
		"Tasks":           tasks,
		"BreakdownTitles": bdTitles,
		"ContextFiles":    contextFiles,
		"Skills":          skills,
	})
}

// ProjectNewForm renders the create-project form.
// GET /projects/new
func (h *Handlers) ProjectNewForm(w http.ResponseWriter, r *http.Request) {
	h.templates.ExecuteTemplate(w, "project_new.html", map[string]any{"Title": "New Project"})
}

// ProjectCreate handles form submission to create a project.
// POST /projects
func (h *Handlers) ProjectCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	var languages []string
	for _, lang := range strings.Split(r.FormValue("languages"), ",") {
		if t := strings.TrimSpace(lang); t != "" {
			languages = append(languages, t)
		}
	}

	project, err := h.store.CreateProject(r.Context(), store.CreateProjectParams{
		Key:         r.FormValue("key"),
		Name:        r.FormValue("name"),
		Description: r.FormValue("description"),
		RepoPath:    r.FormValue("repo_path"),
		Languages:   languages,
	})
	if err != nil {
		http.Error(w, "failed to create project: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/projects/"+project.ID.String(), http.StatusSeeOther)
}

// ProjectUpdateStatus handles project status changes from the UI.
// POST /projects/{id}/status
func (h *Handlers) ProjectUpdateStatus(w http.ResponseWriter, r *http.Request) {
	project, err := resolveProject(r.Context(), h.store, chi.URLParam(r, "id"))
	if err != nil || project == nil {
		http.Error(w, "project not found", http.StatusNotFound)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	var key string
	if project.Key != nil {
		key = *project.Key
	}

	_, err = h.store.UpdateProject(r.Context(), store.UpdateProjectParams{
		ID:          project.ID,
		Key:         key,
		Name:        project.Name,
		Description: project.Description,
		RepoPath:    project.RepoPath,
		Languages:   project.Languages,
		Status:      model.ProjectStatus(r.FormValue("status")),
	})
	if err != nil {
		http.Error(w, "failed to update project: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/projects/"+project.ID.String(), http.StatusSeeOther)
}

// projectIDFromParam resolves a chi URL param to a uuid.UUID, supporting both
// UUID strings and text keys.
func (h *Handlers) projectIDFromParam(r *http.Request, param string) (uuid.UUID, error) {
	project, err := resolveProject(r.Context(), h.store, chi.URLParam(r, param))
	if err != nil {
		return uuid.UUID{}, err
	}
	if project == nil {
		return uuid.UUID{}, nil
	}
	return project.ID, nil
}
