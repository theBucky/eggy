package optimize

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/theBucky/eggy/internal/command"
)

// Everything but the administrator prompt, which needs a person.
func runBatch(t *testing.T, plans ...*plan) []exit {
	t.Helper()

	printed, err := command.Command{Path: "/usr/bin/osascript", Args: []string{"-e", batchSource(plans, "")}}.Output(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	exits, err := readBatch(printed, len(plans))
	if err != nil {
		t.Fatal(err)
	}

	return exits
}

func TestBatchReportsEachScriptInOrder(t *testing.T) {
	got := runBatch(t,
		&plan{script: "echo one"},
		&plan{script: "echo two >&2; exit 3"},
		&plan{script: "false"},
		&plan{script: `printf '"quoted" \\ %s' "$((1 + 1))"`},
	)
	want := []exit{{0, "one"}, {3, "two"}, {1, ""}, {0, `"quoted" \ 2`}}

	if !slices.Equal(got, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestShellCommandPassesArgumentsUnchanged(t *testing.T) {
	args := []string{"", "'", "''", `\`, `\'`, "'; exit 1; '", "$HOME `id` $(id)", "a\n b", `"!*;&-é`, "-n"}

	printed, err := command.Command{
		Path: "/bin/sh",
		Args: []string{"-c", shellCommand(append([]string{"/usr/bin/printf", `%s\0`}, args...)...)},
	}.Output(context.Background())

	if want := strings.Join(args, "\x00") + "\x00"; err != nil || printed != want {
		t.Fatalf("got %q, %v", printed, err)
	}
}

func TestGuardStopsTaskThatTurnsUnsafe(t *testing.T) {
	folder := t.TempDir()
	unsafe := filepath.Join(folder, "unsafe")
	ran := filepath.Join(folder, "ran")
	applied := Update{Status: Applied, Message: "Done."}
	stopped := Update{Status: Skipped, Message: "Unsafe."}
	g := guard{check: "[ ! -e " + shellCommand(unsafe) + " ]", stopped: stopped}
	prepare := func() (*plan, Update, error) {
		return &plan{
			script:    shellCommand("/usr/bin/touch", ran),
			interpret: func(exit) (Update, error) { return applied, nil },
		}, Update{}, nil
	}

	prepared, _, err := guarded(context.Background(), g, prepare)
	if err != nil || prepared == nil {
		t.Fatalf("the guard stopped a safe task: %v", err)
	}

	write(t, unsafe, "", 0o644)

	if update, err := prepared.interpret(runBatch(t, prepared)[0]); err != nil || update != stopped {
		t.Fatalf("got %+v, %v", update, err)
	}

	if _, err := os.Stat(ran); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the script ran: %v", err)
	}

	if p, update, err := guarded(context.Background(), g, prepare); p != nil || err != nil || update != stopped {
		t.Fatalf("got %v, %+v, %v", p, update, err)
	}

	if err := os.Remove(unsafe); err != nil {
		t.Fatal(err)
	}

	if update, err := prepared.interpret(runBatch(t, prepared)[0]); err != nil || update != applied {
		t.Fatalf("got %+v, %v", update, err)
	}

	if _, err := os.Stat(ran); err != nil {
		t.Fatal(err)
	}
}

func TestGuardThatCannotTellKeepsTaskFromRunning(t *testing.T) {
	_, _, err := guarded(context.Background(), guard{check: "echo broken; exit 2"}, func() (*plan, Update, error) {
		t.Fatal("the task ran")
		return nil, Update{}, nil
	})

	if err == nil || err.Error() != "broken" {
		t.Fatalf("got %v", err)
	}
}
