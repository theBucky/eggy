// Package optimize refreshes caches, compacts databases, and repairs settings.
package optimize

import (
	"context"
	"time"

	"github.com/egoist/mygo"
)

type Optimization string

const (
	SavedStates     Optimization = "savedStates"
	Preferences     Optimization = "preferences"
	AppDatabases    Optimization = "appDatabases"
	LoginItems      Optimization = "loginItems"
	LaunchAgents    Optimization = "launchAgents"
	QuickLook       Optimization = "quickLook"
	SharedFileLists Optimization = "sharedFileLists"
	NetworkVolumes  Optimization = "networkVolumes"
	DNSCache        Optimization = "dnsCache"
	NetworkStack    Optimization = "networkStack"
	Spotlight       Optimization = "spotlight"
	Notifications   Optimization = "notifications"
	Quarantine      Optimization = "quarantine"
)

type Task struct {
	Optimization Optimization `json:"optimization"`
	// Privileged tasks ask for an administrator's password.
	Privileged bool `json:"privileged"`
}

type Status string

const (
	Running     Status = "running"
	Applied     Status = "applied"
	Unchanged   Status = "unchanged"
	Skipped     Status = "skipped"
	Unavailable Status = "unavailable"
	Attention   Status = "attention"
	Failed      Status = "failed"
)

type Review string

const (
	ReviewLoginItems   Review = "loginItems"
	ReviewLaunchAgents Review = "launchAgents"
)

type Update struct {
	Optimization Optimization `json:"optimization"`
	Status       Status       `json:"status"`
	Message      string       `json:"message"`
	// Review names what the user should look at when Status is Attention.
	Review Review `json:"review,omitzero"`
}

type Usage struct {
	Used  int64 `json:"used"`
	Total int64 `json:"total"`
}

type Machine struct {
	Memory   Usage     `json:"memory"`
	Disk     Usage     `json:"disk"`
	BootedAt time.Time `json:"bootedAt"`
}

type Service struct{}

// Tasks returns every task in the order they run and are shown.
func (s *Service) Tasks() []Task {
	return []Task{
		{Optimization: SavedStates},
		{Optimization: Preferences},
		{Optimization: AppDatabases},
		{Optimization: LoginItems},
		{Optimization: LaunchAgents},
		{Optimization: QuickLook},
		{Optimization: SharedFileLists},
		{Optimization: NetworkVolumes},
		{Optimization: DNSCache, Privileged: true},
		{Optimization: NetworkStack, Privileged: true},
		{Optimization: Spotlight, Privileged: true},
		{Optimization: Notifications},
		{Optimization: Quarantine},
	}
}

func (s *Service) Inspect(ctx context.Context) (Machine, error) {
	return inspect(ctx)
}

func (s *Service) Run(ctx context.Context, optimizations []Optimization, updates *mygo.Channel[Update]) error {
	return run(ctx, optimizations, func(update Update) { _ = updates.Send(update) })
}

func (s *Service) Review(ctx context.Context, target Review) error {
	if target == ReviewLoginItems {
		return mygo.Shell.OpenExternal("x-apple.systempreferences:com.apple.LoginItems-Settings.extension")
	}

	return mygo.Shell.OpenPath(launchAgentsFolder())
}
