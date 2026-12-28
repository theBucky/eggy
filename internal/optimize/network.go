package optimize

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"sync"
	"time"

	"github.com/theBucky/eggy/internal/command"
	"howett.net/plist"
)

// Refreshing network state makes a connected VPN drop and reconnect. A VPN shows up either as a
// connected network service or, for tunnels such as wg-quick that bypass network services, as a
// tunnel interface with a routable address. macOS keeps its own tunnels up with link-local
// addresses alone.
var noVPN = guard{
	check: `services=$(/usr/sbin/scutil --nc list) || exit 2
if printf '%s\n' "$services" | /usr/bin/grep -q '^\* (Connected)'; then exit 1; fi
interfaces=$(/sbin/ifconfig) || exit 2
printf '%s\n' "$interfaces" | /usr/bin/awk '
  /^[^ \t]/ { tunnel = $1 ~ /^(utun|ipsec|ppp)[0-9]+:$/ }
  tunnel && ($1 == "inet" || ($1 == "inet6" && $2 !~ /^fe80:/)) { exit 1 }
'`,
	stopped: Update{Status: Skipped, Message: "Skipped while a VPN is connected."},
}

func dnsCache(ctx context.Context) (*plan, Update, error) {
	return guarded(ctx, noVPN, func() (*plan, Update, error) {
		data, err := os.ReadFile("/System/Library/LaunchDaemons/com.apple.mDNSResponder.plist")
		if err != nil {
			return nil, Update{}, err
		}

		var daemon struct{ Label string }
		if _, err := plist.Unmarshal(data, &daemon); err != nil {
			return nil, Update{}, err
		}

		if daemon.Label != "com.apple.mDNSResponder" && daemon.Label != "com.apple.mDNSResponder.reloaded" {
			return nil, Update{}, fmt.Errorf("mDNSResponder runs under an unexpected label, %s.", daemon.Label)
		}

		// macOS 27 refuses `launchctl kill` on mDNSResponder even for root. Its own service account may
		// still signal the processes it owns, and `-u` keeps a same-named process of another user out of
		// reach.
		script := fmt.Sprintf(`%s || exit
refusal=$(%s 2>&1) && exit 0
case $refusal in
  *'Not privileged to signal service'*)
    %s || exit %d ;;
  *) printf '%%s\n' "$refusal"; exit 1 ;;
esac`,
			shellCommand("/usr/bin/dscacheutil", "-flushcache"),
			shellCommand("/bin/launchctl", "kill", "SIGHUP", "system/"+daemon.Label),
			shellCommand("/usr/bin/sudo", "-u", "_mdnsresponder", "/usr/bin/killall", "-u", "_mdnsresponder", "-HUP", "mDNSResponder"),
			exitRefused,
		)

		return &plan{script: script, interpret: func(e exit) (Update, error) {
			switch e.code {
			case 0:
				return Update{Status: Applied, Message: "Refreshed the DNS cache."}, nil
			case exitRefused:
				return Update{Status: Skipped, Message: "macOS doesn't allow refreshing mDNSResponder."}, nil
			default:
				return Update{}, errors.New(cmp.Or(e.printed, "Couldn't refresh the DNS cache."))
			}
		}}, Update{}, nil
	})
}

var (
	routed   = regexp.MustCompile(`(?m)^ *interface: `)
	resolved = regexp.MustCompile(`(?m)^ip(v6)?_address: `)
)

func healthy(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	// `route get` exits with 0 even when no route exists.
	probes := []command.Command{
		{Path: "/sbin/route", Args: []string{"-n", "get", "-inet", "default"}},
		{Path: "/sbin/route", Args: []string{"-n", "get", "-inet6", "default"}},
		{Path: "/usr/bin/dscacheutil", Args: []string{"-q", "host", "-a", "name", "example.com"}},
	}
	results := make([]command.Result, len(probes))
	errs := make([]error, len(probes))

	var group sync.WaitGroup
	for i, probe := range probes {
		group.Go(func() { results[i], errs[i] = probe.Run(ctx) })
	}

	group.Wait()

	if err := errors.Join(errs...); errors.Is(err, context.DeadlineExceeded) {
		return false, errors.New("The network took too long to answer.")
	} else if err != nil {
		return false, err
	}

	return routed.MatchString(results[0].Stdout+results[1].Stdout) && resolved.MatchString(results[2].Stdout), nil
}

func networkStack(ctx context.Context) (*plan, Update, error) {
	return guarded(ctx, noVPN, func() (*plan, Update, error) {
		ok, err := healthy(ctx)
		if err != nil {
			return nil, Update{}, err
		}

		if ok {
			return nil, Update{Status: Unchanged, Message: "The network is healthy."}, nil
		}

		script := shellCommand("/sbin/route", "-n", "flush") + " >/dev/null && " +
			shellCommand("/usr/sbin/arp", "-a", "-d") + " >/dev/null"

		return &plan{script: script, interpret: func(e exit) (Update, error) {
			if e.code != 0 {
				return Update{}, errors.New(cmp.Or(e.printed, "Couldn't flush the routing table."))
			}

			return Update{Status: Applied, Message: "Flushed the routing table and ARP cache."}, nil
		}}, Update{}, nil
	})
}
