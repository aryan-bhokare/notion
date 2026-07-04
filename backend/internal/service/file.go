package service

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/aryan/notion/internal/domain"
)

// How long a presigned upload URL stays valid. Short on purpose — the client
// requests it and PUTs immediately; a leaked URL goes stale fast.
const uploadExpiry = 15 * time.Minute

// Extensions we'll hand out upload URLs for. Images only for now — this is the
// image block's backend. Widen when file/attachment blocks arrive.
var allowedExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".svg": true,
}

// FileService creates upload grants. It never sees file bytes — see the
// domain.FileStorage comment for why uploads are presigned.
type FileService struct {
	storage domain.FileStorage
}

func NewFileService(storage domain.FileStorage) *FileService {
	return &FileService{storage: storage}
}

// UploadGrant is what the client needs to upload one file and reference it.
type UploadGrant struct {
	UploadURL string // PUT the file bytes here (expires)
	FileURL   string // stable URL to store in the block's properties
}

// CreateUploadGrant validates the filename and returns a presigned upload URL
// plus the permanent public URL for the object.
func (s *FileService) CreateUploadGrant(ctx context.Context, filename string) (*UploadGrant, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	if !allowedExts[ext] {
		return nil, fmt.Errorf("%w: file type %q not allowed", domain.ErrBadRequest, ext)
	}

	// Key = random UUID + original extension. The UUID prevents collisions and
	// path-guessing; we deliberately drop the user's filename (it's untrusted
	// input — could contain "../", control chars, or be absurdly long).
	key := uuid.New().String() + ext

	uploadURL, err := s.storage.PresignUpload(ctx, key, uploadExpiry)
	if err != nil {
		return nil, fmt.Errorf("presign upload: %w", err)
	}

	return &UploadGrant{
		UploadURL: uploadURL,
		FileURL:   s.storage.PublicURL(key),
	}, nil
}
