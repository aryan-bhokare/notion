package domain

import "errors"

// Sentinel errors — named error values the service layer returns and the HTTP
// handler layer maps to status codes.
//
// Go concept — errors.New: creates a unique error value. You compare with
// errors.Is(err, ErrNotFound) — it checks the chain, so wrapped errors work too.
var (
	ErrNotFound           = errors.New("not found")
	ErrEmailTaken         = errors.New("email already in use")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrBadRequest         = errors.New("bad request") // validation failures → 400
)
