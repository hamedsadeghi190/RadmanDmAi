package messages

import (
	"testing"
	"time"
)

func TestStreamCursorRoundTrip(t *testing.T) {
	createdAt := time.Date(2026, 12, 27, 10, 30, 45, 123456789, time.FixedZone("CET", 3600))
	id := "b9c9b8a0-4b72-4f2c-a0a5-62c7fce2a81d"
	encoded := encodeStreamCursor(streamCursor{CreatedAt: createdAt, ID: id})
	decoded, err := decodeStreamCursor(encoded)
	if err != nil {
		t.Fatalf("decodeStreamCursor() error = %v", err)
	}
	if decoded.ID != id {
		t.Fatalf("cursor ID = %q, want %q", decoded.ID, id)
	}
	if !decoded.CreatedAt.Equal(createdAt) {
		t.Fatalf("cursor timestamp = %s, want %s", decoded.CreatedAt, createdAt)
	}
}

func TestDecodeStreamCursorRejectsMalformedValues(t *testing.T) {
	for _, value := range []string{"", "not-base64", "dGltZXN0YW1wfG5vdC1hLXV1aWQ="} {
		if _, err := decodeStreamCursor(value); err == nil {
			t.Errorf("decodeStreamCursor(%q) expected an error", value)
		}
	}
}
