package optimize

import (
	"context"

	"github.com/egoist/mygo"
)

type Status string

const (
	Applied     Status = "applied"
	Unchanged   Status = "unchanged"
	Skipped     Status = "skipped"
	Unavailable Status = "unavailable"
	Attention   Status = "attention"
	Failed      Status = "failed"
)

type Outcome struct {
	Status  Status `json:"status"`
	Message string `json:"message"`
	Review  Review `json:"review,omitzero"`
}

type Update struct {
	Optimization Optimization `json:"optimization"`
	Outcome      *Outcome     `json:"outcome,omitzero"`
}

type Service struct{}

func (s *Service) Tasks() []Task {
	all := make([]Task, len(tasks))
	for index, task := range tasks {
		all[index] = task.Task
		_, all[index].Privileged = task.work.(privileged)
	}

	return all
}

func (s *Service) Run(ctx context.Context, optimizations []Optimization, updates *mygo.Channel[Update]) error {
	return run(ctx, optimizations, func(update Update) { _ = updates.Send(update) })
}
