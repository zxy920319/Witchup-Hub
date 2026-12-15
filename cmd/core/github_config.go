package main

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"github.com/zxy920319/witchup/internal/adapters/githubapp"
	"os"
	"strconv"
	"strings"
)

func configuredApp(path string) (*githubapp.App, error) {
	if path == "" {
		return nil, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, githubapp.ErrDenied
	}
	defer clear(raw)
	var cfg struct {
		ClientID     string
		Installation int64
		Repositories []int64
		Key          string
	}
	if json.Unmarshal(raw, &cfg) != nil {
		return nil, githubapp.ErrInvalid
	}
	block, _ := pem.Decode([]byte(cfg.Key))
	if block == nil {
		return nil, githubapp.ErrInvalid
	}
	defer clear(block.Bytes)
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		parsed, e := x509.ParsePKCS8PrivateKey(block.Bytes)
		if e != nil {
			return nil, githubapp.ErrInvalid
		}
		var ok bool
		key, ok = parsed.(*rsa.PrivateKey)
		if !ok {
			return nil, githubapp.ErrInvalid
		}
	}
	return githubapp.New(cfg.ClientID, cfg.Installation, key, cfg.Repositories)
}
func (s *ownerServer) lookupRepository(ctx context.Context, name string) (githubapp.RepoInfo, error) {
	if id, e := strconv.ParseInt(strings.TrimPrefix(name, "id:"), 10, 64); e == nil && id > 0 && s.github != nil {
		return s.github.Lookup(ctx, id)
	}
	return githubapp.LookupPublic(ctx, name)
}

func configuredMemory(app *githubapp.App, rawID, branch string) (*githubapp.MemorySource, error) {
	if rawID == "" && branch == "" {
		return nil, nil
	}
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id <= 0 {
		return nil, githubapp.ErrInvalid
	}
	return app.ConfigureMemory(id, branch)
}
