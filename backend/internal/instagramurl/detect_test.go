package instagramurl

import "testing"

func TestDetect(t *testing.T) {
	valid := []string{"https://www.instagram.com/p/ABC123/", "https://instagram.com/reel/XYZ_9", "https://m.instagram.com/reels/REEL1/"}
	for _, raw := range valid { if _, ok := Detect(raw); !ok { t.Errorf("expected accepted: %s", raw) } }
	invalid := []string{"https://instagram.com.evil.test/p/ABC/", "https://evil.test/p/ABC/", "javascript:alert(1)", "https://instagram.com/accounts/login/", "https://user:pass@instagram.com/p/ABC/", "https://instagram.com:8443/p/ABC/"}
	for _, raw := range invalid { if _, ok := Detect(raw); ok { t.Errorf("expected rejected: %s", raw) } }
}
