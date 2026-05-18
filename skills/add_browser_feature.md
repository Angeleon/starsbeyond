# Skill: Add a browser-facing feature (handler + route + template)

Use this when a task asks you to add a new page or form to the web UI.

## Step 1 — Read the existing handler file you will add to

```
read_file("internal/handler/tasks.go")   # or projects.go, breakdowns.go
```

Match the exact style: imports, error handling, redirect patterns.

## Step 2 — Write the handler method

Add to the appropriate `internal/handler/*.go` file. Example — an edit form + submit handler:

```go
// ThingEditForm renders the edit form.
// GET /things/{id}/edit
func (h *Handlers) ThingEditForm(w http.ResponseWriter, r *http.Request) {
    id, err := uuid.Parse(chi.URLParam(r, "id"))
    if err != nil {
        http.Error(w, "invalid ID", http.StatusBadRequest)
        return
    }
    thing, err := h.store.GetThing(r.Context(), id)
    if err != nil || thing == nil {
        http.Error(w, "not found", http.StatusNotFound)
        return
    }
    h.templates.ExecuteTemplate(w, "thing_edit.html", map[string]any{
        "Title": "Edit Thing",
        "Thing": thing,
    })
}

// ThingUpdate handles the edit form submission.
// POST /things/{id}/edit
func (h *Handlers) ThingUpdate(w http.ResponseWriter, r *http.Request) {
    id, err := uuid.Parse(chi.URLParam(r, "id"))
    if err != nil {
        http.Error(w, "invalid ID", http.StatusBadRequest)
        return
    }
    if err := r.ParseForm(); err != nil {
        http.Error(w, "bad form", http.StatusBadRequest)
        return
    }
    if _, err := h.store.UpdateThing(r.Context(), store.UpdateThingParams{
        ID:    id,
        Title: r.FormValue("title"),
    }); err != nil {
        http.Error(w, "update failed: "+err.Error(), http.StatusInternalServerError)
        return
    }
    http.Redirect(w, r, "/things/"+id.String(), http.StatusSeeOther)
}
```

## Step 3 — Register routes in main.go

```
read_file("cmd/starsbeyond/main.go")
```

Add inside `buildRouter()`:
```go
r.Get("/things/{id}/edit", h.ThingEditForm)
r.Post("/things/{id}/edit", h.ThingUpdate)
```

## Step 4 — Write the template

Create `web/templates/thing_edit.html`:

```html
{{define "thing_edit.html"}}
{{template "head" .}}

<div class="max-w-lg">
  <h1 class="text-2xl font-bold mb-6">Edit Thing</h1>
  <form method="POST" action="/things/{{.Thing.ID}}/edit"
        class="bg-white rounded-lg shadow p-6 space-y-4">
    <div>
      <label class="block text-sm font-medium mb-1">Title</label>
      <input type="text" name="title" value="{{.Thing.Title}}" required
        class="w-full border rounded px-3 py-2 focus:outline-none focus:ring-2 focus:ring-blue-400">
    </div>
    <div class="flex gap-3">
      <button type="submit"
        class="bg-blue-600 text-white px-5 py-2 rounded hover:bg-blue-700">Save</button>
      <a href="javascript:history.back()"
        class="px-5 py-2 rounded border hover:bg-gray-50">Cancel</a>
    </div>
  </form>
</div>

{{template "foot" .}}
{{end}}
```

## Step 5 — Verify

```
run_command("go build ./...")
```

Exit 0 = success.
