package command

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
)

type Command struct {
	Path    string
	Args    []string
	Dir     string
	Env     []string
	Input   string
	Timeout time.Duration
	Report  func(text string)
}

type Result struct {
	ExitCode int
	Stdout   string
	Stderr   string
}

func (r Result) Failure(fallback string) error {
	return errors.New(cmp.Or(strings.TrimSpace(r.Stderr), fallback))
}

func (c Command) Run(ctx context.Context) (Result, error) {
	if c.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeoutCause(ctx, c.Timeout,
			fmt.Errorf("%s took longer than %g seconds.", c.Path, c.Timeout.Seconds()))
		defer cancel()
	}

	var stdout, stderr bytes.Buffer

	cmd := exec.CommandContext(ctx, c.Path, c.Args...)
	cmd.Dir = c.Dir
	cmd.Env = c.Env
	cmd.Stdin = strings.NewReader(c.Input)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	// Daemons such as Git's fsmonitor can inherit output pipes and delay EOF.
	cmd.WaitDelay = time.Second

	if c.Report != nil {
		live := &reporter{report: c.Report}
		cmd.Stdout = io.MultiWriter(&stdout, transform.NewWriter(live, runes.ReplaceIllFormed()))
		cmd.Stderr = io.MultiWriter(&stderr, transform.NewWriter(live, runes.ReplaceIllFormed()))
	}

	err := cmd.Run()
	if errors.Is(err, exec.ErrWaitDelay) {
		err = nil
	}

	result := Result{ExitCode: cmd.ProcessState.ExitCode(), Stdout: stdout.String(), Stderr: stderr.String()}

	if ctx.Err() != nil {
		return result, context.Cause(ctx)
	}

	if exit, ok := errors.AsType[*exec.ExitError](err); ok && exit.Exited() {
		return result, nil
	}

	return result, err
}

func (c Command) Output(ctx context.Context) (string, error) {
	result, err := c.Run(ctx)
	if err != nil {
		return "", err
	}

	if result.ExitCode != 0 {
		return "", result.Failure(fmt.Sprintf("%s exited with %d.", c.Path, result.ExitCode))
	}

	return result.Stdout, nil
}

type reporter struct {
	mu     sync.Mutex
	report func(string)
}

func (r *reporter) Write(text []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(text) > 0 {
		r.report(string(text))
	}

	return len(text), nil
}

// os/exec searches the parent's PATH, whereas /usr/bin/env searches the child's.
func Login(variables []string, program string, args ...string) Command {
	return Command{
		Path: "/usr/bin/env",
		Args: append([]string{program}, args...),
		Env:  slices.Concat(loginEnv(), variables),
	}
}

// Finder's default PATH omits Homebrew and Git helpers such as git-lfs.
var loginEnv = sync.OnceValue(func() []string {
	shell := cmp.Or(os.Getenv("SHELL"), "/bin/zsh")

	result, err := Command{Path: shell, Args: []string{"-lc", `printf %s "$PATH"`}}.Run(context.Background())
	if err != nil || result.Stdout == "" {
		return os.Environ()
	}

	return append(os.Environ(), "PATH="+result.Stdout)
})
