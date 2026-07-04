// Package middleware contains HTTP middleware functions.
// Middleware wraps a handler: it runs before/after, then calls the next handler.
// Go concept — http.Handler chain: each middleware is a function that takes the
// next handler and returns a new handler. chi's r.Use() wires them in order.
package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/aryan/notion/internal/service"
)

// ctxKey is an unexported type for context keys in this package.
// Using a custom type (not just a string) prevents key collisions with other
// packages that also store values in the context.
type ctxKey string

const userIDKey ctxKey = "userID"

// Authenticate validates the JWT from the Authorization header and puts the
// user ID into the request context. Returns 401 if the token is missing or invalid.
func Authenticate(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Tokens arrive as: Authorization: Bearer <token>
			header := r.Header.Get("Authorization")
			if header == "" {
				http.Error(w, "missing authorization header", http.StatusUnauthorized)
				return
			}

			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, "authorization header must be: Bearer <token>", http.StatusUnauthorized)
				return
			}

			userID, err := service.ParseToken(parts[1], jwtSecret)
			if err != nil {
				http.Error(w, "invalid or expired token", http.StatusUnauthorized)
				return
			}

			// Store the user ID in the request context so downstream handlers
			// can retrieve it without re-parsing the token.
			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserIDFromCtx extracts the user ID that Authenticate placed in the context.
// Returns uuid.Nil, false if the middleware wasn't applied (shouldn't happen on
// protected routes, but safe to check).
func UserIDFromCtx(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(userIDKey).(uuid.UUID)
	return id, ok
}
