# Hierarchy redesign — todo

Full plan: [plan.md](plan.md). Dogfood board: project `sbh` in local starsbeyond.

## Phase 0 — Environment fix + dogfood seeding
- [x] Recreate starsbeyond-mongo bound to 127.0.0.1 only (volume preserved)
- [x] Save tasks/plan.md + tasks/todo.md
- [x] Seed `sbh` project + 5 breakdowns + tasks via mcp-planner (27 tasks; verified at /projects/sbh)

## Phase 1 — Breakdown → Feature (+ migration step 1, local) ✅ 2026-07-10
- [x] model.go: Breakdown→Feature, FeatureStatus, Task.FeatureID
- [x] store.go + mongodb.go: Feature methods, `features` collection, `feature_id`
- [x] handlers/routes: features.go, /features routes, featureTitles
- [x] templates: feature_row.html, project.html Features section
- [x] MCP: planner feature tools; both servers take feature_id
- [x] cmd/migrate-hierarchy step 1 (marker-guarded) + Makefile target
- [x] Verify: build/vet clean; step 1 local (17→17 features, 85 tasks renamed) + re-run no-op; UI shows Features; stdio create/list/delete_feature OK
- [ ] GATE: restart MCP sessions (user action — other Claude sessions hold old binaries)

## Phase 2 — Task → Story (+ migration step 2, local) — HARD GATE ✅ 2026-07-10
- [x] model.go: Task→Story, StoryStatus, ProjectWithCounts story fields
- [x] store: Story CRUD + temporary *Story agent ops; `stories` collection (+feature_id index)
- [x] routes/API: /stories, /api/stories/*
- [x] templates: story_row.html, story_edit.html, project.html, index.html
- [x] MCP: planner story tools; agent *_story lifecycle; buildAgentsMD (both copies)
- [x] migrate-hierarchy step 2: copy→snapshot(tasks_legacy)→drop tasks (99/99/99)
- [x] Verify: counts match; stdio story lifecycle on scratch story; re-run no-op; history preserved
- [ ] GATE (hard): restart any external MCP sessions (user action; binaries rebuilt)

## Phase 3 — New granular Task entity (additive) ✅ 2026-07-10
- [x] model.go: new Task struct (StoryID, Position, denormalized ProjectID)
- [x] store: Task CRUD, position auto-increment, DeleteStory cascade
- [x] handlers/routes: story detail page, /stories/{id}/tasks, /tasks/{id}/edit
- [x] templates: story_detail.html, partials/task_row.html, task_edit.html
- [x] MCP planner: granular list/create/update/delete_task
- [x] Dogfood: P4 stories decomposed into tasks (P5 left bare to exercise step-4 backfill)
- [x] Verify: curl UI walkthrough, stdio tools, cascade delete, both indexes present

## Phase 4 — Agent claim cutover + rollup (+ step 4 backfill) — HARD GATE ✅ 2026-07-10
- [x] store: NextClaimableTask/Claim/Progress/Complete/FailTask on tasks + story rollup
- [x] agent API: /api/tasks/*, AgentCreateTask at /api/stories/{id}/tasks
- [x] agent MCP: *_task lifecycle, list_tasks, drop *_story lifecycle
- [x] migrate-hierarchy step 4: mirror-task backfill (5 mirrors, uuid5 ids, re-run no-op)
- [x] templates: rollup explained on story detail
- [x] Verify: next_task via MCP + HTTP; completing last task auto-completed all 5 P4 stories
- [x] GATE (hard): server stopped → rebuilt → step 4 → restarted

## Phase 5 — Docs, cleanup, Atlas batch ✅ 2026-07-10
- [x] AGENTS.md + project_context/architecture.md rewrite
- [x] Retire cmd/migrate-pg-to-mongo, stray binaries, stale Makefile migrate target
- [x] Atlas window: mongodump → backups/atlas-starsbeyond-20260710-1608.archive → steps 1+2+4 (12 features, 72 stories, 0 backfills) → no-op re-run + dashboard verified
- [ ] Retention: drop Atlas + local `breakdowns` and `tasks_legacy` after ~2026-08-10
- [x] Close out sbh board via new tools — all features completed, stories auto-rolled-up, next_task empty

## Post-completion notes
- Restart any Claude/MCP sessions so they pick up the rebuilt bin/mcp-agent and bin/mcp-planner (tool names changed).
- `.env` is git-tracked and its uncommitted changes contain live Atlas credentials — consider `git rm --cached .env` + gitignore before the next commit.
- Sourcing `.env` in a shell silently drops MONGODB_URI (unquoted `&` in the URI); extract values with grep/cut instead.

## Session-scoped context delivery ✅ 2026-07-10
- [x] Ledger: context_deliveries (composite _id session/kind/item, sha256 hashes, {session} + 30d GC TTL indexes)
- [x] Store: ContextDelta, DeliverTaskContext, RecordProjectContextDelivery
- [x] internal/agentsmd: shared BuildFull/BuildDelta (deduplicated from mcp-agent + handler)
- [x] MCP: claim_task requires session, returns {task, context}; get_project_context records session deliveries
- [x] HTTP: /api/tasks/{id}/claim body session (defaults to agent), response mirrors MCP; context endpoint ?session=
- [x] Docs: AGENTS.md + architecture.md
- [x] Verified: all 10 plan steps PASS (full first claim, story-only/empty deltas, mid-session + edited-file redelivery, fresh session, get_project_context suppression, ledger indexes, HTTP claim)
- [ ] GATE: restart external MCP sessions (claim_task schema + response shape changed)
