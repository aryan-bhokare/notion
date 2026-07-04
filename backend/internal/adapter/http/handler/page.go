package handler

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/aryan/notion/internal/adapter/http/middleware"
	"github.com/aryan/notion/internal/domain"
	"github.com/aryan/notion/internal/service"
)

// PageHandler handles page CRUD and loading pages with their blocks.
type PageHandler struct {
	pages  *service.PageService
	blocks *service.BlockService
}

func NewPageHandler(pages *service.PageService, blocks *service.BlockService) *PageHandler {
	return &PageHandler{pages: pages, blocks: blocks}
}

type pageJSON struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	Title       string    `json:"title"`
	Icon        string    `json:"icon"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
}

type blockJSON struct {
	ID         string         `json:"id"`
	PageID     string         `json:"page_id"`
	ParentID   *string        `json:"parent_id"`
	Type       string         `json:"type"`
	Properties map[string]any `json:"properties"`
	Position   float64        `json:"position"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

func toPageJSON(p *domain.Page) pageJSON {
	return pageJSON{
		ID:          p.ID.String(),
		WorkspaceID: p.WorkspaceID.String(),
		Title:       p.Title,
		Icon:        p.Icon,
		CreatedBy:   p.CreatedBy.String(),
		CreatedAt:   p.CreatedAt,
	}
}

func toBlockJSON(b *domain.Block) blockJSON {
	bj := blockJSON{
		ID:         b.ID.String(),
		PageID:     b.PageID.String(),
		Type:       string(b.Type),
		Properties: b.Properties,
		Position:   b.Position,
		CreatedAt:  b.CreatedAt,
		UpdatedAt:  b.UpdatedAt,
	}
	if b.ParentID != nil {
		s := b.ParentID.String()
		bj.ParentID = &s
	}
	return bj
}

func (h *PageHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
		return
	}

	workspaceID, err := uuid.Parse(chi.URLParam(r, "workspaceID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid workspace id"})
		return
	}

	var req struct {
		Title string `json:"title"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request body"})
		return
	}

	page, err := h.pages.Create(r.Context(), workspaceID, userID, req.Title)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toPageJSON(page))
}

func (h *PageHandler) List(w http.ResponseWriter, r *http.Request) {
	workspaceID, err := uuid.Parse(chi.URLParam(r, "workspaceID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid workspace id"})
		return
	}

	pages, err := h.pages.ListByWorkspace(r.Context(), workspaceID)
	if err != nil {
		writeError(w, err)
		return
	}

	resp := make([]pageJSON, len(pages))
	for i, p := range pages {
		resp[i] = toPageJSON(p)
	}
	writeJSON(w, http.StatusOK, resp)
}

// Get returns the page metadata plus all its blocks in a flat array.
// The client reconstructs the visual tree from parent_id + position.
func (h *PageHandler) Get(w http.ResponseWriter, r *http.Request) {
	pageID, err := uuid.Parse(chi.URLParam(r, "pageID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid page id"})
		return
	}

	page, err := h.pages.GetByID(r.Context(), pageID)
	if err != nil {
		writeError(w, err)
		return
	}

	blocks, err := h.blocks.LoadPage(r.Context(), pageID)
	if err != nil {
		writeError(w, err)
		return
	}

	blockList := make([]blockJSON, len(blocks))
	for i, b := range blocks {
		blockList[i] = toBlockJSON(b)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"page":   toPageJSON(page),
		"blocks": blockList,
	})
}

func (h *PageHandler) Delete(w http.ResponseWriter, r *http.Request) {
	pageID, err := uuid.Parse(chi.URLParam(r, "pageID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid page id"})
		return
	}
	if err := h.pages.Delete(r.Context(), pageID); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
