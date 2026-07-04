package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/aryan/notion/internal/domain"
)

// PageService handles page creation, retrieval, and deletion.
type PageService struct {
	pages domain.PageRepository
}

func NewPageService(pages domain.PageRepository) *PageService {
	return &PageService{pages: pages}
}

// PageWithBlocks is what we return when loading a page — metadata + all blocks.
// The client builds the visual tree from the flat block list using parent_id + position.
type PageWithBlocks struct {
	Page   *domain.Page
	Blocks []*domain.Block
}

// Create makes a new empty page in a workspace.
func (s *PageService) Create(ctx context.Context, workspaceID, createdBy uuid.UUID, title string) (*domain.Page, error) {
	page := &domain.Page{
		ID:          uuid.New(),
		WorkspaceID: workspaceID,
		Title:       title,
		CreatedBy:   createdBy,
	}
	if err := s.pages.Create(ctx, page); err != nil {
		return nil, fmt.Errorf("create page: %w", err)
	}
	return page, nil
}

func (s *PageService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Page, error) {
	page, err := s.pages.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get page: %w", err)
	}
	return page, nil
}

func (s *PageService) ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]*domain.Page, error) {
	pages, err := s.pages.ListByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("list pages: %w", err)
	}
	return pages, nil
}

func (s *PageService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.pages.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete page: %w", err)
	}
	return nil
}
