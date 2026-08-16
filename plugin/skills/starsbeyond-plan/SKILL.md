---
name: starsbeyond-plan
description: Plan and decompose work in the starsbeyond task system - create projects, features, and stories, break stories into claimable tasks, and resolve failed tasks. Use when asked to plan starsbeyond work, add stories or tasks, or when a story has no claimable tasks or a task has failed.
metadata:
  mcp-server: starsbeyond-planner
---

# Planning starsbeyond work

All tools come from the `starsbeyond-planner` MCP server. The hierarchy is
**project → feature → story → task**. Agents can only claim tasks, so a story
with zero tasks is invisible to workers — decomposition is what makes work
executable.

## Structuring work

- `create_project` / `list_projects` — one project per codebase or initiative.
- `create_feature` / `update_feature` — cohesive functionality within a
  project, ordered by `position`.
- `create_story` — a deliverable unit inside a feature. Always give a story
  **verify steps** (how to prove it works) and **acceptance criteria** (what
  done means); the work skill treats these as a mandatory gate before
  completing tasks, so vague criteria produce unverifiable work.
- `create_task` — the granular unit an agent claims. Good tasks are
  independently completable, state their expected outcome, and fit one working
  session. Order them with `position`.

## Decomposing a story

1. `list_stories` for the project; pick stories with no tasks or with the user's
   scope.
2. Read the story's description, verify steps, and acceptance criteria.
3. Create tasks that together satisfy every acceptance criterion — if a
   criterion is not covered by any task, the story can complete without
   meeting it.
4. Keep tasks small enough that verification is unambiguous.

## Resolving failed tasks

A failed task does **not** fail its story; it waits for a planner. When you
find one (`list_tasks` shows status and the failure explanation):

- Fixable by rework → `update_task` to reset it with sharper instructions
  incorporating what the failure log says was tried.
- Wrong decomposition → `delete_task` / `create_task` to reshape the work.
- Story itself is wrong or obsolete → `update_story` (the manual status
  override) or `delete_story`.

## Rules

- Never create a story without verify steps and acceptance criteria.
- Never leave a story you planned with zero tasks unless you explicitly tell
  the user it is not yet claimable.
- When editing with `update_story` / `update_task`, omit fields you are not
  changing — omitted fields keep their current values.
