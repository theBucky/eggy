package optimize

import (
	"context"
	"errors"
	"syscall"
)

var tasks = map[Optimization]func(context.Context) (Update, error){
	SavedStates:     savedStates,
	Preferences:     preferences,
	AppDatabases:    appDatabases,
	LoginItems:      loginItems,
	LaunchAgents:    launchAgents,
	QuickLook:       quickLook,
	SharedFileLists: sharedFileLists,
	NetworkVolumes:  networkVolumes,
	Notifications:   notifications,
	Quarantine:      quarantine,
}

// Each returns the plan it needs root for, or its outcome when there is nothing to do.
var rootTasks = map[Optimization]func(context.Context) (*plan, Update, error){
	DNSCache:     dnsCache,
	NetworkStack: networkStack,
	Spotlight:    spotlight,
}

var needsFullDiskAccess = Update{Status: Skipped, Message: "Needs Full Disk Access in System Settings."}

func outcome(optimization Optimization, update Update, err error) Update {
	switch {
	// Privacy protections refuse to open files under some folders with EPERM until the app has Full
	// Disk Access, unlike file permissions, which refuse with EACCES.
	case errors.Is(err, syscall.EPERM):
		update = needsFullDiskAccess
	case err != nil:
		update = Update{Status: Failed, Message: err.Error()}
	}

	update.Optimization = optimization

	return update
}

func run(ctx context.Context, optimizations []Optimization, report func(Update)) error {
	if err := runPrivileged(ctx, optimizations, report); err != nil {
		return err
	}

	for _, optimization := range optimizations {
		task, ok := tasks[optimization]
		if !ok {
			continue
		}

		if err := ctx.Err(); err != nil {
			return err
		}

		report(Update{Optimization: optimization, Status: Running})
		update, err := task(ctx)
		report(outcome(optimization, update, err))
	}

	return nil
}

func runPrivileged(ctx context.Context, optimizations []Optimization, report func(Update)) error {
	for _, optimization := range optimizations {
		if _, ok := rootTasks[optimization]; ok {
			report(Update{Optimization: optimization, Status: Running})
		}
	}

	var (
		planned []Optimization
		plans   []*plan
	)

	for _, optimization := range optimizations {
		prepare, ok := rootTasks[optimization]
		if !ok {
			continue
		}

		p, update, err := prepare(ctx)
		if p == nil {
			report(outcome(optimization, update, err))
			continue
		}

		planned = append(planned, optimization)
		plans = append(plans, p)
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if len(plans) == 0 {
		return nil
	}

	exits, err := runAsRoot(context.WithoutCancel(ctx), plans)

	for i, optimization := range planned {
		switch {
		case errors.Is(err, errDeclined):
			report(Update{Optimization: optimization, Status: Skipped, Message: err.Error()})
		case err != nil:
			report(outcome(optimization, Update{}, err))
		default:
			update, err := plans[i].interpret(exits[i])
			report(outcome(optimization, update, err))
		}
	}

	return nil
}
