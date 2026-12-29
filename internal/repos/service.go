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
	Remote  Remote  `json:"remote"`
	Sync    *Sync   `json:"sync"`
	History History `json:"history"`
}

type Repo struct {
	Path      string   `json:"path"`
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
	FetchResult
	Added int `json:"added"`
}

type Patch struct {
	Body string `json:"body"`
	Diff string `json:"diff"`
}

type Service struct{}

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
