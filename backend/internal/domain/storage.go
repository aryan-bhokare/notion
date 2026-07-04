package domain

import (
	"context"
	"time"
)

// FileStorage is the port for object storage (MinIO locally, S3 in prod).
//
// We use PRE-SIGNED uploads: the server never touches the file bytes.
// The client asks us for permission, we return a short-lived signed URL,
// and the browser PUTs the file straight to the storage backend.
// Why: uploading through the Go server would double the bandwidth and tie up
// a request goroutine for the whole transfer — the signed URL costs us ~nothing.
type FileStorage interface {
	// PresignUpload returns a URL the client can HTTP PUT the object to.
	// The signature embeds the key and expiry — the client can't upload
	// anywhere else or after the deadline.
	PresignUpload(ctx context.Context, key string, expiry time.Duration) (string, error)

	// PublicURL returns the stable, non-expiring URL where the object is
	// readable after upload. Stored in block properties, so it must not expire.
	PublicURL(key string) string
}
