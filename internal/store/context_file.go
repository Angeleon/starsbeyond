package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/angeleon/starsbeyond/internal/model"
)

const contextFileCols = `id, project_id, name, body, created_at`

func scanContextFile(s scanner) (*model.ContextFile, error) {
	var cf model.ContextFile
	err := s.Scan(&cf.ID, &cf.ProjectID, &cf.Name, &cf.Body, &cf.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &cf, nil
}

func (p *Postgres) ListContextFiles(ctx context.Context, projectID *uuid.UUID) ([]model.ContextFile, error) {
	var rows pgx.Rows
	var err error
	if projectID == nil {
		rows, err = p.pool.Query(ctx,
			`SELECT `+contextFileCols+` FROM context_files WHERE project_id IS NULL ORDER BY name`)
	} else {
		rows, err = p.pool.Query(ctx,
			`SELECT `+contextFileCols+` FROM context_files WHERE project_id = $1 ORDER BY name`, *projectID)
	}
	if err != nil {
		return nil, fmt.Errorf("store.ListContextFiles: %w", err)
	}
	defer rows.Close()
	var result []model.ContextFile
	for rows.Next() {
		cf, err := scanContextFile(rows)
		if err != nil {
			return nil, fmt.Errorf("store.ListContextFiles scan: %w", err)
		}
		result = append(result, *cf)
	}
	return result, rows.Err()
}

func (p *Postgres) GetContextFile(ctx context.Context, id uuid.UUID) (*model.ContextFile, error) {
	cf, err := scanContextFile(p.pool.QueryRow(ctx,
		`SELECT `+contextFileCols+` FROM context_files WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.GetContextFile: %w", err)
	}
	return cf, nil
}

func (p *Postgres) CreateContextFile(ctx context.Context, params CreateContextFileParams) (*model.ContextFile, error) {
	cf, err := scanContextFile(p.pool.QueryRow(ctx,
		`INSERT INTO context_files (project_id, name, body)
		 VALUES ($1, $2, $3)
		 RETURNING `+contextFileCols,
		params.ProjectID, params.Name, params.Body))
	if err != nil {
		return nil, fmt.Errorf("store.CreateContextFile: %w", err)
	}
	return cf, nil
}

func (p *Postgres) UpdateContextFile(ctx context.Context, params UpdateContextFileParams) (*model.ContextFile, error) {
	cf, err := scanContextFile(p.pool.QueryRow(ctx,
		`UPDATE context_files SET name = $2, body = $3
		 WHERE id = $1
		 RETURNING `+contextFileCols,
		params.ID, params.Name, params.Body))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.UpdateContextFile: %w", err)
	}
	return cf, nil
}

func (p *Postgres) DeleteContextFile(ctx context.Context, id uuid.UUID) error {
	_, err := p.pool.Exec(ctx, `DELETE FROM context_files WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("store.DeleteContextFile: %w", err)
	}
	return nil
}
