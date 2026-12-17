package main

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strings"
)

const charterID = "reference:witchup-collaboration"

// The caller obtains the expected commit from the authoritative branch,
// independently of the search index. Never fall back to a cached document.
func (p profile) readCharter(in io.Reader, out io.Writer, fetch func(string, []byte) ([]byte, error)) error {
	var request struct{ Commit string }
	raw, err := io.ReadAll(io.LimitReader(in, 1025))
	if err != nil || len(raw) > 1024 || json.Unmarshal(raw, &request) != nil || len(request.Commit) != 40 {
		return errors.New("provide the verified Memory branch head as commit")
	}
	if _, err := hex.DecodeString(request.Commit); err != nil {
		return invalid
	}
	path, body, err := p.memoryRequest("search", strings.NewReader(`{"query":"`+charterID+`","limit":5}`))
	if err != nil {
		return err
	}
	raw, err = fetch(path, body)
	if err != nil {
		return err
	}
	var search struct{ Commit, Snapshot string }
	if json.Unmarshal(raw, &search) != nil || search.Snapshot == "" {
		return invalid
	}
	if search.Commit != request.Commit {
		return errors.New("Memory index differs from expected commit; verify the branch and retry after sync")
	}
	// Resolve the stable ID directly. Never select a document by title or ranking.
	query, _ := json.Marshal(map[string]string{"snapshot": search.Snapshot, "document_id": charterID})
	path, body, err = p.memoryRequest("document", strings.NewReader(string(query)))
	if err != nil {
		return err
	}
	raw, err = fetch(path, body)
	if err != nil {
		return err
	}
	var doc struct {
		ID                         string `json:"document_id"`
		Commit, Snapshot, Markdown string
		Origin                     struct {
			Scope string
			Space string `json:"space_id"`
		}
	}
	if json.Unmarshal(raw, &doc) != nil || doc.Origin.Scope != "space" || doc.Origin.Space != "witchup" || doc.ID != charterID || doc.Commit != search.Commit || doc.Snapshot != search.Snapshot || strings.TrimSpace(doc.Markdown) == "" {
		return invalid
	}
	_, err = out.Write(append(raw, '\n'))
	return err
}
