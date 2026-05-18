package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/angeleon/starsbeyond/internal/model"
)

const taskCols = `
	id, project_id, breakdown_id, title, description, verify, acceptance,
	status, priority, claimed_by, claimed_at, result, created_at, updated_at`

const taskColsT = `
	t.id, t.project_id, t.breakdown_id, t.title, t.description, t.verify, t.acceptance,
	t.status, t.priority, t.claimed_by, t.claimed_at, t.result, t.created_at, t.updated_at`

const priorityCase = `CASE priority
		WHEN 'critical' THEN 4
		WHEN 'high'     THEN 3
		WHEN 'medium'   THEN 2
		WHEN 'low'      THEN 1
	END DESC`

const priorityCaseT = `CASE t.priority
		WHEN 'critical' THEN 4
		WHEN 'high'     THEN 3
		WHEN 'medium'   THEN 2
		WHEN 'low'      THEN 1
	END DESC`

type scanner interface {
	Scan(dest ...any) error
}

func scanTask(s scanner) (*model.Task, error) {
	var t model.Task
	err := s.Scan(
		&t.ID, &t.ProjectID, &t.BreakdownID,
		&t.Title, &t.Description, &t.Verify, &t.Acceptance,
		&t.Status, &t.Priority,
		&t.ClaimedBy, &t.ClaimedAt, &t.Result,
		&t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (p *Postgres) ListTasks(ctx context.Context, f TaskFilter) ([]model.Task, error) {
	var conds []string
	var args []any

	if f.ProjectID != nil {
		args = append(args, *f.ProjectID)
		conds = append(conds, fmt.Sprintf("project_id = $%d", len(args)))
	}
	if f.BreakdownID != nil {
		args = append(args, *f.BreakdownID)
		conds = append(conds, fmt.Sprintf("breakdown_id = $%d", len(args)))
	}

	where := "TRUE"
	if len(conds) > 0 {
		where = strings.Join(conds, " AND ")
	}

	rows, err := p.pool.Query(ctx,
		fmt.Sprintf(`SELECT %s FROM tasks WHERE %s ORDER BY %s, created_at ASC`,
			taskCols, where, priorityCase),
		args...)
	if err != nil {
		return nil, fmt.Errorf("store.ListTasks: %w", err)
	}
	defer rows.Close()

	var result []model.Task
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, fmt.Errorf("store.ListTasks scan: %w", err)
		}
		result = append(result, *t)
	}
	return result, rows.Err()
}

func (p *Postgres) GetTask(ctx context.Context, id uuid.UUID) (*model.Task, error) {
	t, err := scanTask(p.pool.QueryRow(ctx,
		fmt.Sprintf(`SELECT %s FROM tasks WHERE id = $1`, taskCols), id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.GetTask: %w", err)
	}
	return t, nil
}

func (p *Postgres) CreateTask(ctx context.Context, params CreateTaskParams) (*model.Task, error) {
	t, err := scanTask(p.pool.QueryRow(ctx,
		fmt.Sprintf(`
			INSERT INTO tasks (project_id, breakdown_id, title, description, verify, acceptance, priority)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING %s`, taskCols),
		params.ProjectID, params.BreakdownID, params.Title, params.Description,
		params.Verify, params.Acceptance, params.Priority,
	))
	if err != nil {
		return nil, fmt.Errorf("store.CreateTask: %w", err)
	}
	return t, nil
}

func (p *Postgres) UpdateTask(ctx context.Context, params UpdateTaskParams) (*model.Task, error) {
	t, err := scanTask(p.pool.QueryRow(ctx,
		fmt.Sprintf(`
			UPDATE tasks
			SET breakdown_id=$2, title=$3, description=$4, verify=$5, acceptance=$6,
			    priority=$7, status=$8, updated_at=NOW()
			WHERE id=$1
			RETURNING %s`, taskCols),
		params.ID, params.BreakdownID, params.Title, params.Description, params.Verify,
		params.Acceptance, params.Priority, params.Status,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.UpdateTask: %w", err)
	}
	return t, nil
}

func (p *Postgres) DeleteTask(ctx context.Context, id uuid.UUID) error {
	if _, err := p.pool.Exec(ctx, `DELETE FROM tasks WHERE id = $1`, id); err != nil {
		return fmt.Errorf("store.DeleteTask: %w", err)
	}
	return nil
}

func (p *Postgres) NextClaimableTask(ctx context.Context, f ClaimFilter) (*model.Task, error) {
	conds := []string{"t.status = 'todo'"}
	var args []any

	if f.ProjectID != nil {
		args = append(args, *f.ProjectID)
		conds = append(conds, fmt.Sprintf("t.project_id = $%d", len(args)))
	}

	join := ""
	if f.Language != nil {
		join = "JOIN projects pr ON pr.id = t.project_id"
		args = append(args, *f.Language)
		conds = append(conds, fmt.Sprintf("pr.languages @> ARRAY[$%d]::text[]", len(args)))
	}

	t, err := scanTask(p.pool.QueryRow(ctx,
		fmt.Sprintf(`
			SELECT %s FROM tasks t %s
			WHERE %s
			ORDER BY %s, t.created_at ASC
			LIMIT 1`,
			taskColsT, join, strings.Join(conds, " AND "), priorityCaseT),
		args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.NextClaimableTask: %w", err)
	}
	return t, nil
}

func (p *Postgres) ClaimTask(ctx context.Context, id uuid.UUID, agentID string) (*model.Task, error) {
	t, err := scanTask(p.pool.QueryRow(ctx,
		fmt.Sprintf(`
			UPDATE tasks
			SET status='claimed', claimed_by=$2, claimed_at=NOW(), updated_at=NOW()
			WHERE id=$1 AND status='todo'
			RETURNING %s`, taskCols),
		id, agentID,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil // already claimed by another agent
	}
	if err != nil {
		return nil, fmt.Errorf("store.ClaimTask: %w", err)
	}
	return t, nil
}

func (p *Postgres) ProgressTask(ctx context.Context, id uuid.UUID, note string) (*model.Task, error) {
	t, err := scanTask(p.pool.QueryRow(ctx,
		fmt.Sprintf(`
			UPDATE tasks
			SET result = COALESCE(result, '') || $2 || E'\n', updated_at=NOW()
			WHERE id=$1
			RETURNING %s`, taskCols),
		id, note,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.ProgressTask: %w", err)
	}
	return t, nil
}

func (p *Postgres) CompleteTask(ctx context.Context, id uuid.UUID, result string) (*model.Task, error) {
	t, err := scanTask(p.pool.QueryRow(ctx,
		fmt.Sprintf(`
			UPDATE tasks SET status='done', result=$2, updated_at=NOW()
			WHERE id=$1
			RETURNING %s`, taskCols),
		id, result,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.CompleteTask: %w", err)
	}
	return t, nil
}

func (p *Postgres) FailTask(ctx context.Context, id uuid.UUID, errMsg string) (*model.Task, error) {
	t, err := scanTask(p.pool.QueryRow(ctx,
		fmt.Sprintf(`
			UPDATE tasks SET status='failed', result=$2, updated_at=NOW()
			WHERE id=$1
			RETURNING %s`, taskCols),
		id, errMsg,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.FailTask: %w", err)
	}
	return t, nil
}
