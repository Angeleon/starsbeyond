# Skill: Add a store method

Use this when a task requires a new database query.

## Step 1 — Read store.go and the relevant implementation file

```
read_file("internal/store/store.go")
read_file("internal/store/tasks.go")   # whichever file the new method belongs in
```

## Step 2 — Add the method signature to the Store interface in store.go

```go
// Inside the Store interface
GetThingsByStatus(ctx context.Context, status model.TaskStatus) ([]model.Task, error)
```

## Step 3 — Implement it on *Postgres in the right file

Pattern for a query returning multiple rows:
```go
func (p *Postgres) GetThingsByStatus(ctx context.Context, status model.TaskStatus) ([]model.Task, error) {
    rows, err := p.pool.Query(ctx,
        fmt.Sprintf(`SELECT %s FROM tasks WHERE status = $1 ORDER BY created_at`, taskCols),
        status)
    if err != nil {
        return nil, fmt.Errorf("store.GetThingsByStatus: %w", err)
    }
    defer rows.Close()
    var result []model.Task
    for rows.Next() {
        t, err := scanTask(rows)
        if err != nil {
            return nil, fmt.Errorf("store.GetThingsByStatus scan: %w", err)
        }
        result = append(result, *t)
    }
    return result, rows.Err()
}
```

Pattern for a single row:
```go
func (p *Postgres) GetThing(ctx context.Context, id uuid.UUID) (*model.Task, error) {
    t, err := scanTask(p.pool.QueryRow(ctx,
        fmt.Sprintf(`SELECT %s FROM tasks WHERE id = $1`, taskCols), id))
    if errors.Is(err, pgx.ErrNoRows) {
        return nil, nil
    }
    if err != nil {
        return nil, fmt.Errorf("store.GetThing: %w", err)
    }
    return t, nil
}
```

## Step 4 — Verify

```
run_command("go build ./...")
```

Exit 0 = success. The interface check `var _ Store = (*Postgres)(nil)` in postgres.go will catch any missing methods at compile time.
