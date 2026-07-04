package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/aryan/notion/internal/domain"
)

// WorkspaceService handles workspace creation and listing.
type WorkspaceService struct {
	workspaces domain.WorkspaceRepository
}

func NewWorkspaceService(workspaces domain.WorkspaceRepository) *WorkspaceService {
	return &WorkspaceService{workspaces: workspaces}
}

// Create makes a new workspace and adds the caller as owner.
// The repo implementation does both in one DB transaction.
func (s *WorkspaceService) Create(ctx context.Context, name string, ownerID uuid.UUID) (*domain.Workspace, error) {
	ws := &domain.Workspace{
		ID:        uuid.New(),
		Name:      name,
		CreatedBy: ownerID,
	}

	if err := s.workspaces.Create(ctx, ws, ownerID); err != nil {
		return nil, fmt.Errorf("create workspace: %w", err)
	}

	return ws, nil
}

// ListForUser returns all workspaces the user is a member of, with their role.
func (s *WorkspaceService) ListForUser(ctx context.Context, userID uuid.UUID) ([]domain.WorkspaceWithRole, error) {
	wss, err := s.workspaces.ListByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list workspaces: %w", err)
	}
	return wss, nil
}
