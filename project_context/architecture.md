# starsbeyond — Architecture

## Language and module

- **Language:** Go 1.22+
- **Module:** `github.com/angeleon/starsbeyond`
- **Build:** `go build ./...` — this is also the verify command for most tasks

## Directory layout

```
cmd/starsbeyond/main.go          Entry point: connects DB, loads templates, starts HTTP server
internal/
  handler/
    handler.go                   Handlers struct, New(), respondJSON(), respondError(), isHTMX(), resolveProject()
    projects.go                  Browser handlers for projects (ProjectList, ProjectDetail, etc.)
    breakdowns.go                Browser handlers for breakdowns
    tasks.go                     Browser handlers for tasks (TaskCreate, TaskEditForm, TaskUpdate, TaskDelete)
    agent.go                     JSON API handlers for the agent (AgentNextTask, AgentClaimTask, etc.)
  store/
    store.go                     Store interface + all param/filter types
    postgres.go                  `type Postgres struct { pool *pgxpool.Pool }` — implements Store
    project.go                   PostgreSQL implementation of project methods
    breakdown.go                 PostgreSQL implementation of breakdown methods
    task.go                      PostgreSQL implementation of task methods
  model/
    model.go                     Plain Go structs: Project, Breakdown, Task, ProjectWithCounts + enums
  migrate/
    migrate.go                   Runs *.sql files in migrations/ that haven't been applied yet
migrations/
  001_initial.sql                Creates tables: projects, breakdowns, tasks + ENUMs
  002_project_key.sql            Adds key TEXT UNIQUE to projects
web/templates/
  base.html                      Defines {{define "head"}} and {{define "foot"}} — include in every page
  index.html                     Project dashboard ({{define "index.html"}})
  project.html                   Project detail ({{define "project.html"}})
  project_new.html               New project form ({{define "project_new.html"}})
  task_edit.html                 Task edit form ({{define "task_edit.html"}})
  partials/
    breakdown_row.html           Single breakdown <li> for HTMX swap
    task_row.html                Single task <tr> for HTMX swap — receives {Task, BreakdownTitles}
```

## HTTP router (chi v5)

Routes are registered in `cmd/starsbeyond/main.go` in `buildRouter()`.

Browser routes use `html/template` responses. API routes return JSON.

```
GET  /                           ProjectList
GET  /projects/new               ProjectNewForm
POST /projects                   ProjectCreate
GET  /projects/{id}              ProjectDetail        ← {id} can be UUID or text key
POST /projects/{id}/status       ProjectUpdateStatus
POST /projects/{id}/breakdowns   BreakdownCreate
POST /projects/{id}/tasks        TaskCreate
GET  /tasks/{id}/edit            TaskEditForm
POST /tasks/{id}/edit            TaskUpdate
DELETE /tasks/{id}               TaskDelete
DELETE /breakdowns/{id}          BreakdownDelete
POST /breakdowns/{id}/status     BreakdownUpdateStatus

GET  /api/projects/{id}          AgentGetProject
GET  /api/tasks/next             AgentNextTask
POST /api/tasks/{id}/claim       AgentClaimTask
POST /api/tasks/{id}/progress    AgentProgressTask
POST /api/tasks/{id}/done        AgentDoneTask
POST /api/tasks/{id}/fail        AgentFailTask
POST /api/projects/{id}/tasks    AgentCreateTask
```

## Key types

```go
// model/model.go
type Project struct {
    ID uuid.UUID; Key *string; Name string; Description string
    RepoPath string; Languages []string; Status ProjectStatus
    CreatedAt time.Time; UpdatedAt time.Time
}
type Breakdown struct {
    ID uuid.UUID; ProjectID uuid.UUID; Title string; Description string
    Position int; Status BreakdownStatus; CreatedAt time.Time; UpdatedAt time.Time
}
type Task struct {
    ID uuid.UUID; ProjectID uuid.UUID; BreakdownID *uuid.UUID
    Title string; Description string; Verify string; Acceptance string
    Status TaskStatus; Priority Priority
    ClaimedBy *string; ClaimedAt *time.Time; Result *string
    CreatedAt time.Time; UpdatedAt time.Time
}
```

```go
// store/store.go — the interface your handlers call
type Store interface {
    ListProjects(ctx) ([]ProjectWithCounts, error)
    GetProject(ctx, id uuid.UUID) (*Project, error)
    GetProjectByKey(ctx, key string) (*Project, error)
    CreateProject(ctx, CreateProjectParams) (*Project, error)
    UpdateProject(ctx, UpdateProjectParams) (*Project, error)
    DeleteProject(ctx, id uuid.UUID) error

    ListBreakdowns(ctx, projectID uuid.UUID) ([]Breakdown, error)
    GetBreakdown(ctx, id uuid.UUID) (*Breakdown, error)
    CreateBreakdown(ctx, CreateBreakdownParams) (*Breakdown, error)
    UpdateBreakdown(ctx, UpdateBreakdownParams) (*Breakdown, error)
    DeleteBreakdown(ctx, id uuid.UUID) error

    ListTasks(ctx, TaskFilter) ([]Task, error)
    GetTask(ctx, id uuid.UUID) (*Task, error)
    CreateTask(ctx, CreateTaskParams) (*Task, error)
    UpdateTask(ctx, UpdateTaskParams) (*Task, error)
    DeleteTask(ctx, id uuid.UUID) error

    NextClaimableTask(ctx, ClaimFilter) (*Task, error)
    ClaimTask(ctx, id uuid.UUID, agentID string) (*Task, error)
    ProgressTask(ctx, id uuid.UUID, note string) (*Task, error)
    CompleteTask(ctx, id uuid.UUID, result string) (*Task, error)
    FailTask(ctx, id uuid.UUID, errMsg string) (*Task, error)
}
```

## Dependencies

```
github.com/go-chi/chi/v5        HTTP router — chi.URLParam(r, "id") for URL params
github.com/google/uuid          UUID type — uuid.Parse(str), uuid.UUID
github.com/jackc/pgx/v5         PostgreSQL driver — pgx.ErrNoRows for not-found
```

## Templates

All page templates must use this structure:

```html
{{define "page_name.html"}}
{{template "head" .}}
... page content ...
{{template "foot" .}}
{{end}}
```

Pass `"Title"` in the data map to set the page `<title>`. The `map` template func is available:
```
{{template "head" (map "Title" "My Page")}}
```

The `percent` template func computes integer percentage: `{{percent .DoneTasks .TotalTasks}}`.
