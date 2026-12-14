package githubapp

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestSignedPull(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 32)
	raw := []byte(`{"number":72,"repository":{"id":42,"full_name":"a/b"},"pull_request":{"number":72,"base":{"repo":{"id":42}}}}`)
	mac := hmac.New(sha256.New, key)
	mac.Write(raw)
	signature := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if s, e := SignedPull(key, raw, signature); e != nil || s.Remote.ID != 42 || s.Number != 72 {
		t.Fatal(s, e)
	}
	if _, e := SignedPull(key, append(raw, ' '), signature); e == nil {
		t.Fatal("altered payload")
	}
	if _, e := SignedPull(nil, raw, signature); e == nil {
		t.Fatal("missing secret")
	}
}
