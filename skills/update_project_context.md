# Skill: Update project_context after completing a task

After finishing a task, check whether the project_context files are still accurate.
Update them if the task introduced new patterns, routes, models, or conventions.

## When to update

- A new route was added → update architecture.md route table
- A new store method pattern was used → update conventions.md if it differs from existing examples
- A new model field was added → update architecture.md data model section
- A new migration was created → note the migration file in architecture.md
- A new skill was established (a reusable multi-step pattern) → create a new skills/*.md file

## How to update architecture.md

```
read_file("project_context/architecture.md")
```

Add the new route, model change, or migration to the relevant section.
Keep entries short — one line per route, one line per field.

Example route table addition:
```
GET  /tasks/{id}/edit        TaskEditForm    render edit form
POST /tasks/{id}/edit        TaskUpdate      submit edit form
```

## How to add a new skill

If you solved a problem that will recur (e.g., "how to add a dropdown fed from a DB query"),
create `skills/<short_name>.md` using this structure:

```markdown
# Skill: <title>

Use this when <situation>.

## Step 1 — <action>
...

## Step N — Verify
run_command("go build ./...")
```

Keep it concrete: copy-paste code, not prose descriptions.

## What NOT to update

- Do not update context files if the task was purely a bug fix with no new patterns
- Do not copy large blocks of implementation code into context files — just the interface/pattern
