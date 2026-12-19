package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
)

// Only the explicitly selected live credential may receive new project slots.
func (p profile) syncAccess(dir string, device uuid.UUID, out io.Writer) error {
	status, err := p.call("status", remote.Request{})
	if err != nil {
		return err
	}
	var info struct {
		Unified bool `json:"unified_device"`
	}
	if json.Unmarshal(status.Context, &info) != nil || !info.Unified || !status.CodexDevice || status.Device == uuid.Nil || device != uuid.Nil && device != status.Device {
		return invalid
	}
	device = status.Device
	client, err := p.httpsClient()
	if err != nil {
		return err
	}
	body, _ := json.Marshal(map[string]uuid.UUID{"Device": device, "Project": p.Project})
	req, err := http.NewRequest("POST", p.Origin+remote.Prefix+"sync-access", bytes.NewReader(body))
	if err != nil {
		return invalid
	}
	req.Header.Set("Authorization", "Bearer "+p.Token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", p.Origin)
	req.Header.Set("Witchup-Version", remote.Version)
	res, err := client.Do(req)
	if err != nil {
		return errors.New("sync interrupted; check Hub access history before retrying")
	}
	defer res.Body.Close()
	if res.Header.Get("Witchup-Version") != remote.Version {
		return invalid
	}
	if res.StatusCode != 200 {
		return coreHTTPError(res.StatusCode)
	}
	var b bundle
	if json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&b) != nil || b.Device != device {
		return invalid
	}
	root := filepath.Join(dir, "Witchup")
	for id, secret := range b.Hub {
		if id == uuid.Nil || secret == "" || id == p.Project {
			return invalid
		}
		path := devicePath(filepath.Join(root, "projects", id.String()))
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			old, err := load(path)
			if err != nil || old.Origin != p.Origin || old.Project != id {
				return invalid
			}
			old.Native = p.Native
			if _, e := old.call("status", remote.Request{}); e != coreHTTPError(401) && e != coreHTTPError(403) {
				return errors.New("existing project slot preserved; check Hub grants")
			}
		}
		if err := save(path, profile{Origin: p.Origin, Project: id, Token: secret, Roots: p.Roots}); err != nil {
			return err
		}
	}
	for id, secret := range b.Memory {
		if id == uuid.Nil || secret == "" || id != p.Project && b.Hub[id] == "" {
			return invalid
		}
		path := filepath.Join(root, "products", "memory", id.String()+".dpapi")
		if old, e := load(path); e == nil && (old.Native != device.String() || old.Origin != p.Origin) {
			return invalid
		}
		if err := save(path, profile{Origin: p.Origin, Project: id, Token: secret, Native: device.String(), Roots: p.Roots}); err != nil {
			return err
		}
	}
	if b.Vault != "" {
		if err := save(filepath.Join(root, "products", "vault", device.String()+".dpapi"), profile{Origin: p.Origin, Token: b.Vault, Native: device.String(), Roots: p.Roots}); err != nil {
			return err
		}
	}
	return json.NewEncoder(out).Encode(map[string]any{"device_id": device, "projects": len(b.Hub), "memory": len(b.Memory), "vault": b.Vault != ""})
}
