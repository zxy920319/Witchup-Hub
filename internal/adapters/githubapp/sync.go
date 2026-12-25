package githubapp

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/zxy920319/WuMode-Hub/internal/core/repository"
	"strings"
	"time"
)

func SignedPull(secret, body []byte, signature string) (PRSource, error) {
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	if len(secret) < 32 || !hmac.Equal([]byte(signature), []byte("sha256="+hex.EncodeToString(mac.Sum(nil)))) {
		return PRSource{}, ErrDenied
	}
	var event struct {
		Repository RepoInfo
		Number     int64
		Pull       struct {
			Number int64
			Base   pullRef
		} `json:"pull_request"`
	}
	if json.Unmarshal(body, &event) != nil || event.Number < 1 || event.Pull.Number != event.Number || event.Pull.Base.Repo.ID != event.Repository.ID {
		return PRSource{}, ErrInvalid
	}
	src := PRSource{repository.Remote{ID: event.Repository.ID, FullName: event.Repository.FullName}, event.Number}
	if !src.Remote.Valid() {
		return PRSource{}, ErrInvalid
	}
	return src, nil
}

// Select recently updated PRs, never treating a list response as proof of merge.
func (a *App) Recent(ctx context.Context, remote repository.Remote, since time.Time, visit func(PRSource) error) error {
	if !remote.Valid() {
		return ErrInvalid
	}
	for page := 1; page <= 100; page++ {
		var pulls []Pull
		path := fmt.Sprintf("repos/%s/pulls?state=all&sort=updated&direction=desc&per_page=50&page=%d", remote.FullName, page)
		var err error
		if a.Selected(remote.ID) {
			err = a.get(ctx, remote.ID, path, &pulls)
		} else {
			err = public(ctx, path, &pulls)
		}
		if err != nil {
			return err
		}
		for _, pr := range pulls {
			if pr.Base.Repo.ID != remote.ID || !strings.EqualFold(pr.Base.Repo.FullName, remote.FullName) || pr.Updated.IsZero() || pr.Number < 1 {
				return ErrInvalid
			}
			if pr.Updated.Before(since) {
				return nil
			}
			if pr.MergedAt != nil {
				if err := visit(PRSource{remote, pr.Number}); err != nil {
					return err
				}
			}
		}
		if len(pulls) < 50 {
			return nil
		}
	}
	return ErrLimited
}
