package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/aryan/notion/internal/adapter/http/middleware"
	"github.com/aryan/notion/internal/service"
)

// BlockHandler handles the operations endpoint — every edit flows through here.
type BlockHandler struct {
	blocks *service.BlockService
}

func NewBlockHandler(blocks *service.BlockService) *BlockHandler {
	return &BlockHandler{blocks: blocks}
}

// operationRequest is the JSON body for POST /pages/{id}/operations.
// op_type tells us which operation to perform.
// payload is kept as raw JSON and decoded per-op inside BlockService.
type operationRequest struct {
	OpType  string          `json:"op_type"`
	Payload json.RawMessage `json:"payload"`
}

// ApplyOperation is POST /api/v1/pages/{pageID}/operations.
// Every block edit (insert, update, move, delete) goes through this single endpoint.
func (h *BlockHandler) ApplyOperation(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
		return
	}

	pageID, err := uuid.Parse(chi.URLParam(r, "pageID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid page id"})
		return
	}

	var req operationRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request body"})
		return
	}
	if req.OpType == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "op_type is required"})
		return
	}

	result, err := h.blocks.ApplyOperation(r.Context(), service.OperationInput{
		PageID:  pageID,
		OpType:  req.OpType,
		Payload: req.Payload,
		ActorID: userID,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"seq": result.Seq})
}
