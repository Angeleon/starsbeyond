package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"html/template"

	"github.com/google/uuid"

	"github.com/angeleon/starsbeyond/internal/model"
	"github.com/angeleon/starsbeyond/internal/store"
)

// Handlers groups all HTTP handlers and shared dependencies.
type Handlers struct {
	store     store.Store
	templates *template.Template
}

func New(s store.Store, tmpl *template.Template) *Handlers {
	return &Handlers{store: s, templates: tmpl}
}

// respondJSON writes v as JSON with the given status code.
func respondJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// respondError writes a JSON error body.
func respondError(w http.ResponseWriter, status int, msg string) {
	respondJSON(w, status, map[string]string{"error": msg})
}

// isHTMX returns true when the request comes from HTMX.
func isHTMX(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

// resolveProject looks up a project by UUID or text key.
// It returns nil, nil when the project doesn't exist.
func resolveProject(ctx context.Context, s store.Store, param string) (*model.Project, error) {
	if id, err := uuid.Parse(param); err == nil {
		return s.GetProject(ctx, id)
	}
	return s.GetProjectByKey(ctx, param)
}
