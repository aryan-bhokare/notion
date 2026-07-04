// Package storage implements the domain.FileStorage port against MinIO.
// MinIO speaks the S3 API, so this same adapter works against AWS S3 in prod —
// only the endpoint/credentials change.
package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/aryan/notion/internal/config"
)

type MinIOStorage struct {
	client *minio.Client
	bucket string
	// scheme+endpoint for building public URLs (e.g. "http://localhost:9000")
	baseURL string
}

// NewMinIOStorage connects, creates the bucket if missing, and makes it
// public-READ. Why public read: image URLs live inside block properties and
// must never expire — presigned GET URLs would go dead after minutes.
// (Uploads still require a signature; only reading is open. For private docs
// later, the fix is a proxy/signed-GET endpoint, noted in PLAN.)
func NewMinIOStorage(ctx context.Context, cfg config.StorageConfig) (*MinIOStorage, error) {
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("minio client: %w", err)
	}

	exists, err := client.BucketExists(ctx, cfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("check bucket: %w", err)
	}
	if !exists {
		if err := client.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("create bucket: %w", err)
		}
	}

	// S3 bucket policy JSON: allow anonymous GetObject on everything in the bucket.
	policy := fmt.Sprintf(`{
		"Version": "2012-10-17",
		"Statement": [{
			"Effect": "Allow",
			"Principal": {"AWS": ["*"]},
			"Action": ["s3:GetObject"],
			"Resource": ["arn:aws:s3:::%s/*"]
		}]
	}`, cfg.Bucket)
	if err := client.SetBucketPolicy(ctx, cfg.Bucket, policy); err != nil {
		return nil, fmt.Errorf("set bucket policy: %w", err)
	}

	scheme := "http"
	if cfg.UseSSL {
		scheme = "https"
	}

	return &MinIOStorage{
		client:  client,
		bucket:  cfg.Bucket,
		baseURL: fmt.Sprintf("%s://%s", scheme, cfg.Endpoint),
	}, nil
}

func (s *MinIOStorage) PresignUpload(ctx context.Context, key string, expiry time.Duration) (string, error) {
	u, err := s.client.PresignedPutObject(ctx, s.bucket, key, expiry)
	if err != nil {
		return "", fmt.Errorf("presign upload: %w", err)
	}
	return u.String(), nil
}

func (s *MinIOStorage) PublicURL(key string) string {
	// Path-style URL: http://host:9000/<bucket>/<key> — MinIO's default addressing.
	return fmt.Sprintf("%s/%s/%s", s.baseURL, s.bucket, key)
}
