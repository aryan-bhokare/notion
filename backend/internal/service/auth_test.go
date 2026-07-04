// This is a black-box test: package name is service_test, not service.
// Why: we test only the exported API, the same way external callers use it.
// Using a fake in-memory repo means zero DB setup — the test runs in milliseconds.
package service_test

import (
	"context"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/aryan/notion/internal/domain"
	"github.com/aryan/notion/internal/service"
)

// --- fake in-memory UserRepository ---
// This satisfies domain.UserRepository without touching Postgres.
// Go concept — implicit interface satisfaction: fakeUserRepo has all three methods
// that domain.UserRepository requires, so it automatically satisfies the interface.

type fakeUserRepo struct {
	mu    sync.Mutex
	byID  map[uuid.UUID]*domain.User
	byEmail map[string]*domain.User
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{
		byID:    make(map[uuid.UUID]*domain.User),
		byEmail: make(map[string]*domain.User),
	}
}

func (r *fakeUserRepo) Create(_ context.Context, u *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[u.ID] = u
	r.byEmail[u.Email] = u
	return nil
}

func (r *fakeUserRepo) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.byEmail[email]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return u, nil
}

func (r *fakeUserRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return u, nil
}

// --- helpers ---

func newAuthService() *service.AuthService {
	return service.NewAuthService(newFakeUserRepo(), "test-secret", 72)
}

// --- tests ---

// Go concept — table-driven tests: instead of one function per case, we define
// a slice of test cases and loop. The test runner reports each case by name.
// This is the standard Go testing pattern in production codebases.

func TestRegister_Success(t *testing.T) {
	svc := newAuthService()
	result, err := svc.Register(context.Background(), service.RegisterInput{
		Email:    "alice@example.com",
		Password: "password123",
		Name:     "Alice",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Token == "" {
		t.Error("expected a non-empty token")
	}
	if result.User.Email != "alice@example.com" {
		t.Errorf("expected email alice@example.com, got %s", result.User.Email)
	}
	// Confirm the password is NOT stored in plain text.
	if result.User.PasswordHash == "password123" {
		t.Error("password must be hashed, not stored plain")
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	svc := newAuthService()
	input := service.RegisterInput{Email: "bob@example.com", Password: "pass", Name: "Bob"}

	if _, err := svc.Register(context.Background(), input); err != nil {
		t.Fatalf("first register failed: %v", err)
	}

	_, err := svc.Register(context.Background(), input)
	if err != domain.ErrEmailTaken {
		t.Errorf("expected ErrEmailTaken, got %v", err)
	}
}

func TestLogin_Success(t *testing.T) {
	svc := newAuthService()
	_, err := svc.Register(context.Background(), service.RegisterInput{
		Email: "carol@example.com", Password: "secret", Name: "Carol",
	})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	result, err := svc.Login(context.Background(), service.LoginInput{
		Email: "carol@example.com", Password: "secret",
	})
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if result.Token == "" {
		t.Error("expected a token")
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	svc := newAuthService()
	_, _ = svc.Register(context.Background(), service.RegisterInput{
		Email: "dave@example.com", Password: "correct", Name: "Dave",
	})

	_, err := svc.Login(context.Background(), service.LoginInput{
		Email: "dave@example.com", Password: "wrong",
	})
	if err != domain.ErrInvalidCredentials {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestLogin_UnknownEmail(t *testing.T) {
	svc := newAuthService()

	_, err := svc.Login(context.Background(), service.LoginInput{
		Email: "nobody@example.com", Password: "anything",
	})
	// Must NOT reveal whether the email exists — always ErrInvalidCredentials.
	if err != domain.ErrInvalidCredentials {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}
