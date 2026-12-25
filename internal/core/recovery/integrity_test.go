package recovery

import (
	"encoding/base64"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core/authority"
)

func TestCorruptionBeforeConditionalRead(t *testing.T) {
	a := Access{Workspace: "workspace", Now: time.Now, Current: func() authority.Identity {
		return authority.Identity{WorkspaceID: "workspace", ActorID: "owner", Role: authority.Owner, ExpiresAt: time.Now().Add(time.Hour)}
	}}
	s := NewAssets(a.Workspace, "project", nil)
	s.files["id"] = file{meta: Attachment{ID: "id", ProjectID: "project", MediaType: "image/png", ByteLength: 1, SHA256: digest([]byte{1}), ETag: "tag"}, data: []byte{2}}
	if _, _, err := s.Read(a, "id", "tag"); !errors.Is(err, ErrChecksum) {
		t.Fatal(err)
	}
}

func TestRehashedBlobCorruption(t *testing.T) {
	raw, err := os.ReadFile("../../../api/compat/recovery.json")
	if err != nil {
		t.Fatal(err)
	}
	v, err := parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	payload := v.(map[string]any)["payload"].(map[string]any)
	blobs := payload["attachment_blobs"].([]any)
	blob := blobs[0].(map[string]any)
	blob["content_base64"] = base64.StdEncoding.EncodeToString(make([]byte, 95))
	// Even a new manifest cannot make mismatched original bytes valid.
	if _, _, err := manifest(payload, ""); err != nil {
		t.Fatal(err)
	}
	if err := checkImages(payload, nil); !errors.Is(err, ErrChecksum) {
		t.Fatal(err)
	}
	payload["attachment_blobs"] = []any{}
	if err := checkImages(payload, nil); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
}

func TestMalformedEnvelope(t *testing.T) {
	for _, s := range []string{`{"x":1,"x":2}`, `{"x":"\udc01"}`, `{"x":1}{}`, `["\ud800x"]`} {
		if _, err := parse([]byte(s)); err == nil {
			t.Fatal(s)
		}
	}
}

func TestCanonicalIntegerSpelling(t *testing.T) {
	for _, raw := range []string{"1e3", "1000.0", "1000"} {
		v, err := parse([]byte(raw))
		if err != nil {
			t.Fatal(err)
		}
		hash, err := hashValue(v)
		if err != nil || hash != digest([]byte("1000")) || integer(v) != 1000 {
			t.Fatal(raw)
		}
	}
	for _, raw := range []string{"1.5", "9007199254740992", "1e999"} {
		v, err := parse([]byte(raw))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := hashValue(v); err == nil || integer(v) != -1 {
			t.Fatal(raw)
		}
	}
}
