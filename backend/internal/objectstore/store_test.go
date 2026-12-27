package objectstore

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalRoundTrip(t *testing.T) {
	store := Local{Root: t.TempDir()}
	payload := []byte("media-object")
	if err := store.Put(context.Background(), "tenant/2026/test.bin", bytes.NewReader(payload), int64(len(payload)), "application/octet-stream"); err != nil { t.Fatal(err) }
	reader, err := store.Open(context.Background(), "tenant/2026/test.bin")
	if err != nil { t.Fatal(err) }
	got, err := io.ReadAll(reader); _ = reader.Close()
	if err != nil { t.Fatal(err) }
	if !bytes.Equal(got, payload) { t.Fatalf("got %q, want %q", got, payload) }
	if err := store.Delete(context.Background(), "tenant/2026/test.bin"); err != nil { t.Fatal(err) }
	if _, err := os.Stat(filepath.Join(store.Root, "tenant", "2026", "test.bin")); !os.IsNotExist(err) { t.Fatalf("expected deleted object, got %v", err) }
}

func TestLocalRejectsPathTraversal(t *testing.T) {
	store := Local{Root: t.TempDir()}
	for _, key := range []string{"../outside", "/absolute", "a/../../outside"} {
		if _, err := store.Open(context.Background(), key); err == nil { t.Errorf("expected %q to be rejected", key) }
	}
}
