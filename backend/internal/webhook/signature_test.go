package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestVerifySignature(t *testing.T) {
	body := []byte(`{"object":"instagram"}`); secret := "test-secret"
	mac := hmac.New(sha256.New, []byte(secret)); _, _ = mac.Write(body)
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if !VerifySignature(secret, body, sig) { t.Fatal("expected valid signature") }
	if VerifySignature(secret, []byte(`{"object":"other"}`), sig) { t.Fatal("accepted modified body") }
	if VerifySignature("", body, sig) { t.Fatal("accepted empty secret") }
	if VerifySignature(secret, body, "") { t.Fatal("accepted missing signature") }
}
