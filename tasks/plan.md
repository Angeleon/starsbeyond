# Starsbeyond hierarchy redesign: Project → Feature → Story → Task

## Context

Starsbeyond (`/var/home/angeleon/repo/starsbeyond`, Go + chi + MongoDB + HTMX) currently models work as Project → Breakdown → Task. This redesign renames Breakdown → **Feature** and Task → **Story**, and adds a new, more granular **Task** level nested under stories. Projects stay as-is. The redesign is dogfooded: the work is tracked in starsbeyond itself, seeded under the current model and carried forward by the migrations.

**Settled decisions** (confirmed with user):
- **New tasks are full documents** in their own `tasks` collection — same machinery as today's tasks (status, priority, verify/acceptance, claim fields, result log).
- **Agents claim tasks**, not stories. `next_task`/`claim_task` operate on the granular level.
- **Story status is stored, with automatic rollup**: claiming a task sets its parent story `in_progress`; completing a story's last open task sets it `done`. A failed task does *not* auto-fail the story — planner decides via `update_story` (which remains the manual override).
- **Zero-task stories are not claimable** — a planner must decompose them. The Phase 4 backfill creates one mirror task per non-terminal migrated story so no existing work is stranded.
- **Migrate Atlas prod in place**, but **batched**: local mongo migrates at each phase gate (dogfood data rides along); Atlas gets all steps (1+2+4) in one window at the end, with the final binaries, after a `mongodump`. Prod is touched exactly once.

**Verified environment facts**: `Makefile` does `include .env` → `make run` targets **Atlas prod** by default (`.env.local` is local dev). Both MCP servers in `~/.claude/settings.json` point at local `mongodb://127.0.0.1:27017`. The `starsbeyond-mongo` container is currently **stopped and published on 0.0.0.0:27017** — violates the post-ransomware rule; must be recreated bound to 127.0.0.1 before Phase 0.

## New Task model (D4)

```
Task: ID uuid, ProjectID uuid (denormalized), StoryID uuid, Title, Description,
      Verify, Acceptance, Status (todo/claimed/in_progress/done/failed),
      Priority, Position int, ClaimedBy *string, ClaimedAt *time.Time,
      Result *string, CreatedAt, UpdatedAt
```
Collection `tasks` (name freed in Phase 2); indexes `{status, project_id}` and `{story_id, position}`. `ProjectID` denormalized so `NextClaimableTask` needs no `$lookup` through stories; language filter keeps the existing `$lookup` to `projects`. `ClaimFilter` unchanged; `TaskFilter{ProjectID, StoryID}`; `StoryFilter{ProjectID, FeatureID}`.

Dashboard: `ProjectWithCounts` becomes `TotalStories/DoneStories/FailedStories/PendingStories` (rollup means story counts already reflect task progress; migrated done stories display correctly).

## Final MCP tool surface (D6)

| Server | Tools |
|---|---|
| planner | `list_projects`, `create_project`, `list_features`, `create_feature`, `update_feature`, `delete_feature`, `list_stories`, `create_story`, `update_story`, `delete_story`, `list_tasks`, `create_task`, `update_task`, `delete_task` |
| agent | `list_projects`, `get_project_context`, `list_stories`, `list_tasks`, `next_task`, `claim_task`, `progress_task`, `complete_task`, `fail_task` |

Note: `*_task` tool names exist today meaning stories, disappear in Phase 2 (renamed `*_story`), and return in Phases 3–4 with the granular meaning. Both servers version together from this repo, so this is fine — but **in-flight MCP sessions break at the Phase 2 and Phase 4 gates** (drain → rebuild → migrate → restart, as one operation).

## Migration mechanics (D3)

New `cmd/migrate-hierarchy` one-shot binary, `-step=1|2|4` subcommands, reads `MONGODB_URI`/`MONGODB_DATABASE` (local = `.env.local`, Atlas = `.env`). Uses only `find`+upsert-by-`_id`, `updateMany $rename`, `drop` — works on mongo:4.4 and all Atlas tiers; `renameCollection` deliberately avoided. Idempotent via `schema_migrations` markers (`hierarchy_step_N`); crashed runs re-run safely.

| Step | Phase | Action | Archive |
|---|---|---|---|
| 1 | P1 | copy `breakdowns` → `features`; `$rename breakdown_id→feature_id` in `tasks` | `breakdowns` left in place |
| 2 | P2 | copy `tasks` → `stories`; snapshot `tasks` → `tasks_legacy`; drop `tasks` | `tasks_legacy` |
| 4 | P4 | backfill: one mirror task per non-terminal zero-task story (deterministic uuid5 ids → re-run upserts, no dupes) | n/a |

Ordering rationale: step 1 finalizes the story doc shape *before* the step 2 copy; step 2 frees the `tasks` name entirely before Phase 3 introduces the new entity — at no point does "task" mean two things in code or DB.

## Dependency graph (strictly linear)

```
P0 dogfood seed ─► P1 Breakdown→Feature ─► P2 Task→Story ─► P3 new Task entity ─► P4 agent cutover + rollup ─► P5 docs/cleanup ─► Atlas batch (steps 1+2+4)
                     mig step 1 (local)      mig step 2 (local)                     mig step 4 (local)
```
Within each phase: model → store → handlers/routes → templates → MCP → migration step → verify.

---

## Phase 0 — Environment fix + dogfood seeding (no code changes)

1. Recreate local mongo bound to loopback: `podman rm starsbeyond-mongo` (it's stopped; volume persists), then `podman run -d --name starsbeyond-mongo -p 127.0.0.1:27017:27017 -v starsbeyond-mongo-data:/data/db mongo:4.4`. Verify with `podman ps --format '{{.Ports}}'` → `127.0.0.1:27017`.
2. Save this plan into the repo: `tasks/plan.md` (this file) and `tasks/todo.md` (phase/task checklist).
3. `make build-mcp`; via planner MCP tools: `create_project` key `sbh` "Starsbeyond Hierarchy Redesign" (repo_path above, languages `["go"]`); `create_breakdown` ×5 (one per Phase 1–5); `create_task` for each task in Phases 1–5 below (verify = phase verification commands, acceptance = phase acceptance, priority high for P1–P4, medium P5), assigned to its breakdown.

**Acceptance**: container bound to 127.0.0.1; `list_breakdowns`/`list_tasks` for `sbh` return 5 breakdowns + all seeded tasks; visible at `localhost:8080/projects/sbh` when server runs with `.env.local` values.
**Gate**: seed verified in local DB.

## Phase 1 — Breakdown → Feature, end to end + migration step 1

Files: `internal/model/model.go`, `internal/store/store.go`, `internal/store/mongodb.go`, `internal/handler/breakdowns.go`→`features.go`, `internal/handler/{tasks,projects,agent}.go`, `cmd/starsbeyond/main.go`, `cmd/mcp-planner/main.go`, `cmd/mcp-agent/main.go`, `web/templates/project.html`, `web/templates/partials/breakdown_row.html`→`feature_row.html`, `partials/task_row.html`, `task_edit.html`, new `cmd/migrate-hierarchy/main.go`, `Makefile`.

1. Model: `Breakdown`→`Feature`, `BreakdownStatus`→`FeatureStatus` (+consts); `Task.BreakdownID`→`FeatureID` (json/bson `feature_id`).
2. Store: `ListFeatures/GetFeature/CreateFeature/UpdateFeature/DeleteFeature` + param structs; `TaskFilter.FeatureID`. Mongo: `featureDoc`, collection `"features"`, index `{project_id, position}`; task filter key `feature_id`.
3. Handlers/routes: `/projects/{id}/features`, `/features/{id}/status`, `DELETE /features/{id}`; `bdTitles`→`featureTitles`; form/JSON field `feature_id`.
4. Templates: Features section, feature dropdown/column renames.
5. MCP: planner `list_features/create_feature/update_feature/delete_feature`; both servers' `list_tasks`/`create_task`/`update_task` take `feature_id`.
6. `cmd/migrate-hierarchy` with step 1 + `schema_migrations` marker guard; Makefile target.

**Acceptance**: `go build ./...` clean; `grep -ri breakdown internal cmd web` hits only `cmd/migrate-pg-to-mongo` + `cmd/migrate-hierarchy`; UI shows Features with old data intact after local step 1.
**Verification**: `go build ./... && go vet ./... && make build-all`; run step 1 locally; server on `.env.local` shows `sbh` with 5 features, tasks keep assignments; stdio-exercise `create_feature`/`list_features`; `db.features.count()` == old breakdown count; step 1 re-run is a no-op.
**Gate**: app + MCP fully functional on `features`; restart Claude sessions using the MCP servers.

## Phase 2 — Task → Story, end to end + migration step 2 (HARD GATE)

Files: same core set; `internal/handler/tasks.go`→`stories.go`; templates `task_row.html`→`story_row.html`, `task_edit.html`→`story_edit.html`, `project.html`, `index.html`.

1. Model: `Task`→`Story`, `TaskStatus`→`StoryStatus`; `ProjectWithCounts` → story-count fields.
2. Store: `ListStories/GetStory/CreateStory/UpdateStory/DeleteStory` (+params, `StoryFilter`); agent ops temporarily `NextClaimableStory/ClaimStory/ProgressStory/CompleteStory/FailStory`. Mongo: `storyDoc`, collection `"stories"`, indexes `{status, project_id}` + `{feature_id}`; `ListProjects` `$lookup` from `stories`; priority pipeline unchanged.
3. Routes: `/projects/{id}/stories`, `/stories/{id}/edit`, `DELETE /stories/{id}`; API `/api/stories/next`, `/api/stories/{id}/claim|progress|done|fail`, `/api/projects/{id}/stories`.
4. MCP: planner `list_stories/create_story/update_story/delete_story`; agent `list_stories/next_story/claim_story/progress_story/complete_story/fail_story`; update `buildAgentsMD` workflow text in both copies (`cmd/mcp-agent/main.go`, `internal/handler/agent.go`).
5. Migration step 2 (copy → snapshot → drop, marker-guarded).

**Acceptance**: zero task identifiers in `internal/` + `web/`; dashboard counts from stories; full agent lifecycle works via `*_story` tools; migrated dogfood tasks appear as stories with claim/result history; `tasks` gone, `tasks_legacy` present.
**Verification**: build/vet/build-all; step 2 locally; `db.stories.count() == db.tasks_legacy.count()`; stdio `next_story`→`claim_story`→`complete_story` on a scratch story; step 2 re-run no-op; mark Phase 1 dogfood stories done via `complete_story`.
**Gate (hard)**: drain agent sessions → rebuild `bin/*` → run step 2 → restart sessions, as one operation.

## Phase 3 — New granular Task entity (additive; agents untouched)

Files: `model.go`, `store.go`, `mongodb.go`, new `internal/handler/tasks.go`, `internal/handler/stories.go`, `cmd/starsbeyond/main.go`, `cmd/mcp-planner/main.go`, new `web/templates/story_detail.html`, new `partials/task_row.html`, new `task_edit.html`, `partials/story_row.html`.

1. Model: new `Task` per D4 (separate `TaskStatus` type, same values as `StoryStatus`).
2. Store: `ListTasks/GetTask/CreateTask/UpdateTask/DeleteTask`; `CreateTaskParams{StoryID, ...}` — derives `project_id` from parent story (validates it exists), Position auto-increments within story (mirror `CreateBreakdown` pattern); `DeleteStory` cascades to its tasks. Mongo: new `taskDoc` (bson `story_id`, `position`), collection `"tasks"`, both indexes; `ListTasks` sorts by position within a story, priority pipeline across a project.
3. Handlers/routes: `StoryDetail` (GET `/stories/{id}`: story + tasks + add form), `TaskCreate` (POST `/stories/{id}/tasks`), `TaskEditForm`/`TaskUpdate` (GET/POST `/tasks/{id}/edit`), `TaskDelete`; story rows link to detail page.
4. Planner MCP: granular `list_tasks` (by `project` or `story_id`), `create_task` (requires `story_id`), `update_task`, `delete_task`. Agent server untouched — sessions survive this phase.
5. Dogfood: decompose remaining `sbh` stories (P4–P5 work) into granular tasks via new `create_task`.

**Acceptance**: tasks creatable under stories via MCP + UI; story detail renders tasks; Phase 2 story tools still work (system operational throughout); `tasks` collection contains only granular docs.
**Verification**: build/vet/build-all; UI walkthrough (create story → open detail → add 2 tasks → edit → delete one); stdio `create_task`/`list_tasks` on `sbh`; `db.tasks.getIndexes()` shows both indexes.
**Gate**: additive planner change only; no migration.

## Phase 4 — Agent claim cutover + story rollup + backfill (HARD GATE)

Files: `store.go`, `mongodb.go`, `internal/handler/agent.go`, `cmd/starsbeyond/main.go`, `cmd/mcp-agent/main.go`, `cmd/migrate-hierarchy/main.go`, `story_row.html`, `story_detail.html`.

1. Store: `NextClaimableTask(ClaimFilter)` on `tasks` (status `todo` + optional `project_id`; language via existing projects `$lookup`; same priority pipeline). `ClaimTask/ProgressTask/CompleteTask/FailTask` on tasks with rollup: claim → parent story `in_progress` if todo/claimed; complete → story `done` when no sibling has status ≠ done; fail → story untouched. Remove `*Story` agent ops; keep `UpdateStory` as override. Rollup is best-effort two-step (no transactions on mongo:4.4 standalone — accepted, do not add them).
2. Agent API: `/api/tasks/next`, `/api/tasks/{id}/claim|progress|done|fail`; remove story claim endpoints; `AgentCreateTask` requires `story_id`; update `buildAgentsMD` text.
3. Agent MCP: `next_task/claim_task/progress_task/complete_task/fail_task` (granular), add `list_tasks`, keep `list_stories`, remove `*_story` lifecycle tools; workflow text: context → `next_task` → `claim_task` → work → `complete_task`; stories auto-complete.
4. Migration step 4 backfill (deterministic ids, marker-guarded).
5. Templates: story status shown as rolled-up; dropdown remains as override.

**Acceptance**: `next_task` returns highest-priority todo granular task; claiming flips story to `in_progress`; completing the last task flips story to `done`; mirror tasks exist for every previously-claimable story; zero-task stories never returned by any claim path.
**Verification**: build/vet/build-all; step 4 locally; stdio full lifecycle on an `sbh` task, then `list_stories` shows parent auto-completed; `curl 127.0.0.1:8080/api/tasks/next?project=sbh`; step 4 re-run no-op.
**Gate (hard)**: drain → rebuild → step 4 → restart, as one operation.

## Phase 5 — Docs, cleanup, Atlas batch migration

1. `AGENTS.md`: rewrite tool tables + workflow to final surface; document hierarchy + auto-completion.
2. `project_context/architecture.md`: update file map, routes, model/store listings.
3. Retire `cmd/migrate-pg-to-mongo` (delete; git history preserves it); remove stray compiled binaries `migrate-pg-to-mongo` + `starsbeyond` in repo root (gitignore); remove stale Makefile `migrate` target (`-migrate-only` doesn't exist).
4. **Atlas batch window**: `mongodump` the Atlas DB → stop web server / drain MCP sessions → run `migrate-hierarchy -step=1`, `-step=2`, `-step=4` with `.env` (Atlas) values → verify counts (`features` == old `breakdowns`, `stories` == `tasks_legacy`, mirror tasks present) → restart.
5. Retention: keep Atlas `breakdowns` + `tasks_legacy` ~30 days, then drop manually.
6. Close out all `sbh` tasks/stories/features via the new tools — the dogfood board finishes itself.

**Verification**: `go build ./...`; `grep -ri breakdown` empty outside git history; AGENTS.md tables match live `tools/list` output from both servers.

## Risks

- **R1 prod-by-default**: `make run` uses `.env` (Atlas). Consider defaulting the Makefile to `.env.local` for the duration of this project.
- **R2 code/DB skew on Atlas**: handled by batching — Atlas is only migrated once, with final binaries (Phase 5). Until then, don't run the server against `.env` after Phase 1 code lands.
- **R3 MCP binaries mid-flight**: running sessions hold the old binary inode and old tool schemas. Hard gates at P2/P4: drain → rebuild → migrate → restart.
- **R4 writes during copy**: copy+drop isn't atomic; stop server + MCP sessions during the seconds-long migration runs.
- **R5 non-transactional rollup**: worst case a story lingers `in_progress` with all tasks done; `update_story` override covers it.
- **R6 mongo binding**: fixed in Phase 0 (127.0.0.1 only).
