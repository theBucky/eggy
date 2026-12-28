package command_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/theBucky/eggy/internal/command"
)

func TestReportKeepsRunesWhole(t *testing.T) {
	var reported []string

	output, err := command.Command{
		Path:   "/bin/sh",
		Args:   []string{"-c", `printf 'a\360\237'; sleep 0.1; printf '\215\272b'`},
		Report: func(text string) { reported = append(reported, text) },
	}.Output(context.Background())

	if err != nil || output != "a🍺b" {
		t.Fatalf("got %q, %v", output, err)
	}

	if got := strings.Join(reported, "|"); got != "a|🍺b" {
		t.Fatalf("reported %q", got)
	}
}

func TestDaemonLeavesItsParentsResult(t *testing.T) {
	start := time.Now()

	output, err := command.Command{
		Path: "/bin/sh",
		Args: []string{"-c", "sleep 20 & printf done"},
	}.Output(context.Background())

	if err != nil || output != "done" {
		t.Fatalf("got %q, %v", output, err)
	}

	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("waited %s for a daemon", elapsed)
	}
}

func TestTimeout(t *testing.T) {
	_, err := command.Command{Path: "/bin/sleep", Args: []string{"20"}, Timeout: 100 * time.Millisecond}.Run(context.Background())

	if err == nil || err.Error() != "/bin/sleep took longer than 0.1 seconds." {
		t.Fatalf("got %v", err)
	}
}
