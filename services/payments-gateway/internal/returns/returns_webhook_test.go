package returns

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func sign(key, body []byte) string {
	m := hmac.New(sha256.New, key)
	m.Write(body)
	return hex.EncodeToString(m.Sum(nil))
}

func TestSignatureAccepted(t *testing.T) {
	key, body := []byte("k1"), []byte(`{"payoutId":"po_1"}`)
	if !ValidSignature(key, body, sign(key, body)) {
		t.Fatal("valid signature refused")
	}
}

func TestSignatureRefused(t *testing.T) {
	key, body := []byte("k1"), []byte(`{"payoutId":"po_1"}`)
	for _, h := range []string{"", "zz", sign([]byte("k2"), body)} {
		if ValidSignature(key, body, h) {
			t.Fatalf("signature %q accepted", h)
		}
	}
	if ValidSignature(nil, body, sign(nil, body)) {
		t.Fatal("empty key accepted")
	}
}
