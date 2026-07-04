package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Page is the top-level document container. It owns a tree of blocks.
type Page struct {
	ID          uuid.UUID
	WorkspaceID uuid.UUID
	Title       string
	Icon        string
	CreatedBy   uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// PageRepository is the port for persisting pages.
type PageRepository interface {
	Create(ctx context.Context, page *Page) error
	GetByID(ctx context.Context, id uuid.UUID) (*Page, error)
	ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]*Page, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
