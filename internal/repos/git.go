package repos

import (
	"context"
	"fmt"
	"strings"

	"github.com/theBucky/eggy/internal/command"
)

type output struct {
	ok     bool
	stdout string
	// message is everything git printed, or why git could not run.
	message string
}

func git(ctx context.Context, dir string, args ...string) output {
	// os/exec looks programs up in the app's own PATH, and env in the login shell's.
	result, err := command.Command{
		Path: "/usr/bin/env",
		Args: append([]string{"GIT_TERMINAL_PROMPT=0", "git"}, args...),
		Dir:  dir,
		Env:  command.LoginEnv(),
	}.Run(ctx)
	if err != nil {
		return output{message: err.Error()}
	}

	// Commits and diffs hold text in any encoding, and mygo refuses to send what is not UTF-8.
	stdout := strings.ToValidUTF8(result.Stdout, "\uFFFD")
	message := strings.TrimSpace(stdout + strings.ToValidUTF8(result.Stderr, "\uFFFD"))

	if message == "" && result.ExitCode != 0 {
		message = fmt.Sprintf("git exited with %d.", result.ExitCode)
	}

	return output{ok: result.ExitCode == 0, stdout: stdout, message: message}
}
