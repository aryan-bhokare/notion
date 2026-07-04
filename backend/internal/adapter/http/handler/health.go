// Package handler contains HTTP handler structs — one per feature area.
// A handler's job is thin: parse the request, call a service, write the response.
// Business logic never lives here.
package handler

import (
	"encoding/json"
	"net/http"
	"time"
)

// HealthHandler handles the /healthz endpoint.
// Why a struct instead of a plain function: it lets us inject dependencies
// (like a DB ping) later without changing the router wiring.
type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// healthResponse is the JSON shape we return. Keeping it as a typed struct
// means the compiler catches typos in field names.
type healthResponse struct {
	Status string `json:"status"`
	Time   string `json:"time"`
}

func (h *HealthHandler) Handle(w http.ResponseWriter, r *http.Request) {
	// Go tip: json.NewEncoder writes directly to the ResponseWriter (no intermediate
	// []byte allocation), which is more efficient than json.Marshal + w.Write.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(healthResponse{
		Status: "ok",
		Time:   time.Now().UTC().Format(time.RFC3339),
	})
}
