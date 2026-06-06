package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/angeleon/starsbeyond/internal/model"
)

const skillCols = `id, project_id, name, body, created_at`

func scanSkill(s scanner) (*model.Skill, error) {
	var sk model.Skill
	err := s.Scan(&sk.ID, &sk.ProjectID, &sk.Name, &sk.Body, &sk.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &sk, nil
}

func (p *Postgres) ListSkills(ctx context.Context, projectID *uuid.UUID) ([]model.Skill, error) {
	var rows pgx.Rows
	var err error
	if projectID == nil {
		rows, err = p.pool.Query(ctx,
			`SELECT `+skillCols+` FROM skills WHERE project_id IS NULL ORDER BY name`)
	} else {
		rows, err = p.pool.Query(ctx,
			`SELECT `+skillCols+` FROM skills WHERE project_id = $1 ORDER BY name`, *projectID)
	}
	if err != nil {
		return nil, fmt.Errorf("store.ListSkills: %w", err)
	}
	defer rows.Close()
	var result []model.Skill
	for rows.Next() {
		sk, err := scanSkill(rows)
		if err != nil {
			return nil, fmt.Errorf("store.ListSkills scan: %w", err)
		}
		result = append(result, *sk)
	}
	return result, rows.Err()
}

func (p *Postgres) GetSkill(ctx context.Context, id uuid.UUID) (*model.Skill, error) {
	sk, err := scanSkill(p.pool.QueryRow(ctx,
		`SELECT `+skillCols+` FROM skills WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.GetSkill: %w", err)
	}
	return sk, nil
}

func (p *Postgres) CreateSkill(ctx context.Context, params CreateSkillParams) (*model.Skill, error) {
	sk, err := scanSkill(p.pool.QueryRow(ctx,
		`INSERT INTO skills (project_id, name, body)
		 VALUES ($1, $2, $3)
		 RETURNING `+skillCols,
		params.ProjectID, params.Name, params.Body))
	if err != nil {
		return nil, fmt.Errorf("store.CreateSkill: %w", err)
	}
	return sk, nil
}

func (p *Postgres) UpdateSkill(ctx context.Context, params UpdateSkillParams) (*model.Skill, error) {
	sk, err := scanSkill(p.pool.QueryRow(ctx,
		`UPDATE skills SET name = $2, body = $3
		 WHERE id = $1
		 RETURNING `+skillCols,
		params.ID, params.Name, params.Body))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store.UpdateSkill: %w", err)
	}
	return sk, nil
}

func (p *Postgres) DeleteSkill(ctx context.Context, id uuid.UUID) error {
	_, err := p.pool.Exec(ctx, `DELETE FROM skills WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("store.DeleteSkill: %w", err)
	}
	return nil
}
