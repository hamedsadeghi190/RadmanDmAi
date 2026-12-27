package objectstore

import "testing"

func TestValidS3Key(t *testing.T) {
	for _, key := range []string{"tenant/2026/file.jpg", "a-b/c_d.mp4"} {
		if err := validKey(key); err != nil { t.Errorf("expected %q to be accepted: %v", key, err) }
	}
	for _, key := range []string{"", "/absolute", "../escape", "a/../escape", "a//b", "a\\b"} {
		if err := validKey(key); err == nil { t.Errorf("expected %q to be rejected", key) }
	}
}
