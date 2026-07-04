package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/google/uuid"

	"github.com/aryan/notion/internal/domain"
)

// PageRepo implements domain.PageRepository.
type PageRepo struct {
	pool *pgxpool.Pool
}

func NewPageRepo(pool *pgxpool.Pool) *PageRepo {
	return &PageRepo{pool: pool}
}

func (r *PageRepo) Create(ctx context.Context, p *domain.Page) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO pages (id, workspace_id, title, icon, created_by)
		VALUES ($1, $2, $3, $4, $5)
	`, p.ID, p.WorkspaceID, p.Title, p.Icon, p.CreatedBy)
	if err != nil {
		return fmt.Errorf("insert page: %w", err)
	}
	return nil
}

func (r *PageRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Page, error) {
	var p domain.Page
	err := r.pool.QueryRow(ctx, `
		SELECT id, workspace_id, title, icon, created_by, created_at, updated_at
		FROM pages WHERE id = $1
	`, id).Scan(&p.ID, &p.WorkspaceID, &p.Title, &p.Icon, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("get page: %w", err)
	}
	return &p, nil
}

func (r *PageRepo) ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]*domain.Page, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, workspace_id, title, icon, created_by, created_at, updated_at
		FROM pages WHERE workspace_id = $1 ORDER BY created_at DESC
	`, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("query pages: %w", err)
	}
	defer rows.Close()

	var result []*domain.Page
	for rows.Next() {
		var p domain.Page
		if err := rows.Scan(&p.ID, &p.WorkspaceID, &p.Title, &p.Icon, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan page: %w", err)
		}
		result = append(result, &p)
	}
	return result, rows.Err()
}

func (r *PageRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM pages WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete page: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
