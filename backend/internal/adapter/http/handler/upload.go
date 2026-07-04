package handler

import (
	"net/http"

	"github.com/aryan/notion/internal/service"
)

// UploadHandler grants presigned upload URLs. The actual file bytes go
// straight from the browser to MinIO/S3 — never through this server.
type UploadHandler struct {
	files *service.FileService
}

func NewUploadHandler(files *service.FileService) *UploadHandler {
	return &UploadHandler{files: files}
}

type createUploadRequest struct {
	Filename string `json:"filename"`
}

type createUploadResponse struct {
	UploadURL string `json:"upload_url"`
	FileURL   string `json:"file_url"`
}

// Create handles POST /api/v1/uploads.
func (h *UploadHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createUploadRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON body"})
		return
	}

	grant, err := h.files.CreateUploadGrant(r.Context(), req.Filename)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, createUploadResponse{
		UploadURL: grant.UploadURL,
		FileURL:   grant.FileURL,
	})
}
