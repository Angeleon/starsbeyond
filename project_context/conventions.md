# starsbeyond — Conventions

## Handler conventions

Every handler has signature `func (h *Handlers) XxxYyy(w http.ResponseWriter, r *http.Request)`.

`h.store` is the database. `h.templates` renders HTML. Both are set up in `handler.go`.

**Parse a UUID from the URL:**
```go
id, err := uuid.Parse(chi.URLParam(r, "id"))
if err != nil {
    http.Error(w, "invalid ID", http.StatusBadRequest)
    return
}
```

**Resolve project by UUID or text key** (use this for any {id} that is a project):
```go
project, err := resolveProject(r.Context(), h.store, chi.URLParam(r, "id"))
if err != nil || project == nil {
    http.Error(w, "project not found", http.StatusNotFound)
    return
}
```

**Parse a form:**
```go
if err := r.ParseForm(); err != nil {
    http.Error(w, "failed to parse form: "+err.Error(), http.StatusBadRequest)
    return
}
name := r.FormValue("name")
```

**Render a template:**
```go
h.templates.ExecuteTemplate(w, "page_name.html", map[string]any{
    "Title":   "Page Title",
    "Project": project,
})
```

**Redirect:**
```go
http.Redirect(w, r, "/projects/"+project.ID.String(), http.StatusSeeOther)
```

**Return JSON (API handlers):**
```go
respondJSON(w, http.StatusOK, task)
respondError(w, http.StatusNotFound, "task not found")
```

**HTMX check:**
```go
if isHTMX(r) {
    h.templates.ExecuteTemplate(w, "partials/something.html", data)
    return
}
http.Redirect(w, r, "/somewhere", http.StatusSeeOther)
```

## Store conventions

Every store method is on `*Postgres` and takes `context.Context` as first arg:

```go
func (p *Postgres) GetSomething(ctx context.Context, id uuid.UUID) (*model.Something, error) {
    var s model.Something
    err := p.pool.QueryRow(ctx, `SELECT ... FROM ... WHERE id = $1`, id).Scan(&s.ID, ...)
    if errors.Is(err, pgx.ErrNoRows) {
        return nil, nil   // not found → return nil, nil (not an error)
    }
    if err != nil {
        return nil, fmt.Errorf("store.GetSomething: %w", err)
    }
    return &s, nil
}
```

Use `$1`, `$2`, ... for parameters. Never interpolate values into SQL strings.

## Imports needed for handlers

```go
import (
    "net/http"

    "github.com/go-chi/chi/v5"
    "github.com/google/uuid"

    "github.com/angeleon/starsbeyond/internal/model"
    "github.com/angeleon/starsbeyond/internal/store"
)
```

## Registering a new route

Open `cmd/starsbeyond/main.go`. Find `buildRouter()`. Add the route in the correct section:

```go
// Browser routes
r.Get("/things/{id}", h.ThingDetail)
r.Post("/things/{id}/edit", h.ThingUpdate)
r.Delete("/things/{id}", h.ThingDelete)
```

## Adding a migration

Create `migrations/003_description.sql`. The migrate package applies it automatically on next startup. Use `IF NOT EXISTS` / `IF EXISTS` for safety:

```sql
ALTER TABLE projects ADD COLUMN IF NOT EXISTS new_field TEXT;
```
