package optimize

import (
	"context"
	"errors"
	"slices"
	"syscall"
)

var needsFullDiskAccess = Outcome{Status: Skipped, Message: "Needs Full Disk Access in System Settings."}

func conclude(outcome Outcome, err error) *Outcome {
	switch {
	// Privacy protections refuse to open files under some folders with EPERM until the app has Full
	// Disk Access, unlike file permissions, which refuse with EACCES.
	case errors.Is(err, syscall.EPERM):
		outcome = needsFullDiskAccess
	case errors.Is(err, errDeclined):
		outcome = Outcome{Status: Skipped, Message: err.Error()}
	case err != nil:
		outcome = Outcome{Status: Failed, Message: err.Error()}
	}

	return &outcome
}

type choice[W work] struct {
	optimization Optimization
	work         W
}

func choose[W work](optimizations []Optimization) []choice[W] {
	var chosen []choice[W]

	for _, task := range tasks {
		if work, ok := task.work.(W); ok && slices.Contains(optimizations, task.Optimization) {
			chosen = append(chosen, choice[W]{optimization: task.Optimization, work: work})
		}
	}

	return chosen
}

func run(ctx context.Context, optimizations []Optimization, report func(Update)) error {
	if err := runPrivileged(ctx, choose[privileged](optimizations), report); err != nil {
		return err
	}

	for _, task := range choose[direct](optimizations) {
		if err := ctx.Err(); err != nil {
			return err
		}

		report(Update{Optimization: task.optimization})
		report(Update{Optimization: task.optimization, Outcome: conclude(task.work(ctx))})
	}

	return nil
}

func runPrivileged(ctx context.Context, chosen []choice[privileged], report func(Update)) error {
	for _, task := range chosen {
		report(Update{Optimization: task.optimization})
	}

	var (
		planned []Optimization
		plans   []plan
	)

	for _, task := range chosen {
		next, err := task.work(ctx)

		if plan, ok := next.(plan); ok {
			planned, plans = append(planned, task.optimization), append(plans, plan)
			continue
		}

		outcome, _ := next.(Outcome)
		report(Update{Optimization: task.optimization, Outcome: conclude(outcome, err)})
	}

	if err := ctx.Err(); err != nil || len(plans) == 0 {
		return err
	}

	exits, err := runAsRoot(context.WithoutCancel(ctx), plans)

	for i, optimization := range planned {
		outcome, err := Outcome{}, err
		if err == nil {
			outcome, err = plans[i].interpret(exits[i])
		}

		report(Update{Optimization: optimization, Outcome: conclude(outcome, err)})
	}

	return nil
}
