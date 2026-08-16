# AGENTS.md — starsbeyond

This file provides guidance to AI coding agents (OpenCode, Claude Code, etc.) working in this repository or using the starsbeyond task system.

## Work-item hierarchy

Work is organised as **project → feature → story → task**:

- **Project** — a codebase or initiative.
- **Feature** — a cohesive piece of functionality within a project, ordered by position.
- **Story** — a unit of deliverable work inside a feature, with verify steps and acceptance criteria.
- **Task** — the granular unit *agents claim and execute*, nested inside a story.

Story status rolls up from its tasks automatically: claiming a task moves a not-yet-started story to `in_progress`; completing the story's last open task marks it `done`. A failed task does **not** fail the story — a planner resolves it via `update_story` (the manual override). Stories with zero tasks are never claimable; a planner must decompose them first.

**Session-scoped context delivery:** every `claim_task` response includes a context bundle containing only what your session has not seen — the first claim delivers the full project context (overview, context files, skills, workflow) plus your story's details; later claims in the same session deliver only new or changed items (content is hash-tracked, so edits re-deliver). Pass the same `session` id with every claim in one conversation and a fresh one in a new conversation. Delivery records live in the `context_deliveries` collection (30-day GC TTL).

## MCP Configuration

**One-command setup:** the [agent plugin](plugin/README.md) installs the MCP
servers plus `starsbeyond-work` / `starsbeyond-plan` skills (open Agent Skills
format) for OpenCode, Claude Code, or any MCP-capable client:

```bash
./plugin/install.sh          # every detected client, globally
./plugin/install.sh --help   # per-client and per-project options
```

Alternatively, configure manually. Two MCP servers are provided. Add them to your `opencode.json`:

```json
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "starsbeyond-agent": {
      "command": "/var/home/angeleon/repo/starsbeyond/bin/mcp-agent",
      "env": {
        "MONGODB_URI": "mongodb://127.0.0.1:27017",
        "MONGODB_DATABASE": "starsbeyond"
      },
      "enabled": true
    },
    "starsbeyond-planner": {
      "command": "/var/home/angeleon/repo/starsbeyond/bin/mcp-planner",
      "env": {
        "MONGODB_URI": "mongodb://127.0.0.1:27017",
        "MONGODB_DATABASE": "starsbeyond"
      },
      "enabled": true
    }
  }
}
```

Build the binaries first if they don't exist:

```bash
cd /var/home/angeleon/repo/starsbeyond && make build-mcp
```

## Agent MCP (`starsbeyond-agent`)

Tools for agents executing tasks:

| Tool | Purpose |
|------|---------|
| `list_projects` | All projects with story counts |
| `get_project_context` | Full project context as AGENTS.md; pass `session` so later claims don't resend it |
| `list_stories` | Stories for a project ordered by priority, optionally filtered by feature |
| `list_tasks` | Tasks inside a story (by position) or across a project (by priority) |
| `next_task` | Highest-priority unclaimed task; filter by project or language |
| `claim_task` | Atomically claim a task (requires `session`) — fails if already taken; parent story moves to in_progress; response includes the session's unseen context |
| `progress_task` | Append a note to the task's result log while working |
| `complete_task` | Mark done with a result summary; completing the story's last open task completes the story |
| `fail_task` | Mark failed with an explanation; the story is left for a planner to resolve |

## Planner MCP (`starsbeyond-planner`)

Tools for planning agents managing work:

| Tool | Purpose |
|------|---------|
| `list_projects` | All projects |
| `create_project` | Create a new project |
| `list_features` | Features for a project, ordered by position |
| `create_feature` | Create a new feature |
| `update_feature` | Edit title, description, position, or status |
| `delete_feature` | Remove a feature (its stories become unassigned) |
| `list_stories` | Stories for a project (filterable by feature) |
| `create_story` | Create a story with verify steps and acceptance criteria |
| `update_story` | Edit any story field, including status (the rollup override) |
| `delete_story` | Remove a story and all of its tasks |
| `list_tasks` | Tasks in a story or project |
| `create_task` | Create a granular task inside a story |
| `update_task` | Edit any task field; omit fields to preserve current values |
| `delete_task` | Remove a task |

## Task Workflow

When assigned to work on a project, follow this sequence:

1. **Get context** (optional) — `claim_task` delivers context automatically; call `get_project_context` (with your session id) only when you want the full picture up front
2. **Find work** — call `next_task` to get the highest-priority unclaimed task
3. **Claim it** — call `claim_task` immediately with your agent identifier and session id before starting; this is atomic and prevents two agents from working on the same task. Read the `context` field of the response — it contains everything relevant that you haven't seen this session
4. **Work** — do the task; call `progress_task` to log findings and intermediate steps as you go; `list_stories`/`list_tasks` show how your task fits the bigger picture
5. **Finish** — call `complete_task` with a result summary, or `fail_task` with a clear explanation of what went wrong and what was tried

Never start work on a task without claiming it first. Story status is handled for you by the rollup.

## Project Reference

- **Module:** `github.com/angeleon/starsbeyond`
- **DB:** MongoDB (configure `MONGODB_URI` + `MONGODB_DATABASE`; use `127.0.0.1`, not `localhost`)
- **Browser UI:** `make run` → http://localhost:8080
- **Build MCPs:** `make build-mcp`
- **Hierarchy migrations:** `go run ./cmd/migrate-hierarchy -step=1|2|4` (idempotent, marker-guarded in `schema_migrations`)
