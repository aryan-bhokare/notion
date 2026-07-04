// Package domain contains the core types and rules of the application.
// Nothing in this package imports Postgres, HTTP, Redis, or any external library.
// Why: if the core logic can't be read without knowing the DB schema, the
// architecture has leaked. Domain should be understandable on its own.
// (context is Go stdlib — that's fine to import anywhere.)
package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// User represents a person who can log in and own workspaces.
type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string // bcrypt hash — never the raw password
	Name         string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// UserRepository is the interface (port) that any storage adapter must satisfy
// to persist and retrieve users.
//
// Go concept — interface: a list of method signatures. Any type that has all
// these methods automatically satisfies the interface — no "implements" keyword.
// This lets us swap Postgres for an in-memory fake in tests without changing
// a single line of business logic.
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
}
