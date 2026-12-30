package command_test

import (
	"slices"
	"testing"
	"time"

	"github.com/theBucky/eggy/internal/command"
	"github.com/theBucky/eggy/internal/testutil"
)

func TestReportKeepsRunesWhole(t *testing.T) {
	t.Parallel()
	ack := testutil.Gate(t, t.TempDir())
	var reported []string
	output, err := command.Command{
		Path:    "/bin/sh",
		Args:    []string{"-c", `printf 'a\360\237'; read -r reply < "$1"; printf '\215\272b'`, "sh", ack.Name()},
		Timeout: 5 * time.Second,
		Report: func(text string) {
			reported = append(reported, text)
			if text == "a" {
				if _, err := ack.WriteString("continue\n"); err != nil {
					t.Error(err)
				}
			}
		},
	}.Output(t.Context())

	if err != nil || output != "a🍺b" || !slices.Equal(reported, []string{"a", "🍺b"}) {
		t.Fatalf("output %q, reports %q, %v; want a🍺b in two complete chunks", output, reported, err)
	}
}

func TestDaemonLeavesItsParentsResult(t *testing.T) {
	t.Parallel()
	hold := testutil.Gate(t, t.TempDir())
	deadline := time.AfterFunc(5*time.Second, func() { hold.Close() })

	output, err := command.Command{
		Path:    "/bin/sh",
		Args:    []string{"-c", `/bin/cat "$1" & printf done`, "sh", hold.Name()},
		Timeout: 5 * time.Second,
	}.Output(t.Context())
	if !deadline.Stop() || err != nil || output != "done" {
		t.Fatalf("parent returned %q, %v; want done while the child holds stdout", output, err)
	}
}

func TestTimeoutStopsABlockedCommand(t *testing.T) {
	t.Parallel()
	blocked := testutil.Gate(t, t.TempDir())
	_, err := command.Command{
		Path:    "/bin/cat",
		Args:    []string{blocked.Name()},
		Timeout: 100 * time.Millisecond,
	}.Run(t.Context())
	if err == nil || err.Error() != "/bin/cat took longer than 0.1 seconds." {
		t.Fatalf("blocked read: %v", err)
	}
}
