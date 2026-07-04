package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/google/uuid"

	"github.com/aryan/notion/internal/domain"
)

// WorkspaceRepo implements domain.WorkspaceRepository.
type WorkspaceRepo struct {
	pool *pgxpool.Pool
}

func NewWorkspaceRepo(pool *pgxpool.Pool) *WorkspaceRepo {
	return &WorkspaceRepo{pool: pool}
}

// Create inserts the workspace and the owner membership in a single transaction.
// Go concept — transactions: a transaction groups multiple SQL statements so they
// either ALL succeed or ALL fail. Here, if inserting the membership fails, the
// workspace insert is also rolled back — the DB stays consistent.
func (r *WorkspaceRepo) Create(ctx context.Context, ws *domain.Workspace, ownerID uuid.UUID) error {
	// Begin acquires a connection from the pool and starts a transaction.
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	// defer rollback: if we return an error anywhere below, the transaction is
	// rolled back. If we already committed it, Rollback is a no-op.
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO workspaces (id, name, created_by)
		VALUES ($1, $2, $3)
	`, ws.ID, ws.Name, ws.CreatedBy)
	if err != nil {
		return fmt.Errorf("insert workspace: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO memberships (workspace_id, user_id, role)
		VALUES ($1, $2, $3)
	`, ws.ID, ownerID, domain.RoleOwner)
	if err != nil {
		return fmt.Errorf("insert membership: %w", err)
	}

	// Commit makes both inserts permanent.
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

// ListByUserID returns workspaces the user belongs to along with their role.
func (r *WorkspaceRepo) ListByUserID(ctx context.Context, userID uuid.UUID) ([]domain.WorkspaceWithRole, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT w.id, w.name, w.created_by, w.created_at, m.role
		FROM workspaces w
		JOIN memberships m ON m.workspace_id = w.id
		WHERE m.user_id = $1
		ORDER BY w.created_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("query workspaces: %w", err)
	}
	defer rows.Close()

	var result []domain.WorkspaceWithRole
	for rows.Next() {
		var wwr domain.WorkspaceWithRole
		if err := rows.Scan(
			&wwr.ID, &wwr.Name, &wwr.CreatedBy, &wwr.CreatedAt, &wwr.Role,
		); err != nil {
			return nil, fmt.Errorf("scan workspace row: %w", err)
		}
		result = append(result, wwr)
	}
	return result, rows.Err()
}
