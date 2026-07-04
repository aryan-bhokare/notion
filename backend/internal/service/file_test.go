package service_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/aryan/notion/internal/service"
)

// fakeStorage satisfies domain.FileStorage without any network.
type fakeStorage struct {
	lastKey string
}

func (f *fakeStorage) PresignUpload(_ context.Context, key string, _ time.Duration) (string, error) {
	f.lastKey = key
	return "http://fake/upload/" + key, nil
}

func (f *fakeStorage) PublicURL(key string) string {
	return "http://fake/files/" + key
}

func TestCreateUploadGrant_Image(t *testing.T) {
	storage := &fakeStorage{}
	svc := service.NewFileService(storage)

	grant, err := svc.CreateUploadGrant(context.Background(), "My Photo.PNG")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Key must be uuid + lowercased extension — the user's filename is dropped
	if !strings.HasSuffix(storage.lastKey, ".png") {
		t.Errorf("key should end in .png, got %q", storage.lastKey)
	}
	if strings.Contains(storage.lastKey, "Photo") {
		t.Errorf("key must not contain the original filename, got %q", storage.lastKey)
	}
	if grant.UploadURL == "" || grant.FileURL == "" {
		t.Error("grant must contain both URLs")
	}
	// The stable file URL must reference the same object the upload writes
	if !strings.HasSuffix(grant.FileURL, storage.lastKey) {
		t.Errorf("file URL %q doesn't match uploaded key %q", grant.FileURL, storage.lastKey)
	}
}

func TestCreateUploadGrant_RejectsNonImage(t *testing.T) {
	svc := service.NewFileService(&fakeStorage{})

	for _, name := range []string{"malware.exe", "doc.pdf", "noextension", ""} {
		if _, err := svc.CreateUploadGrant(context.Background(), name); err == nil {
			t.Errorf("expected error for %q, got nil", name)
		}
	}
}
