// Package repos finds local git repositories and keeps them in step with their upstreams.
package repos

import (
	"context"
	"errors"
	"time"
)

type Commit struct {
	Hash    string    `json:"hash"`
	Subject string    `json:"subject"`
	Author  string    `json:"author"`
	Date    time.Time `json:"date"`
	URL     string    `json:"url,omitzero"`
}

type History struct {
	Unpushed []Commit `json:"unpushed"`
	Pushed   []Commit `json:"pushed"`
}

type Sync struct {
	Ahead  int `json:"ahead"`
	Behind int `json:"behind"`
}

type Remote struct {
	URL  string `json:"url"`
	Page string `json:"page,omitzero"`
}

type Tracking struct {
	Remote Remote `json:"remote"`
	// Sync is nil when the upstream branch is gone.
	Sync    *Sync   `json:"sync"`
	History History `json:"history"`
}

type Repo struct {
	Path string `json:"path"`
	// CommonDir is shared by the linked worktrees of one repository.
	CommonDir string   `json:"commonDir"`
	Branch    string   `json:"branch"`
	Upstream  string   `json:"upstream"`
	Tracking  Tracking `json:"tracking"`
}

type FetchResult struct {
	Tracking Tracking `json:"tracking"`
	Failure  string   `json:"failure,omitzero"`
}

type PullCommand string

const (
	Pull   PullCommand = "pull"
	Rebase PullCommand = "rebase"
)

type PullResult struct {
	Tracking Tracking `json:"tracking"`
	Added    int      `json:"added"`
	Failure  string   `json:"failure,omitzero"`
}

type Patch struct {
	// Body is the commit message below its subject.
	Body string `json:"body"`
	Diff string `json:"diff"`
}

type Service struct{}

var errUnported = errors.New("not ported yet")

// ChooseRoot returns an empty path when the user cancels.
func (s *Service) ChooseRoot(ctx context.Context, current string) (string, error) {
	return "", errUnported
}

func (s *Service) Scan(ctx context.Context, root string) ([]Repo, error) {
	return nil, errUnported
}

// Fetch reports a failed fetch in its result, since the tracking still applies.
func (s *Service) Fetch(ctx context.Context, path string) (FetchResult, error) {
	return FetchResult{}, errUnported
}

// Pull reports a failed pull in its result, since the tracking still applies.
func (s *Service) Pull(ctx context.Context, path string, command PullCommand) (PullResult, error) {
	return PullResult{}, errUnported
}

func (s *Service) Show(ctx context.Context, path, hash string) (Patch, error) {
	return Patch{}, errUnported
}
