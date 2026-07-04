package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/aryan/notion/internal/domain"
)

// writeJSON serialises v to JSON and writes it with the given status code.
// Centralising this means every handler formats responses consistently.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// decodeJSON reads the request body into v and returns an error if it fails.
// Limiting to 1 MB prevents a client from sending a huge body and exhausting memory.
func decodeJSON(r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20) // 1 MB
	return json.NewDecoder(r.Body).Decode(v)
}

// errorResponse is the standard error shape every endpoint returns.
type errorResponse struct {
	Error string `json:"error"`
}

// writeError maps domain errors to the right HTTP status codes.
// Handlers call this instead of writing status codes themselves —
// the mapping lives in one place, not scattered across every handler.
func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeJSON(w, http.StatusNotFound, errorResponse{Error: err.Error()})
	case errors.Is(err, domain.ErrEmailTaken):
		writeJSON(w, http.StatusConflict, errorResponse{Error: err.Error()})
	case errors.Is(err, domain.ErrInvalidCredentials):
		writeJSON(w, http.StatusUnauthorized, errorResponse{Error: err.Error()})
	case errors.Is(err, domain.ErrBadRequest):
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
	default:
		// Don't leak internal error details to the client.
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
	}
}
