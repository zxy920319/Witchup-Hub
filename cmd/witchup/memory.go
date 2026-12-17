package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
)

var memoryDenied = errors.New("Memory access unavailable: check project and device consent")

func (hub profile) memory(p profile, device uuid.UUID, action string, in io.Reader, out io.Writer) error {
	if p.Project != hub.Project || p.Origin != hub.Origin || p.Token == "" || p.Native == "" || !bytes.Equal(p.Roots, hub.Roots) {
		return memoryDenied
	}
	status, err := hub.call("status", remote.Request{})
	if err != nil {
		return err
	}
	var scope struct {
		Project uuid.UUID `json:"project_id"`
		Read    bool      `json:"memory_read"`
		Unified bool      `json:"unified_device"`
	}
	if json.Unmarshal(status.Context, &scope) != nil || scope.Project != p.Project || !scope.Read || !scope.Unified || status.Device.String() != p.Native || device != uuid.Nil && device != status.Device {
		return memoryDenied
	}
	client, err := p.httpsClient()
	if err != nil {
		return err
	}
	check, _ := json.Marshal(map[string]string{"Device": p.Native, "Project": p.Project.String()})
	data, err := p.memoryFetch(client, remote.Prefix+"memory-check", check)
	if err != nil {
		return err
	}
	var access struct{ Scope string }
	if json.Unmarshal(data, &access) != nil || access.Scope != "memory:read" {
		return memoryDenied
	}
	if action == "status" {
		return json.NewEncoder(out).Encode(map[string]any{"project_id": p.Project, "scope": access.Scope})
	}
	if action == "charter" {
		return p.readCharter(in, out, func(path string, body []byte) ([]byte, error) {
			return p.memoryFetch(client, "/api/memory/v1/"+path, body)
		})
	}
	path, body, err := p.memoryRequest(action, in)
	if err != nil {
		return err
	}
	data, err = p.memoryFetch(client, "/api/memory/v1/"+path, body)
	if err != nil {
		return err
	}
	_, err = out.Write(append(data, '\n'))
	return err
}

func (p profile) memoryRequest(action string, in io.Reader) (string, []byte, error) {
	id := p.Project.String()
	if action == "spaces" {
		return "projects/" + id + "/spaces", nil, nil
	}
	const limit = 1 << 20
	raw, err := io.ReadAll(io.LimitReader(in, limit+1))
	var fields map[string]json.RawMessage
	if err != nil || len(raw) > limit || json.Unmarshal(raw, &fields) != nil || fields == nil || fields["project_id"] != nil {
		return "", nil, invalid
	}
	switch action {
	case "graph", "search", "context", "ideas", "artifacts":
		fields["project_id"], _ = json.Marshal(id)
		body, err := json.Marshal(fields)
		return action, body, err
	case "document", "chunk":
		var key, snap string
		if json.Unmarshal(fields[action+"_id"], &key) != nil || key == "" || key == "." || key == ".." || strings.ContainsAny(key, "/\\") || json.Unmarshal(fields["snapshot"], &snap) != nil || snap == "" {
			return "", nil, invalid
		}
		q := url.Values{"project_id": {id}, "snapshot": {snap}}
		delete(fields, action+"_id")
		delete(fields, "snapshot")
		if b, ok := fields["include_shared"]; ok {
			if string(b) != "true" && string(b) != "false" {
				return "", nil, invalid
			}
			q.Set("include_shared", string(b))
			delete(fields, "include_shared")
		}
		if len(fields) > 0 {
			return "", nil, invalid
		}
		return action + "s/" + url.PathEscape(key) + "?" + q.Encode(), nil, nil
	}
	return "", nil, invalid
}

func (p profile) memoryFetch(client *http.Client, path string, body []byte) ([]byte, error) {
	method := "GET"
	if body != nil {
		method = "POST"
	}
	r, err := http.NewRequest(method, p.Origin+path, bytes.NewReader(body))
	if err != nil {
		return nil, invalid
	}
	r.Header.Set("Authorization", "Bearer "+p.Token)
	r.Header.Set("Origin", p.Origin)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Witchup-Version", remote.Version)
	res, err := client.Do(r)
	if err != nil {
		return nil, errors.New("Memory HTTPS connection failed")
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 401, 403, 404:
		return nil, memoryDenied
	case 409:
		if strings.HasSuffix(path, "/context") {
			return nil, errors.New("409: resolve published instruction conflict")
		}
		return nil, errors.New("409: repeat memory search for a current snapshot")
	case 503:
		return nil, errors.New("503: retry after Memory sync or publication recovers")
	case 200:
	default:
		return nil, fmt.Errorf("Memory HTTP %d", res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, remote.ResponseLimit+1))
	if err != nil || len(data) > remote.ResponseLimit || !json.Valid(data) || bytes.Contains(data, []byte(p.Token)) {
		return nil, invalid
	}
	return data, nil
}
