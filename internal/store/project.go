package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/angeleon/starsbeyond/internal/model"
)

const projectCols = `id, key, name, description, repo_path, languages, status, created_at, updated_at`

func scanProject(row pgx.Row) (*model.Project, error) {
	var p model.Project
	err := row.Scan(
		&p.ID, &p.Key, &p.Name, &p.Description, &p.RepoPath, &p.Languages,
		&p.Status, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (p *Postgres) ListProjects(ctx context.Context) ([]model.ProjectWithCounts, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT
			p.id, p.key, p.name, p.description, p.repo_path, p.languages, p.status,
			p.created_at, p.updated_at,
			COUNT(t.id)                                                          AS total_tasks,
			COUNT(t.id) FILTER (WHERE t.status = 'done')                        AS done_tasks,
			COUNT(t.id) FILTER (WHERE t.status = 'failed')                      AS failed_tasks,
			COUNT(t.id) FILTER (WHERE t.status IN ('todo','claimed','in_progress')) AS pending_tasks
		FROM projects p
		LEFT JOIN tasks t ON t.project_id = p.id
		GROUP BY p.id
		ORDER BY p.created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("store.ListProjects: %w", err)
	}
	defer rows.Close()

	var result []model.ProjectWithCounts
	for rows.Next() {
		var pw model.ProjectWithCounts
		if err := rows.Scan(
			&pw.ID, &pw.Key, &pw.Name, &pw.Description, &pw.RepoPath, &pw.Languages, &pw.Status,
			&pw.CreatedAt, &pw.UpdatedAt,
			&pw.TotalTasks, &pw.DoneTasks, &pw.FailedTasks, &pw.PendingTasks,
		); err != nil {
			return nil, fmt.Errorf("store.ListProjects scan: %w", err)
		}
		result = append(result, pw)
	}
	return result, rows.Err()
}

func (p *Postgres) GetProject(ctx context.Context, id uuid.UUID) (*model.Project, error) {
	proj, err := scanProject(p.pool.QueryRow(ctx,
		`SELECT `+projectCols+` FROM projects WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.GetProject: %w", err)
	}
	return proj, nil
}

func (p *Postgres) GetProjectByKey(ctx context.Context, key string) (*model.Project, error) {
	proj, err := scanProject(p.pool.QueryRow(ctx,
		`SELECT `+projectCols+` FROM projects WHERE key = $1`, key))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.GetProjectByKey: %w", err)
	}
	return proj, nil
}

func (p *Postgres) CreateProject(ctx context.Context, params CreateProjectParams) (*model.Project, error) {
	var keyArg *string
	if params.Key != "" {
		keyArg = &params.Key
	}
	proj, err := scanProject(p.pool.QueryRow(ctx, `
		INSERT INTO projects (key, name, description, repo_path, languages)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING `+projectCols,
		keyArg, params.Name, params.Description, params.RepoPath, params.Languages,
	))
	if err != nil {
		return nil, fmt.Errorf("store.CreateProject: %w", err)
	}
	return proj, nil
}

func (p *Postgres) UpdateProject(ctx context.Context, params UpdateProjectParams) (*model.Project, error) {
	var keyArg *string
	if params.Key != "" {
		keyArg = &params.Key
	}
	proj, err := scanProject(p.pool.QueryRow(ctx, `
		UPDATE projects
		SET key=$2, name=$3, description=$4, repo_path=$5, languages=$6, status=$7, updated_at=NOW()
		WHERE id=$1
		RETURNING `+projectCols,
		params.ID, keyArg, params.Name, params.Description, params.RepoPath, params.Languages, params.Status,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.UpdateProject: %w", err)
	}
	return proj, nil
}

func (p *Postgres) DeleteProject(ctx context.Context, id uuid.UUID) error {
	if _, err := p.pool.Exec(ctx, `DELETE FROM projects WHERE id = $1`, id); err != nil {
		return fmt.Errorf("store.DeleteProject: %w", err)
	}
	return nil
}
