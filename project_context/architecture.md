# starsbeyond — Architecture

## Language and module

- **Language:** Go 1.22+
- **Module:** `github.com/angeleon/starsbeyond`
- **Build:** `go build ./...` — this is also the verify command for most tasks

## Work-item hierarchy

Project → **Feature** → **Story** → **Task**. Features group stories; stories carry verify/acceptance criteria; tasks are the granular units agents claim and execute. Story status rolls up from tasks (claim → in_progress, last task done → done); `UpdateStory` is the manual override.

Claim responses carry **session-scoped context**: `DeliverTaskContext` diffs the project+global context files/skills (and the parent story) against what the session has already been sent (`context_deliveries` ledger, sha256 content hashes) and returns only the delta; `internal/agentsmd` renders it as markdown. `RecordProjectContextDelivery` marks a full explicit fetch as seen.

## Directory layout

```
cmd/starsbeyond/main.go          Entry point: connects MongoDB, loads templates, starts HTTP server
cmd/mcp-agent/main.go            MCP stdio server for agents (claim/progress/complete tasks)
cmd/mcp-planner/main.go          MCP stdio server for planners (create projects/features/stories/tasks)
cmd/migrate-hierarchy/main.go    One-shot hierarchy migrations (marker-guarded, idempotent)
internal/
  handler/
    handler.go                   Handlers struct, New(), respondJSON(), respondError(), isHTMX(), resolveProject()
    projects.go                  Browser handlers for projects (ProjectList, ProjectDetail, etc.)
    features.go                  Browser handlers for features
    stories.go                   Browser handlers for stories (StoryCreate, StoryEditForm, StoryUpdate, StoryDelete)
    tasks.go                     Browser handlers for tasks + story detail page
    agent.go                     JSON API handlers for the agent (AgentNextTask, AgentClaimTask, etc.)
  store/
    store.go                     Store interface + all param/filter types
    mongodb.go                   MongoDB implementation of Store (Mongo struct)
  model/
    model.go                     Plain Go structs: Project, Feature, Story, Task, ProjectWithCounts + enums
  agentsmd/
    agentsmd.go                  Shared AGENTS.md/context-delta markdown builder (BuildFull, BuildDelta)
  mcp/
    server.go                    Newline-delimited JSON-RPC 2.0 MCP stdio server
web/templates/
  base.html                      Defines {{define "head"}} and {{define "foot"}} — include in every page
  index.html                     Project dashboard ({{define "index.html"}})
  project.html                   Project detail ({{define "project.html"}})
  project_new.html               New project form ({{define "project_new.html"}})
  story_detail.html              Story page with its task table ({{define "story_detail.html"}})
  story_edit.html                Story edit form ({{define "story_edit.html"}})
  task_edit.html                 Task edit form ({{define "task_edit.html"}})
  partials/
    feature_row.html             Single feature <li> for HTMX swap
    story_row.html               Single story <tr> for HTMX swap — receives {Story, FeatureTitles}
    task_row.html                Single task <tr> for HTMX swap — receives a Task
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
POST /projects/{id}/features     FeatureCreate
POST /projects/{id}/stories      StoryCreate
DELETE /features/{id}            FeatureDelete
POST /features/{id}/status       FeatureUpdateStatus
GET  /stories/{id}               StoryDetail          ← story page with task table
GET  /stories/{id}/edit          StoryEditForm
POST /stories/{id}/edit          StoryUpdate
DELETE /stories/{id}             StoryDelete          ← cascades to the story's tasks
POST /stories/{id}/tasks         TaskCreate
GET  /tasks/{id}/edit            TaskEditForm
POST /tasks/{id}/edit            TaskUpdate
DELETE /tasks/{id}               TaskDelete

GET  /api/projects/{id}          AgentGetProject
GET  /api/tasks/next             AgentNextTask
POST /api/tasks/{id}/claim       AgentClaimTask       ← body {agent, session}; returns {task, context}; story → in_progress
POST /api/tasks/{id}/progress    AgentProgressTask
POST /api/tasks/{id}/done        AgentDoneTask        ← last open task done → story done
POST /api/tasks/{id}/fail        AgentFailTask
POST /api/stories/{id}/tasks     AgentCreateTask
GET  /api/projects/{id}/context  AgentGetContext      ← ?session=&agent= records the delivery
```

## Key types

```go
// model/model.go
type Project struct {
    ID uuid.UUID; Key *string; Name string; Description string
    RepoPath string; Languages []string; Status ProjectStatus
    CreatedAt time.Time; UpdatedAt time.Time
}
type Feature struct {
    ID uuid.UUID; ProjectID uuid.UUID; Title string; Description string
    Position int; Status FeatureStatus; CreatedAt time.Time; UpdatedAt time.Time
}
type Story struct {
    ID uuid.UUID; ProjectID uuid.UUID; FeatureID *uuid.UUID
    Title string; Description string; Verify string; Acceptance string
    Status StoryStatus; Priority Priority
    ClaimedBy *string; ClaimedAt *time.Time; Result *string
    CreatedAt time.Time; UpdatedAt time.Time
}
type Task struct {
    ID uuid.UUID; ProjectID uuid.UUID // denormalized from parent story
    StoryID uuid.UUID
    Title string; Description string; Verify string; Acceptance string
    Status TaskStatus; Priority Priority; Position int
    ClaimedBy *string; ClaimedAt *time.Time; Result *string
    CreatedAt time.Time; UpdatedAt time.Time
}
```

```go
// store/store.go — the interface your handlers call
type Store interface {
    ListProjects(ctx) ([]ProjectWithCounts, error)   // story counts
    GetProject(ctx, id uuid.UUID) (*Project, error)
    GetProjectByKey(ctx, key string) (*Project, error)
    CreateProject(ctx, CreateProjectParams) (*Project, error)
    UpdateProject(ctx, UpdateProjectParams) (*Project, error)
    DeleteProject(ctx, id uuid.UUID) error

    ListFeatures(ctx, projectID uuid.UUID) ([]Feature, error)
    GetFeature(ctx, id uuid.UUID) (*Feature, error)
    CreateFeature(ctx, CreateFeatureParams) (*Feature, error)
    UpdateFeature(ctx, UpdateFeatureParams) (*Feature, error)
    DeleteFeature(ctx, id uuid.UUID) error

    ListStories(ctx, StoryFilter) ([]Story, error)
    GetStory(ctx, id uuid.UUID) (*Story, error)
    CreateStory(ctx, CreateStoryParams) (*Story, error)
    UpdateStory(ctx, UpdateStoryParams) (*Story, error)  // manual status override
    DeleteStory(ctx, id uuid.UUID) error                 // cascades to tasks

    ListTasks(ctx, TaskFilter) ([]Task, error)   // by position within a story, by priority across a project
    GetTask(ctx, id uuid.UUID) (*Task, error)
    CreateTask(ctx, CreateTaskParams) (*Task, error)  // validates parent story, derives project_id, auto-position
    UpdateTask(ctx, UpdateTaskParams) (*Task, error)
    DeleteTask(ctx, id uuid.UUID) error

    // Session-scoped context delivery
    DeliverTaskContext(ctx, session, agent string, task *Task) (*ContextDelta, error)
    RecordProjectContextDelivery(ctx, session, agent string, projectID uuid.UUID) error

    // Agent ops on tasks, with story rollup
    NextClaimableTask(ctx, ClaimFilter) (*Task, error)
    ClaimTask(ctx, id uuid.UUID, agentID string) (*Task, error)
    ProgressTask(ctx, id uuid.UUID, note string) (*Task, error)
    CompleteTask(ctx, id uuid.UUID, result string) (*Task, error)
    FailTask(ctx, id uuid.UUID, errMsg string) (*Task, error)
}
```

## Dependencies

```
github.com/go-chi/chi/v5              HTTP router
github.com/google/uuid                UUID type
go.mongodb.org/mongo-driver/v2        MongoDB driver (primary store)
```

## MongoDB collections

| Collection     | Key fields                                  |
|----------------|---------------------------------------------|
| projects       | _id (UUID string), key (unique sparse index) |
| features       | _id, project_id, position                   |
| stories        | _id, project_id, feature_id, status, priority |
| tasks          | _id, project_id, story_id, position, status, priority |
| context_files  | _id, project_id (absent = global)           |
| skills         | _id, project_id (absent = global)           |
| schema_migrations | _id = marker name (hierarchy_step_N), applied_at |
| context_deliveries | _id = session/kind/item_id, session, hash, delivered_at (TTL 30d GC) |

Archived (recoverable, safe to drop later): `breakdowns` (pre-rename features), `tasks_legacy` (pre-rename stories).

Priority sort uses an aggregation `$addFields` stage that maps critical→4, high→3, medium→2, low→1 for ordering.

## Required env vars

```
MONGODB_URI       MongoDB connection string, e.g. mongodb://127.0.0.1:27017
MONGODB_DATABASE  Database name, e.g. starsbeyond
PORT              HTTP port (default: 8080)
```

## Build targets

```bash
make run                # Start HTTP server (uses .env — Atlas prod; use .env.local values for dev)
make build              # Build bin/starsbeyond
make build-mcp          # Build bin/mcp-agent and bin/mcp-planner
make build-all          # Build everything
make migrate-hierarchy STEP=n   # Run hierarchy migration step n (1|2|4)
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

The `percent` template func computes integer percentage: `{{percent .DoneStories .TotalStories}}`.
