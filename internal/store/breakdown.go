package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/angeleon/starsbeyond/internal/model"
)

const breakdownCols = `id, project_id, title, description, position, status, created_at, updated_at`

func scanBreakdown(row pgx.Row) (*model.Breakdown, error) {
	var b model.Breakdown
	err := row.Scan(
		&b.ID, &b.ProjectID, &b.Title, &b.Description, &b.Position, &b.Status,
		&b.CreatedAt, &b.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (p *Postgres) ListBreakdowns(ctx context.Context, projectID uuid.UUID) ([]model.Breakdown, error) {
	rows, err := p.pool.Query(ctx, fmt.Sprintf(`
		SELECT %s FROM breakdowns
		WHERE project_id = $1
		ORDER BY position ASC`, breakdownCols), projectID)
	if err != nil {
		return nil, fmt.Errorf("store.ListBreakdowns: %w", err)
	}
	defer rows.Close()

	var result []model.Breakdown
	for rows.Next() {
		b, err := scanBreakdown(rows)
		if err != nil {
			return nil, fmt.Errorf("store.ListBreakdowns scan: %w", err)
		}
		result = append(result, *b)
	}
	return result, rows.Err()
}

func (p *Postgres) GetBreakdown(ctx context.Context, id uuid.UUID) (*model.Breakdown, error) {
	b, err := scanBreakdown(p.pool.QueryRow(ctx, fmt.Sprintf(`
		SELECT %s FROM breakdowns WHERE id = $1`, breakdownCols), id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.GetBreakdown: %w", err)
	}
	return b, nil
}

func (p *Postgres) CreateBreakdown(ctx context.Context, params CreateBreakdownParams) (*model.Breakdown, error) {
	b, err := scanBreakdown(p.pool.QueryRow(ctx, fmt.Sprintf(`
		INSERT INTO breakdowns (project_id, title, description, position)
		VALUES ($1, $2, $3,
			(SELECT COALESCE(MAX(position), -1) + 1 FROM breakdowns WHERE project_id = $1))
		RETURNING %s`, breakdownCols),
		params.ProjectID, params.Title, params.Description,
	))
	if err != nil {
		return nil, fmt.Errorf("store.CreateBreakdown: %w", err)
	}
	return b, nil
}

func (p *Postgres) UpdateBreakdown(ctx context.Context, params UpdateBreakdownParams) (*model.Breakdown, error) {
	b, err := scanBreakdown(p.pool.QueryRow(ctx, fmt.Sprintf(`
		UPDATE breakdowns
		SET title=$2, description=$3, position=$4, status=$5, updated_at=NOW()
		WHERE id=$1
		RETURNING %s`, breakdownCols),
		params.ID, params.Title, params.Description, params.Position, params.Status,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.UpdateBreakdown: %w", err)
	}
	return b, nil
}

func (p *Postgres) DeleteBreakdown(ctx context.Context, id uuid.UUID) error {
	if _, err := p.pool.Exec(ctx, `DELETE FROM breakdowns WHERE id = $1`, id); err != nil {
		return fmt.Errorf("store.DeleteBreakdown: %w", err)
	}
	return nil
}
