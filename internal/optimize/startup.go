package optimize

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/theBucky/eggy/internal/command"
	"howett.net/plist"
)

const listLoginItems = `tell application "System Events"
  set listing to ""
  repeat with loginItem in login items
    set listing to listing & (name of loginItem) & tab & (path of loginItem) & linefeed
  end repeat
end tell
return listing`

// An app that moved still opens at login, so Spotlight looks for it by name before it counts as gone.
func findable(ctx context.Context, name string) (bool, error) {
	if strings.ContainsAny(name, `'\`) {
		return true, nil
	}

	found, err := command.Command{
		Path:    "/usr/bin/mdfind",
		Args:    []string{fmt.Sprintf("kMDItemFSName == '%s.app'", name)},
		Timeout: 5 * time.Second,
	}.Output(ctx)

	return strings.TrimSpace(found) != "", err
}

func loginItems(ctx context.Context) (Update, error) {
	// The first run waits on the user to answer macOS's prompt to let eggy control System Events.
	listing, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	result, err := command.Command{Path: "/usr/bin/osascript", Args: []string{"-e", listLoginItems}}.Run(listing)

	switch {
	case strings.Contains(result.Stderr, "(-1743)"):
		return Update{
			Status:  Skipped,
			Message: "Needs permission to control System Events, under Automation in System Settings.",
		}, nil
	case errors.Is(err, context.DeadlineExceeded):
		return Update{}, errors.New("System Events didn't list login items within two minutes.")
	case err != nil || result.ExitCode != 0:
		return Update{}, failure(result, "Couldn't list login items.")
	}

	items := 0

	var gone []string

	for line := range strings.Lines(result.Stdout) {
		name, path, ok := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
		if !ok {
			continue
		}

		items++

		if found, err := exists(path); err != nil {
			return Update{}, err
		} else if found {
			continue
		}

		if found, err := findable(ctx, name); err != nil {
			return Update{}, err
		} else if !found {
			gone = append(gone, name)
		}
	}

	switch {
	case items == 0:
		return Update{Status: Unchanged, Message: "No login items."}, nil
	case len(gone) == 0:
		return Update{
			Status:  Unchanged,
			Message: fmt.Sprintf("All %s open existing apps.", plural(items, "login item", "login items")),
		}, nil
	case len(gone) == 1:
		return Update{Status: Attention, Message: gone[0] + " opens at login, but its app is gone.", Review: ReviewLoginItems}, nil
	default:
		return Update{Status: Attention, Message: list(gone) + " open at login, but their apps are gone.", Review: ReviewLoginItems}, nil
	}
}

func launchAgentsFolder() string {
	return filepath.Join(os.Getenv("HOME"), "Library/LaunchAgents")
}

// programOf returns nothing for an agent that doesn't say what it runs, or can't be read.
func programOf(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}

	var agent struct {
		Program          string
		ProgramArguments []string
	}

	if _, err := plist.Unmarshal(data, &agent); err != nil {
		return ""
	}

	if len(agent.ProgramArguments) == 0 {
		return agent.Program
	}

	return cmp.Or(agent.Program, agent.ProgramArguments[0])
}

var volume = regexp.MustCompile(`^/Volumes/[^/]+`)

func programGone(program string) (bool, error) {
	if root := volume.FindString(program); root != "" {
		if mounted, err := exists(root); err != nil || !mounted {
			return false, err
		}
	}

	found, err := exists(program)

	return !found, err
}

func launchAgents(context.Context) (Update, error) {
	files, err := entries(launchAgentsFolder())
	if err != nil {
		return Update{}, err
	}

	agents := 0

	var gone []string

	for _, file := range files {
		label, ok := strings.CutSuffix(file.Name(), ".plist")
		if !ok {
			continue
		}

		agents++

		program := programOf(filepath.Join(launchAgentsFolder(), file.Name()))
		if !strings.HasPrefix(program, "/") {
			continue
		}

		if missing, err := programGone(program); err != nil {
			return Update{}, err
		} else if missing {
			gone = append(gone, label)
		}
	}

	switch {
	case agents == 0:
		return Update{Status: Unchanged, Message: "No launch agents."}, nil
	case len(gone) == 0:
		return Update{Status: Unchanged, Message: "Every launch agent's program exists."}, nil
	case len(gone) == 1:
		return Update{Status: Attention, Message: gone[0] + " runs a program that is gone.", Review: ReviewLaunchAgents}, nil
	default:
		return Update{
			Status:  Attention,
			Message: fmt.Sprintf("%d launch agents run programs that are gone.", len(gone)),
			Review:  ReviewLaunchAgents,
		}, nil
	}
}
