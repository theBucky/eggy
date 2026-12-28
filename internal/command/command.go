// Package command runs other programs and collects what they print.
package command

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type Command struct {
	Path    string
	Args    []string
	Dir     string
	Env     []string
	Input   string
	Timeout time.Duration
	// Report receives stdout and stderr as they are printed, one call at a time.
	Report func(text string)
}

type Result struct {
	ExitCode int
	Stdout   string
	Stderr   string
}

// Run returns an error when the program could not run to its end. A nonzero exit code is a result.
func (c Command) Run(ctx context.Context) (Result, error) {
	if c.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.Timeout)
		defer cancel()
	}

	var reporting sync.Mutex
	stdout := stream{report: c.Report, reporting: &reporting}
	stderr := stream{report: c.Report, reporting: &reporting}

	cmd := exec.CommandContext(ctx, c.Path, c.Args...)
	cmd.Dir = c.Dir
	cmd.Env = c.Env
	cmd.Stdin = strings.NewReader(c.Input)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	// Daemons that a program leaves running, such as git's fsmonitor, hold its output open.
	cmd.WaitDelay = time.Second

	err := cmd.Run()
	if errors.Is(err, exec.ErrWaitDelay) {
		err = nil
	}

	result := Result{ExitCode: cmd.ProcessState.ExitCode(), Stdout: stdout.printed.String(), Stderr: stderr.printed.String()}

	if c.Timeout > 0 && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return result, fmt.Errorf("%s took longer than %g seconds.", c.Path, c.Timeout.Seconds())
	}

	if ctx.Err() != nil {
		return result, ctx.Err()
	}

	if exit, ok := errors.AsType[*exec.ExitError](err); ok && exit.Exited() {
		return result, nil
	}

	return result, err
}

// Output returns what the program printed, or fails with its stderr when it exits with an error.
func (c Command) Output(ctx context.Context) (string, error) {
	result, err := c.Run(ctx)
	if err != nil {
		return "", err
	}

	if result.ExitCode != 0 {
		if message := strings.TrimSpace(result.Stderr); message != "" {
			return "", errors.New(message)
		}

		return "", fmt.Errorf("%s exited with %d.", c.Path, result.ExitCode)
	}

	return result.Stdout, nil
}

type stream struct {
	printed   bytes.Buffer
	reported  int
	report    func(string)
	reporting *sync.Mutex
}

func (s *stream) Write(chunk []byte) (int, error) {
	s.printed.Write(chunk)

	if s.report == nil {
		return len(chunk), nil
	}

	whole := s.printed.Len() - splitRune(s.printed.Bytes()[s.reported:])

	if whole > s.reported {
		s.reporting.Lock()
		defer s.reporting.Unlock()
		s.report(string(s.printed.Bytes()[s.reported:whole]))
		s.reported = whole
	}

	return len(chunk), nil
}

// splitRune counts the bytes at the end of a chunk that belong to a rune the next chunk completes.
func splitRune(chunk []byte) int {
	for size := 1; size < utf8.UTFMax && size <= len(chunk); size++ {
		tail := chunk[len(chunk)-size:]

		if utf8.RuneStart(tail[0]) {
			if utf8.FullRune(tail) {
				return 0
			}

			return size
		}
	}

	return 0
}

// Login runs a program from the PATH of a login shell, with extra environment variables. It goes
// through env, since os/exec looks programs up in the app's own PATH.
func Login(variables []string, program string, args ...string) Command {
	return Command{
		Path: "/usr/bin/env",
		Args: append([]string{program}, args...),
		Env:  slices.Concat(loginEnv(), variables),
	}
}

// Finder starts the app with launchd's minimal PATH, which hides Homebrew and the tools that git
// runs by name, such as git-lfs and credential helpers.
var loginEnv = sync.OnceValue(func() []string {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/zsh"
	}

	result, err := Command{Path: shell, Args: []string{"-lc", `printf %s "$PATH"`}}.Run(context.Background())

	if err != nil || result.Stdout == "" {
		return os.Environ()
	}

	return append(os.Environ(), "PATH="+result.Stdout)
})
