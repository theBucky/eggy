package optimize

import "context"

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
	Group        string       `json:"group"`
	Name         string       `json:"name"`
	Description  string       `json:"description"`
	Privileged   bool         `json:"privileged"`
}

type task struct {
	Task
	work work
}

type work interface{ isWork() }

type direct func(context.Context) (Outcome, error)

type privileged func(context.Context) (step, error)

func (direct) isWork()     {}
func (privileged) isWork() {}

type step interface{ isStep() }

func (plan) isStep()    {}
func (Outcome) isStep() {}

const (
	applications = "Applications"
	finder       = "Finder"
	network      = "Network"
	system       = "System"
)

var tasks = []task{
	{
		Task{
			Optimization: SavedStates, Group: applications, Name: "Saved states",
			Description: "Move window states saved over 30 days ago to the Trash.",
		},
		direct(savedStates),
	},
	{
		Task{
			Optimization: Preferences, Group: applications, Name: "Preferences",
			Description: "Move preference files that no longer parse to the Trash.",
		},
		direct(preferences),
	},
	{
		Task{
			Optimization: AppDatabases, Group: applications, Name: "App databases",
			Description: "Compact the Safari and Messages databases.",
		},
		direct(appDatabases),
	},
	{
		Task{
			Optimization: LoginItems, Group: applications, Name: "Login items",
			Description: "Find login items whose apps are gone.",
		},
		direct(loginItems),
	},
	{
		Task{
			Optimization: LaunchAgents, Group: applications, Name: "Launch agents",
			Description: "Find launch agents whose programs are gone.",
		},
		direct(launchAgents),
	},
	{
		Task{
			Optimization: QuickLook, Group: finder, Name: "QuickLook",
			Description: "Reset QuickLook thumbnails and previews.",
		},
		direct(quickLook),
	},
	{
		Task{
			Optimization: SharedFileLists, Group: finder, Name: "Favorites and recents",
			Description: "Move broken sidebar favorites and recent items lists to the Trash.",
		},
		direct(sharedFileLists),
	},
	{
		Task{
			Optimization: NetworkVolumes, Group: finder, Name: "Network volumes",
			Description: "Stop Finder writing .DS_Store files to network and USB volumes.",
		},
		direct(networkVolumes),
	},
	{
		Task{
			Optimization: DNSCache, Group: network, Name: "DNS cache",
			Description: "Refresh the DNS cache.",
		},
		privileged(dnsCache),
	},
	{
		Task{
			Optimization: NetworkStack, Group: network, Name: "Network stack",
			Description: "Flush the routing table and ARP cache when the network is down.",
		},
		privileged(networkStack),
	},
	{
		Task{
			Optimization: Spotlight, Group: system, Name: "Spotlight",
			Description: "Rebuild the index when searches stall.",
		},
		privileged(spotlight),
	},
	{
		Task{
			Optimization: Notifications, Group: system, Name: "Notifications",
			Description: "Clear notifications older than 30 days once their database passes 50 MB.",
		},
		direct(notifications),
	},
	{
		Task{
			Optimization: Quarantine, Group: system, Name: "Quarantine history",
			Description: "Clear Gatekeeper's record of past downloads.",
		},
		direct(quarantine),
	},
}
