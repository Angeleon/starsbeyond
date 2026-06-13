# AGENTS.md — starsbeyond

This file provides guidance to AI coding agents (OpenCode, Claude Code, etc.) working in this repository or using the starsbeyond task system.

## MCP Configuration

Two MCP servers are provided. Add them to your `opencode.json`:

```json
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "starsbeyond-agent": {
      "command": "/var/home/angeleon/repo/starsbeyond/bin/mcp-agent",
      "env": {
        "MONGODB_URI": "mongodb://localhost:27017",
        "MONGODB_DATABASE": "starsbeyond"
      },
      "enabled": true
    },
    "starsbeyond-planner": {
      "command": "/var/home/angeleon/repo/starsbeyond/bin/mcp-planner",
      "env": {
        "MONGODB_URI": "mongodb://localhost:27017",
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
| `list_projects` | All projects with task counts |
| `get_project_context` | Full project context as AGENTS.md (context files, skills, overview) |
| `list_tasks` | Tasks ordered by priority, optionally filtered by breakdown |
| `next_task` | Highest-priority unclaimed task; filter by project or language |
| `claim_task` | Atomically claim a task — fails if already taken |
| `progress_task` | Append a note to the task's result log while working |
| `complete_task` | Mark done with a result summary |
| `fail_task` | Mark failed with an explanation |

## Planner MCP (`starsbeyond-planner`)

Tools for planning agents managing work:

| Tool | Purpose |
|------|---------|
| `list_projects` | All projects |
| `create_project` | Create a new project |
| `list_breakdowns` | Phases/milestones for a project |
| `create_breakdown` | Create a new phase |
| `update_breakdown` | Edit title, description, position, or status |
| `delete_breakdown` | Remove a phase |
| `list_tasks` | Tasks for a project (filterable) |
| `create_task` | Create a task with verify steps and acceptance criteria |
| `update_task` | Edit any task field; omit fields to preserve current values |
| `delete_task` | Remove a task |

## Task Workflow

When assigned to work on a project, follow this sequence:

1. **Get context** — call `get_project_context` with the project key to read the AGENTS.md for that project (context files, coding conventions, skills)
2. **Find work** — call `next_task` to get the highest-priority unclaimed task
3. **Claim it** — call `claim_task` immediately with your agent identifier before starting; this is atomic and prevents two agents from working on the same task
4. **Work** — do the task; call `progress_task` to log findings and intermediate steps as you go
5. **Finish** — call `complete_task` with a result summary, or `fail_task` with a clear explanation of what went wrong and what was tried

Never start work on a task without claiming it first.

## Project Reference

- **Module:** `github.com/angeleon/starsbeyond`
- **DB:** MongoDB (configure `MONGODB_URI` + `MONGODB_DATABASE`)
- **Browser UI:** `make run` → http://localhost:8080
- **Build MCPs:** `make build-mcp`
