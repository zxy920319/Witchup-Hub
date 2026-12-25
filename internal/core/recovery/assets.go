// Package recovery implements M1 contracts over trusted, server-resolved
// identities, project bindings and codec adapters. It has no production store.
package recovery

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"sync"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core/authority"
	"github.com/zxy920319/WuMode-Hub/internal/core/requirements"
)

var (
	ErrDenied   = errors.New("FORBIDDEN")
	ErrInvalid  = errors.New("VALIDATION_FAILED")
	ErrLimit    = errors.New("LIMIT_EXCEEDED")
	ErrChecksum = errors.New("CHECKSUM_MISMATCH")
	ErrConflict = errors.New("IDEMPOTENCY_CONFLICT")
	ErrNotEmpty = errors.New("IMPORT_NOT_EMPTY")
)

// Access is resolved anew for each call, including retries. The clock and
// verifier belong to the server so long operations can recheck revocation.
type Access struct {
	Workspace string
	Current   func() authority.Identity
	Now       func() time.Time
}

func (a Access) allow(project string, scope authority.Scope) (authority.Identity, error) {
	if a.Current == nil || a.Now == nil {
		return authority.Identity{}, ErrDenied
	}
	id := a.Current()
	if authority.Decide(id, authority.Operation{WorkspaceID: a.Workspace, ProjectID: project, Scope: scope}, a.Now()) != authority.Allowed {
		return authority.Identity{}, ErrDenied
	}
	return id, nil
}

// Owner returns the currently authorized owner for private adapter operations.
func (a Access) Owner() (string, error) {
	id, err := a.allow("", authority.OwnerOnly)
	return id.ActorID, err
}

func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

const MaxBytes = 10 << 20

type Dimensions struct{ Width, Height, Frames int }

// Decoder must fully decode all frames, reject MIME mismatches and enforce
// pixel and frame limits before allocating decoded output.
type Decoder func(media string, data []byte) (Dimensions, error)
type Attachment struct {
	ID, ProjectID, MediaType, SHA256, ETag string
	ByteLength                             int
	Dimensions
	CreatedAt time.Time
}
type file struct {
	meta Attachment
	data []byte
}
type uploadKey struct{ actor, key string }
type Assets struct {
	mu                 sync.Mutex
	workspace, project string
	decode             Decoder
	files              map[string]file
	uploads            map[uploadKey]string
}

func NewAssets(workspace, project string, decode Decoder) *Assets {
	return &Assets{workspace: workspace, project: project, decode: decode, files: map[string]file{}, uploads: map[uploadKey]string{}}
}
func (s *Assets) access(a Access, scope authority.Scope) (authority.Identity, error) {
	if s.workspace != a.Workspace || s.project == "" {
		return authority.Identity{}, ErrDenied
	}
	return a.allow(s.project, scope)
}

// Limit concurrent native decodes across uploads and logical recovery.
var decoding = make(chan struct{}, 2)
var ErrDecodeBusy = errors.New("IMAGE_DECODE_BUSY")

func inspect(decode Decoder, media string, b []byte) (Dimensions, error) {
	if len(b) > MaxBytes {
		return Dimensions{}, ErrLimit
	}
	if decode == nil || len(b) == 0 || (media != "image/png" && media != "image/jpeg" && media != "image/webp") {
		return Dimensions{}, ErrInvalid
	}
	select {
	case decoding <- struct{}{}:
		defer func() { <-decoding }()
	default:
		return Dimensions{}, ErrDecodeBusy
	}
	d, err := decode(media, bytes.Clone(b))
	if err != nil {
		return Dimensions{}, err
	}
	if d.Width < 1 || d.Height < 1 || d.Frames < 1 || d.Frames > 100 || d.Width > 20000000/d.Height/d.Frames || media != "image/webp" && d.Frames != 1 {
		return Dimensions{}, ErrInvalid
	}
	return d, nil
}

// Upload retains the original encoded bytes. The caller allocates id and
// supplies the project's archive state under its write transaction.
func (s *Assets) Upload(a Access, id, key, media string, data []byte, archived bool) (Attachment, error) {
	actor, err := s.access(a, authority.OwnerOnly)
	if err != nil {
		return Attachment{}, err
	}
	if archived {
		return Attachment{}, requirements.ErrArchived
	}
	if id == "" || !uuid.MatchString(key) {
		return Attachment{}, ErrInvalid
	}
	dims, err := inspect(s.decode, media, data)
	if err != nil {
		return Attachment{}, err
	}
	hash := digest(data)
	s.mu.Lock()
	defer s.mu.Unlock()
	current, err := s.access(a, authority.OwnerOnly)
	if err != nil || current.ActorID != actor.ActorID {
		return Attachment{}, ErrDenied
	}
	k := uploadKey{actor.ActorID, key}
	if old, ok := s.uploads[k]; ok {
		m := s.files[old].meta
		if m.SHA256 != hash || m.MediaType != media {
			return Attachment{}, ErrConflict
		}
		return m, nil
	}
	if _, ok := s.files[id]; ok {
		return Attachment{}, ErrConflict
	}
	if len(s.files) >= 1000 {
		return Attachment{}, ErrLimit
	}
	m := Attachment{ID: id, ProjectID: s.project, MediaType: media, SHA256: hash, ByteLength: len(data), Dimensions: dims, ETag: fmt.Sprintf("\"attachment-%s-v1\"", id), CreatedAt: a.Now().UTC()}
	s.files[id] = file{m, bytes.Clone(data)}
	s.uploads[k] = id
	return m, nil
}

func (s *Assets) Read(a Access, id, ifNoneMatch string) (Attachment, []byte, error) {
	if _, err := s.access(a, authority.OwnerOnly); err != nil {
		return Attachment{}, nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f, ok := s.files[id]
	if !ok {
		return Attachment{}, nil, requirements.ErrNotFound
	}
	m := f.meta
	if m.ID != id || m.ProjectID != s.project || len(f.data) != m.ByteLength || digest(f.data) != m.SHA256 || (m.MediaType != "image/png" && m.MediaType != "image/jpeg" && m.MediaType != "image/webp") {
		return Attachment{}, nil, ErrChecksum
	}
	for tag := range strings.SplitSeq(ifNoneMatch, ",") {
		tag = strings.TrimSpace(tag)
		if tag == "*" || strings.TrimPrefix(tag, "W/") == m.ETag {
			return m, nil, nil
		}
	}
	return m, bytes.Clone(f.data), nil
}

type Observation struct {
	Found    bool
	Size     int64
	Modified time.Time
}

// Directory is returned by a trusted resolver for a live grant. Inspect must
// enforce root containment including links, and return an empty observation for missing files.
type Directory struct {
	ProjectID, SessionID string
	Inspect              func(relative string) (Observation, error)
}
type Grants func(id string) (Directory, bool)

func (g Directory) permits(actor authority.Identity, project string) bool {
	return g.Inspect != nil && g.ProjectID == project && (actor.Role == authority.Owner || g.SessionID == "" || g.SessionID == actor.SessionID)
}

func (s *Assets) SaveReference(a Access, p *requirements.Project, r requirements.Reference, expected uint64, grants Grants) (requirements.Reference, error) {
	actor, err := s.access(a, authority.PlanWrite)
	if err != nil {
		return requirements.Reference{}, err
	}
	if p == nil || p.InstructionsID() != s.project {
		return requirements.Reference{}, ErrDenied
	}
	r.CheckedAt, r.SourceByteLength, r.SourceModifiedAt = nil, nil, nil
	validate := func() error {
		switch {
		case r.DirectoryGrantID != "":
			path := strings.ReplaceAll(r.RelativePath, "\\", "/")
			if r.AttachmentID != "" || !fs.ValidPath(path) || path == "." || strings.ContainsAny(path, ":\x00") {
				return ErrInvalid
			}
			if grants == nil {
				return ErrDenied
			}
			g, ok := grants(r.DirectoryGrantID)
			if !ok || !g.permits(actor, s.project) {
				return ErrDenied
			}
			observed, err := g.Inspect(path)
			if err != nil {
				return ErrDenied
			}
			checked := a.Now().UTC()
			r.CheckedAt = &checked
			if observed.Found {
				if observed.Modified.IsZero() || observed.Size < 0 {
					return ErrInvalid
				}
				modified := observed.Modified.UTC()
				r.SourceByteLength = &observed.Size
				r.SourceModifiedAt = &modified
				r.Availability = "available"
			} else {
				r.Availability = "missing"
			}
		case r.RelativePath != "":
			return ErrInvalid
		case r.AttachmentID != "":
			s.mu.Lock()
			_, exists := s.files[r.AttachmentID]
			s.mu.Unlock()
			if !exists {
				return requirements.ErrNotFound
			}
			r.Availability = "available"
		default:
			r.Availability = "reference_only"
		}
		return nil
	}
	if err := validate(); err != nil {
		return requirements.Reference{}, err
	}
	return p.SaveLinkedReference(r, expected, func(project string, ref requirements.Reference) error {
		current, err := s.access(a, authority.PlanWrite)
		if err != nil || current.ActorID != actor.ActorID || current.SessionID != actor.SessionID {
			return ErrDenied
		}
		if ref.DirectoryGrantID != "" {
			g, ok := grants(ref.DirectoryGrantID)
			if !ok || !g.permits(current, project) {
				return ErrDenied
			}
		}
		return nil
	})
}

func (s *Assets) Reference(a Access, p *requirements.Project, id string) (requirements.Reference, error) {
	if _, err := s.access(a, authority.Read); err != nil || p == nil || p.InstructionsID() != s.project {
		return requirements.Reference{}, ErrDenied
	}
	return p.Reference(id)
}
