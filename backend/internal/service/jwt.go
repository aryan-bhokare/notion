// Package service contains use-cases — the "what the app does" layer.
// It calls domain repositories (interfaces) and never imports HTTP or Postgres.
package service

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// claims is the payload we embed inside the JWT token.
// We keep it minimal: just the user ID. Everything else can be fetched from DB.
type claims struct {
	UserID uuid.UUID `json:"uid"`
	// jwt.RegisteredClaims holds standard fields like ExpiresAt, IssuedAt.
	jwt.RegisteredClaims
}

// issueToken creates and signs a JWT for the given user.
// The token is signed with HMAC-SHA256 using the app's secret key.
func issueToken(userID uuid.UUID, secret string, expiryHours int) (string, error) {
	c := claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			// ExpiresAt tells the JWT library to reject this token after this time.
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expiryHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}
	return signed, nil
}

// ParseToken validates the token string and returns the embedded user ID.
// This is called by the auth middleware on every protected request.
func ParseToken(tokenStr, secret string) (uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &claims{}, func(t *jwt.Token) (any, error) {
		// Verify the signing method is what we expect — prevents algorithm-switching attacks.
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("parse token: %w", err)
	}

	c, ok := token.Claims.(*claims)
	if !ok || !token.Valid {
		return uuid.Nil, fmt.Errorf("invalid token claims")
	}

	return c.UserID, nil
}
