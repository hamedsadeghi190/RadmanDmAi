package objectstore

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Store is the persistence boundary used by media ingestion and downloads.
type Store interface {
	Put(ctx context.Context, key string, source io.Reader, size int64, contentType string) error
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}

type Local struct{ Root string }

func (s Local) Put(ctx context.Context, key string, source io.Reader, _ int64, _ string) error {
	if err := ctx.Err(); err != nil { return err }
	dst, err := s.path(key); if err != nil { return err }
	if err = os.MkdirAll(filepath.Dir(dst), 0700); err != nil { return err }
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".object-*"); if err != nil { return err }
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err = io.Copy(tmp, source); err != nil { _ = tmp.Close(); return err }
	if err = tmp.Sync(); err != nil { _ = tmp.Close(); return err }
	if err = tmp.Close(); err != nil { return err }
	return os.Rename(tmpName, dst)
}

func (s Local) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil { return nil, err }
	p, err := s.path(key); if err != nil { return nil, err }
	return os.Open(p)
}

func (s Local) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil { return err }
	p, err := s.path(key); if err != nil { return err }
	err = os.Remove(p)
	if os.IsNotExist(err) { return nil }
	return err
}

func (s Local) path(key string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(key))
	if key == "" || clean == "." || filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("invalid storage key")
	}
	root := s.Root
	if root == "" { root = "/app/data/media" }
	rootAbs, err := filepath.Abs(root); if err != nil { return "", err }
	dst := filepath.Join(rootAbs, clean)
	rel, err := filepath.Rel(rootAbs, dst)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("storage key escaped local root")
	}
	return dst, nil
}
