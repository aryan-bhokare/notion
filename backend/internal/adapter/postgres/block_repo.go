package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/google/uuid"

	"github.com/aryan/notion/internal/domain"
)

// BlockRepo implements domain.BlockRepository.
// Each write method does TWO things in one transaction:
//   1. mutates the blocks table (the materialized read-model)
//   2. appends to block_operations (the append-only write log)
//
// This guarantees the two are always in sync — if either fails, both roll back.
type BlockRepo struct {
	pool *pgxpool.Pool
}

func NewBlockRepo(pool *pgxpool.Pool) *BlockRepo {
	return &BlockRepo{pool: pool}
}

// nextSeq returns the next sequence number for a page within an open transaction.
// We use MAX(seq)+1 inside a transaction — safe for single-user Phase 2.
// Phase 4 will upgrade this to a proper per-page advisory lock for concurrent writes.
func nextSeq(ctx context.Context, tx pgx.Tx, pageID uuid.UUID) (int64, error) {
	var seq int64
	err := tx.QueryRow(ctx, `
		SELECT COALESCE(MAX(seq), 0) + 1 FROM block_operations WHERE page_id = $1
	`, pageID).Scan(&seq)
	if err != nil {
		return 0, fmt.Errorf("get next seq: %w", err)
	}
	return seq, nil
}

// appendOp inserts a row into block_operations within the current transaction.
func appendOp(ctx context.Context, tx pgx.Tx, pageID uuid.UUID, seq int64, opType string, payload any, actorID uuid.UUID) error {
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal op payload: %w", err)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO block_operations (page_id, seq, op_type, payload, actor_id)
		VALUES ($1, $2, $3, $4, $5)
	`, pageID, seq, opType, payloadJSON, actorID)
	return err
}

func (r *BlockRepo) Insert(ctx context.Context, b *domain.Block, actorID uuid.UUID) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Fetch workspace_id from the page (we don't require callers to supply it).
	var workspaceID uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT workspace_id FROM pages WHERE id = $1`, b.PageID).Scan(&workspaceID); err != nil {
		return 0, fmt.Errorf("get workspace_id: %w", err)
	}

	propsJSON, _ := json.Marshal(b.Properties)
	_, err = tx.Exec(ctx, `
		INSERT INTO blocks (id, workspace_id, page_id, parent_id, type, properties, position)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, b.ID, workspaceID, b.PageID, b.ParentID, string(b.Type), propsJSON, b.Position)
	if err != nil {
		return 0, fmt.Errorf("insert block row: %w", err)
	}

	seq, err := nextSeq(ctx, tx, b.PageID)
	if err != nil {
		return 0, err
	}
	if err := appendOp(ctx, tx, b.PageID, seq, domain.OpInsertBlock, map[string]any{
		"block_id": b.ID, "type": b.Type, "parent_id": b.ParentID, "position": b.Position, "properties": b.Properties,
	}, actorID); err != nil {
		return 0, fmt.Errorf("append op: %w", err)
	}

	return seq, tx.Commit(ctx)
}

func (r *BlockRepo) UpdateProperties(ctx context.Context, blockID uuid.UUID, props map[string]any, actorID uuid.UUID) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	propsJSON, _ := json.Marshal(props)
	var pageID uuid.UUID
	err = tx.QueryRow(ctx, `
		UPDATE blocks SET properties = $1, updated_at = NOW()
		WHERE id = $2 RETURNING page_id
	`, propsJSON, blockID).Scan(&pageID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, domain.ErrNotFound
		}
		return 0, fmt.Errorf("update properties: %w", err)
	}

	seq, err := nextSeq(ctx, tx, pageID)
	if err != nil {
		return 0, err
	}
	if err := appendOp(ctx, tx, pageID, seq, domain.OpUpdateBlockProperty, map[string]any{
		"block_id": blockID, "properties": props,
	}, actorID); err != nil {
		return 0, fmt.Errorf("append op: %w", err)
	}

	return seq, tx.Commit(ctx)
}

func (r *BlockRepo) UpdateType(ctx context.Context, blockID uuid.UUID, newType domain.BlockType, actorID uuid.UUID) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var pageID uuid.UUID
	err = tx.QueryRow(ctx, `
		UPDATE blocks SET type = $1, updated_at = NOW()
		WHERE id = $2 RETURNING page_id
	`, string(newType), blockID).Scan(&pageID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, domain.ErrNotFound
		}
		return 0, fmt.Errorf("update type: %w", err)
	}

	seq, err := nextSeq(ctx, tx, pageID)
	if err != nil {
		return 0, err
	}
	// Logged as update_block_property so the op log keeps one uniform vocabulary.
	if err := appendOp(ctx, tx, pageID, seq, domain.OpUpdateBlockProperty, map[string]any{
		"block_id": blockID, "property": "type", "value": newType,
	}, actorID); err != nil {
		return 0, fmt.Errorf("append op: %w", err)
	}

	return seq, tx.Commit(ctx)
}

func (r *BlockRepo) Move(ctx context.Context, blockID uuid.UUID, newParentID *uuid.UUID, newPosition float64, actorID uuid.UUID) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var pageID uuid.UUID
	err = tx.QueryRow(ctx, `
		UPDATE blocks SET parent_id = $1, position = $2, updated_at = NOW()
		WHERE id = $3 RETURNING page_id
	`, newParentID, newPosition, blockID).Scan(&pageID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, domain.ErrNotFound
		}
		return 0, fmt.Errorf("move block: %w", err)
	}

	seq, err := nextSeq(ctx, tx, pageID)
	if err != nil {
		return 0, err
	}
	if err := appendOp(ctx, tx, pageID, seq, domain.OpMoveBlock, map[string]any{
		"block_id": blockID, "new_parent_id": newParentID, "new_position": newPosition,
	}, actorID); err != nil {
		return 0, fmt.Errorf("append op: %w", err)
	}

	return seq, tx.Commit(ctx)
}

func (r *BlockRepo) Delete(ctx context.Context, blockID uuid.UUID, actorID uuid.UUID) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var pageID uuid.UUID
	err = tx.QueryRow(ctx, `DELETE FROM blocks WHERE id = $1 RETURNING page_id`, blockID).Scan(&pageID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, domain.ErrNotFound
		}
		return 0, fmt.Errorf("delete block: %w", err)
	}

	seq, err := nextSeq(ctx, tx, pageID)
	if err != nil {
		return 0, err
	}
	if err := appendOp(ctx, tx, pageID, seq, domain.OpDeleteBlock, map[string]any{
		"block_id": blockID,
	}, actorID); err != nil {
		return 0, fmt.Errorf("append op: %w", err)
	}

	return seq, tx.Commit(ctx)
}

func (r *BlockRepo) ListByPage(ctx context.Context, pageID uuid.UUID) ([]*domain.Block, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, workspace_id, page_id, parent_id, type, properties, position, created_at, updated_at
		FROM blocks WHERE page_id = $1 ORDER BY position ASC
	`, pageID)
	if err != nil {
		return nil, fmt.Errorf("list blocks: %w", err)
	}
	defer rows.Close()

	var result []*domain.Block
	for rows.Next() {
		b, err := scanBlock(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, b)
	}
	return result, rows.Err()
}

func (r *BlockRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Block, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, workspace_id, page_id, parent_id, type, properties, position, created_at, updated_at
		FROM blocks WHERE id = $1
	`, id)
	if err != nil {
		return nil, fmt.Errorf("query block: %w", err)
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, domain.ErrNotFound
	}
	return scanBlock(rows)
}

func (r *BlockRepo) MaxPositionInParent(ctx context.Context, pageID uuid.UUID, parentID *uuid.UUID) (float64, error) {
	var max float64
	var err error
	if parentID == nil {
		err = r.pool.QueryRow(ctx, `
			SELECT COALESCE(MAX(position), 0) FROM blocks
			WHERE page_id = $1 AND parent_id IS NULL
		`, pageID).Scan(&max)
	} else {
		err = r.pool.QueryRow(ctx, `
			SELECT COALESCE(MAX(position), 0) FROM blocks
			WHERE page_id = $1 AND parent_id = $2
		`, pageID, parentID).Scan(&max)
	}
	if err != nil {
		return 0, fmt.Errorf("max position: %w", err)
	}
	return max, nil
}

// scanBlock reads one block row. Shared by ListByPage and GetByID.
func scanBlock(rows pgx.Rows) (*domain.Block, error) {
	var b domain.Block
	var propsJSON []byte
	err := rows.Scan(
		&b.ID, &b.WorkspaceID, &b.PageID, &b.ParentID,
		&b.Type, &propsJSON, &b.Position, &b.CreatedAt, &b.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan block: %w", err)
	}
	if err := json.Unmarshal(propsJSON, &b.Properties); err != nil {
		return nil, fmt.Errorf("unmarshal properties: %w", err)
	}
	return &b, nil
}
