package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Role controls what a member can do inside a workspace.
type Role string

const (
	RoleOwner  Role = "owner"
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

// Workspace is the top-level container — like a Notion workspace.
// Every page and block will live inside a workspace.
type Workspace struct {
	ID        uuid.UUID
	Name      string
	CreatedBy uuid.UUID
	CreatedAt time.Time
}

// Membership records that a user belongs to a workspace at a given role.
type Membership struct {
	WorkspaceID uuid.UUID
	UserID      uuid.UUID
	Role        Role
	CreatedAt   time.Time
}

// WorkspaceWithRole is what we return to a user listing their workspaces —
// they need to know their own role in each one.
type WorkspaceWithRole struct {
	Workspace
	Role Role
}

// WorkspaceRepository is the port for persisting workspaces and memberships.
type WorkspaceRepository interface {
	// Create inserts the workspace AND the owner membership in one transaction.
	Create(ctx context.Context, ws *Workspace, ownerID uuid.UUID) error
	ListByUserID(ctx context.Context, userID uuid.UUID) ([]WorkspaceWithRole, error)
}
