package optimize

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/apptest"
)

func TestRunTrashesOnlyWhatIsOldOrBroken(t *testing.T) {
	const valid, corrupt = `<plist version="1.0"><dict/></plist>`, `<plist version="1.0"><dict>`

	home := t.TempDir()
	t.Setenv("HOME", home)
	apptest.Reset()

	states := filepath.Join(home, "Library/Saved Application State")
	settings := filepath.Join(home, "Library/Preferences")
	lists := filepath.Join(home, "Library/Application Support/com.apple.sharedfilelist")
	month := 30 * 24 * time.Hour

	for name, age := range map[string]time.Duration{
		"old.savedState":    month + time.Hour,
		"recent.savedState": month - time.Hour,
		"old.other":         month + time.Hour,
	} {
		path := filepath.Join(states, name)
		write(t, filepath.Join(path, "data"), "", 0o644)

		if err := os.Chtimes(path, time.Time{}, time.Now().Add(-age)); err != nil {
			t.Fatal(err)
		}
	}

	write(t, filepath.Join(settings, "org.example.valid.plist"), valid, 0o644)
	write(t, filepath.Join(settings, "org.example.corrupt.plist"), corrupt, 0o644)
	write(t, filepath.Join(settings, "com.apple.corrupt.plist"), corrupt, 0o644)
	write(t, filepath.Join(settings, "loginwindow.plist"), corrupt, 0o644)
	write(t, filepath.Join(settings, "ByHost/org.example.host.plist"), corrupt, 0o644)
	write(t, filepath.Join(settings, "ByHost/.GlobalPreferences.host.plist"), corrupt, 0o644)
	write(t, filepath.Join(lists, "valid.sfl4"), valid, 0o644)
	write(t, filepath.Join(lists, "corrupt.sfl3"), corrupt, 0o644)
	write(t, filepath.Join(lists, "com.apple.LSSharedFileList.ApplicationRecentDocuments/corrupt.sfl4"), corrupt, 0o644)

	var updates []Update

	err := run(context.Background(), []Optimization{SavedStates, Preferences, SharedFileLists}, func(update Update) {
		updates = append(updates, update)
	})
	if err != nil {
		t.Fatal(err)
	}

	if want := []Update{
		{Optimization: SavedStates},
		{Optimization: SavedStates, Outcome: &Outcome{Status: Applied, Message: "Moved 1 saved state to the Trash."}},
		{Optimization: Preferences},
		{Optimization: Preferences, Outcome: &Outcome{Status: Applied, Message: "Moved 2 broken preference files to the Trash."}},
		{Optimization: SharedFileLists},
		{Optimization: SharedFileLists, Outcome: &Outcome{Status: Applied, Message: "Moved 1 broken list to the Trash. macOS rebuilds them."}},
	}; !reflect.DeepEqual(updates, want) {
		t.Errorf("reported %v", updates)
	}

	if want := []string{
		filepath.Join(states, "old.savedState"),
		filepath.Join(settings, "org.example.corrupt.plist"),
		filepath.Join(settings, "ByHost/org.example.host.plist"),
		filepath.Join(lists, "corrupt.sfl3"),
	}; !slices.Equal(apptest.Trashed(), want) {
		t.Errorf("trashed %q", apptest.Trashed())
	}
}

func TestLaunchAgentsReportsMissingPrograms(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	agents := map[string]string{
		"present":   `<key>Program</key><string>/bin/sh</string>`,
		"gone":      `<key>ProgramArguments</key><array><string>/nowhere/tool</string></array>`,
		"unmounted": `<key>Program</key><string>/Volumes/eggy-unmounted/tool</string>`,
		"relative":  `<key>ProgramArguments</key><array><string>tool</string></array>`,
		"silent":    ``,
	}
	for name, keys := range agents {
		write(t, filepath.Join(home, "Library/LaunchAgents", name+".plist"), `<plist version="1.0"><dict>`+keys+`</dict></plist>`, 0o644)
	}

	outcome, err := launchAgents(context.Background())

	if want := (Outcome{Status: Attention, Message: "gone runs a program that is gone.", Review: ReviewLaunchAgents}); err != nil || outcome != want {
		t.Fatalf("got %+v, %v", outcome, err)
	}
}
