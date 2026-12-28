// Package repos finds local git repositories and keeps them in step with their upstreams.
package repos

import (
	"context"
	"time"

	"github.com/egoist/mygo"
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

// ChooseRoot returns an empty path when the user cancels.
func (s *Service) ChooseRoot(ctx context.Context, current string) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:      mygo.CallerWindow(ctx),
		DefaultPath: current,
		Directory:   true,
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}

	return paths[0], nil
}
