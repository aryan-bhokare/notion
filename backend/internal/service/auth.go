package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/aryan/notion/internal/domain"
)

// AuthService handles registration and login.
// It only knows about domain types and interfaces — not Postgres or HTTP.
type AuthService struct {
	users       domain.UserRepository
	jwtSecret   string
	jwtExpHours int
}

func NewAuthService(users domain.UserRepository, jwtSecret string, jwtExpHours int) *AuthService {
	return &AuthService{users: users, jwtSecret: jwtSecret, jwtExpHours: jwtExpHours}
}

// RegisterInput is the data needed to create a new account.
// Keeping input/output types in the service layer separates API shape from domain shape.
type RegisterInput struct {
	Email    string
	Password string
	Name     string
}

// AuthResult is returned after a successful register or login.
type AuthResult struct {
	Token string
	User  *domain.User
}

// Register creates a new user account and returns a JWT.
func (s *AuthService) Register(ctx context.Context, input RegisterInput) (*AuthResult, error) {
	// Check if the email is already taken before trying to insert.
	// GetByEmail returns ErrNotFound when no user exists — that's the happy path here.
	existing, err := s.users.GetByEmail(ctx, input.Email)
	if err != nil && err != domain.ErrNotFound {
		return nil, fmt.Errorf("check email: %w", err)
	}
	if existing != nil {
		return nil, domain.ErrEmailTaken
	}

	// bcrypt hashes the password with a random salt so two identical passwords
	// produce different hashes. Cost 12 is a good balance of security and speed.
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), 12)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &domain.User{
		ID:           uuid.New(),
		Email:        input.Email,
		PasswordHash: string(hash),
		Name:         input.Name,
	}

	if err := s.users.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	token, err := issueToken(user.ID, s.jwtSecret, s.jwtExpHours)
	if err != nil {
		return nil, fmt.Errorf("issue token: %w", err)
	}

	return &AuthResult{Token: token, User: user}, nil
}

// LoginInput is the data needed to authenticate.
type LoginInput struct {
	Email    string
	Password string
}

// Login verifies credentials and returns a fresh JWT.
func (s *AuthService) Login(ctx context.Context, input LoginInput) (*AuthResult, error) {
	user, err := s.users.GetByEmail(ctx, input.Email)
	if err != nil {
		// Map ErrNotFound → ErrInvalidCredentials so we don't reveal whether
		// an email exists in the system (a security best practice).
		if err == domain.ErrNotFound {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, fmt.Errorf("get user: %w", err)
	}

	// bcrypt.CompareHashAndPassword returns an error if the password is wrong.
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	token, err := issueToken(user.ID, s.jwtSecret, s.jwtExpHours)
	if err != nil {
		return nil, fmt.Errorf("issue token: %w", err)
	}

	return &AuthResult{Token: token, User: user}, nil
}
