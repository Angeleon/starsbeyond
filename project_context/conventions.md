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

Every store method is on `*Mongo` and takes `context.Context` as first arg.

Not-found is returned as `nil, nil` (not an error):

```go
func (m *Mongo) GetSomething(ctx context.Context, id uuid.UUID) (*model.Something, error) {
    var doc somethingDoc
    err := m.col("somethings").FindOne(ctx, bson.D{{Key: "_id", Value: id.String()}}).Decode(&doc)
    if errors.Is(err, mongo.ErrNoDocuments) {
        return nil, nil
    }
    if err != nil {
        return nil, fmt.Errorf("store.GetSomething: %w", err)
    }
    return doc.toModel(), nil
}
```

All IDs are stored as UUID strings in the `_id` field. Use `bson.D` for filters (not `bson.M`) for consistent field ordering.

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

## Schema changes

There are no SQL migrations. The MongoDB store creates indexes on startup via `NewMongo()`. To add a new index, add it to `ensureIndexes()` in `internal/store/mongodb.go`.
