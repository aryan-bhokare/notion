package handler

import (
	"net/http"

	"github.com/aryan/notion/internal/adapter/http/middleware"
	"github.com/aryan/notion/internal/service"
)

// WorkspaceHandler exposes workspace creation and listing over HTTP.
type WorkspaceHandler struct {
	workspaces *service.WorkspaceService
}

func NewWorkspaceHandler(workspaces *service.WorkspaceService) *WorkspaceHandler {
	return &WorkspaceHandler{workspaces: workspaces}
}

type createWorkspaceRequest struct {
	Name string `json:"name"`
}

type workspaceJSON struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedBy string `json:"created_by"`
	CreatedAt string `json:"created_at"`
	Role      string `json:"role,omitempty"`
}

func (h *WorkspaceHandler) Create(w http.ResponseWriter, r *http.Request) {
	// Retrieve the user ID the auth middleware placed in the context.
	userID, ok := middleware.UserIDFromCtx(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
		return
	}

	var req createWorkspaceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request body"})
		return
	}
	if req.Name == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "name is required"})
		return
	}

	ws, err := h.workspaces.Create(r.Context(), req.Name, userID)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, workspaceJSON{
		ID:        ws.ID.String(),
		Name:      ws.Name,
		CreatedBy: ws.CreatedBy.String(),
		CreatedAt: ws.CreatedAt.String(),
	})
}

func (h *WorkspaceHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
		return
	}

	list, err := h.workspaces.ListForUser(r.Context(), userID)
	if err != nil {
		writeError(w, err)
		return
	}

	// Map domain types to JSON-safe response types.
	resp := make([]workspaceJSON, len(list))
	for i, wwr := range list {
		resp[i] = workspaceJSON{
			ID:        wwr.ID.String(),
			Name:      wwr.Name,
			CreatedBy: wwr.CreatedBy.String(),
			CreatedAt: wwr.CreatedAt.String(),
			Role:      string(wwr.Role),
		}
	}

	writeJSON(w, http.StatusOK, resp)
}
