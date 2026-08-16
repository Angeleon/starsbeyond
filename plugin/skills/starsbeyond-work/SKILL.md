---
name: starsbeyond-work
description: Claim and execute tasks from the starsbeyond task system - find the next unclaimed task, claim it atomically, do the work, verify it against the story's verify steps and acceptance criteria, then mark it done (or failed with an explanation). Use when asked to pick up, work on, continue, or finish starsbeyond tasks.
metadata:
  mcp-server: starsbeyond-agent
---

# Working starsbeyond tasks

All tools come from the `starsbeyond-agent` MCP server. Work is organised
**project → feature → story → task**; tasks are the unit you claim and
execute. Story status rolls up automatically from its tasks — you never set
story status yourself.

## Session setup (once per conversation)

Before the first claim, establish two identifiers and reuse them for the whole
conversation:

- **agent** — a stable identifier for who you are, e.g. your model or client
  name (`claude-fable-5`, `opencode-gpt`).
- **session** — a fresh id for this conversation (a UUID or
  `<agent>-<yyyymmdd>-<random>` is fine). Reusing it across claims means the
  context bundle in each `claim_task` response contains only what you have not
  seen yet; a new conversation must use a new session id.

## The loop

1. **Find** — call `next_task` for the highest-priority unclaimed task. Pass
   `project` or `language` only if the user scoped the request. If nothing is
   returned, report that there is no claimable work — stories with zero tasks
   are invisible here and need planning first (see the `starsbeyond-plan`
   skill).

2. **Claim** — call `claim_task` with `task_id`, `agent`, and `session`
   **before doing any work**. The claim is atomic; if it errors, another agent
   got there first — go back to `next_task`. Read the `context` field of the
   response carefully: it carries the project overview, context files, skills,
   and your story's details (verify steps, acceptance criteria) that your
   session hasn't seen yet.

3. **Work** — execute the task. Call `progress_task` at meaningful milestones:
   key findings, design decisions, blockers, and anything a planner would need
   if you disappeared mid-task. Use `list_stories` / `list_tasks` when you need
   to see how the task fits the bigger picture.

4. **Verify** — this gate is mandatory before completion:
   - Run every verify step defined on the parent story.
   - Check each acceptance criterion explicitly, one by one.
   - Run the project's own build and test commands (from the delivered
     context) and confirm they pass.

5. **Finish** — exactly one of:
   - Verification passed → `complete_task` with a `result` that states what
     was done and how each acceptance criterion was verified.
   - The task cannot be completed, or verification fails and you cannot fix
     it → `fail_task` with `error` describing what went wrong and what you
     tried, so a planner can resolve it. A failed task does not fail the
     story.

If the user asked you to keep going, repeat from step 1 with the same agent
and session ids.

## Rules

- Never start work on a task you have not claimed.
- Work one task at a time; finish or fail it before claiming the next.
- Never call `complete_task` on unverified work — if you skipped a verify
  step, say so and treat the task as not done.
- Never mark a task done because it is "mostly working"; that is `fail_task`
  with an honest explanation.
