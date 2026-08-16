# starsbeyond agent plugin

Client-agnostic packaging of everything a coding agent needs to work
starsbeyond tasks: claim the next task, execute it, verify it against the
story's verify steps and acceptance criteria, and mark it done or failed.

It deliberately avoids any vendor-specific plugin system:

- **Skills** (`skills/`) use the open [Agent Skills](https://agentskills.io)
  `SKILL.md` format, discovered from `.agents/skills/` (the neutral standard
  location) or `.claude/skills/`. OpenCode and Claude Code both read these
  natively.
- **MCP servers** (`mcp/`) are launchers for the repo's `mcp-agent` and
  `mcp-planner` binaries — the Model Context Protocol works with any MCP
  client. The launchers build the binary on demand, and resolve MongoDB config
  as: client-provided env → repo `.env` → `mongodb://127.0.0.1:27017` /
  `starsbeyond`.

## Install

```bash
./plugin/install.sh              # configure every detected client, globally
./plugin/install.sh opencode     # OpenCode only
./plugin/install.sh claude       # Claude Code only
./plugin/install.sh generic      # skills to ~/.agents/skills + manual MCP snippet
./plugin/install.sh --project    # into the current directory instead of $HOME
```

Requires `go` (to build the servers) and `jq` (to merge JSON configs).
Skills are installed as symlinks into the repo, so pulling the repo updates
them everywhere.

For any other MCP-capable client, point two stdio servers at
`plugin/mcp/mcp-agent.sh` and `plugin/mcp/mcp-planner.sh` and copy the
`skills/` directories wherever that client discovers skills.

## What the skills do

- **starsbeyond-work** — the executor loop: `next_task` → `claim_task`
  (atomic, session-scoped context delivery) → work with `progress_task`
  logging → verify against the story's verify steps and acceptance criteria →
  `complete_task`, or `fail_task` with an honest explanation. Completion
  without verification is forbidden by the skill.
- **starsbeyond-plan** — the planner loop: create projects/features/stories,
  decompose stories into claimable tasks (stories with zero tasks are
  invisible to workers), and resolve failed tasks.

The full workflow contract lives in [AGENTS.md](../AGENTS.md) at the repo
root; the skills are its operational form.
