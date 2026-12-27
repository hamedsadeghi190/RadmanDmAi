package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// VerifySignature validates Meta's HMAC-SHA256 signature over the exact raw body.
func VerifySignature(secret string, body []byte, header string) bool {
	if secret == "" || !strings.HasPrefix(header, "sha256=") { return false }
	provided, err := hex.DecodeString(strings.TrimPrefix(header, "sha256=")); if err != nil || len(provided) != sha256.Size { return false }
	mac := hmac.New(sha256.New, []byte(secret)); _, _ = mac.Write(body)
	return hmac.Equal(provided, mac.Sum(nil))
}
