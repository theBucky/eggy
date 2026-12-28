package optimize

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/theBucky/eggy/internal/command"
)

type exit struct {
	code    int
	printed string
}

// A plan is what a task runs as root once it found that it needs to.
type plan struct {
	script    string
	interpret func(exit) (Update, error)
}

type guard struct {
	// check exits with 0 when the task is safe, 1 when it is not, and anything else when it cannot tell.
	check   string
	stopped Update
}

const (
	exitRefused = 75
	exitStopped = 76
	exitUnsure  = 77
)

const unsure = "A safety check failed."

// guarded checks before the task looks around and again right before its script runs.
func guarded(ctx context.Context, g guard, prepare func() (*plan, Update, error)) (*plan, Update, error) {
	result, err := command.Command{Path: "/bin/sh", Args: []string{"-c", g.check}, Timeout: 10 * time.Second}.Run(ctx)

	if err == nil && result.ExitCode == 1 {
		return nil, g.stopped, nil
	}

	if err != nil || result.ExitCode != 0 {
		return nil, Update{}, errors.New(cmp.Or(strings.TrimSpace(result.Stdout+result.Stderr), unsure))
	}

	planned, update, err := prepare()
	if planned == nil {
		return nil, update, err
	}

	return &plan{
		script: fmt.Sprintf("(%s) || case $? in 1) exit %d ;; *) exit %d ;; esac\n%s", g.check, exitStopped, exitUnsure, planned.script),
		interpret: func(e exit) (Update, error) {
			switch e.code {
			case exitStopped:
				return g.stopped, nil
			case exitUnsure:
				return Update{}, errors.New(cmp.Or(e.printed, unsure))
			default:
				return planned.interpret(e)
			}
		},
	}, Update{}, nil
}

func quote(argument string) string {
	return "'" + strings.ReplaceAll(argument, "'", `'\''`) + "'"
}

func shellCommand(argv ...string) string {
	quoted := make([]string, len(argv))
	for i, argument := range argv {
		quoted[i] = quote(argument)
	}

	return strings.Join(quoted, " ")
}

const (
	codeMark = "\x1f"
	endMark  = "\x1e"
)

// batchSource is AppleScript that runs every script in its own subshell and prints how each one ended.
func batchSource(plans []*plan, clauses string) string {
	var script strings.Builder

	for _, p := range plans {
		fmt.Fprintf(&script, "(%s) 2>&1; printf '%s%%d%s' \"$?\"\n", p.script, codeMark, endMark)
	}

	return "do shell script " + appleScriptString(script.String()) + clauses + " without altering line endings"
}

var errUnreported = errors.New("The administrator script didn't report every result.")

func readBatch(printed string, plans int) ([]exit, error) {
	results := strings.Split(printed, endMark)
	results = results[:len(results)-1]

	if len(results) != plans {
		return nil, errUnreported
	}

	exits := make([]exit, plans)

	for i, result := range results {
		text, code, _ := strings.CutLast(result, codeMark)

		value, err := strconv.Atoi(code)
		if err != nil {
			return nil, errUnreported
		}

		exits[i] = exit{code: value, printed: strings.TrimSpace(text)}
	}

	return exits, nil
}

func appleScriptString(text string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(text) + `"`
}

var errDeclined = errors.New("Administrator access was not granted.")

func runAsRoot(ctx context.Context, plans []*plan) ([]exit, error) {
	names := "an optimization"
	if len(plans) > 1 {
		names = fmt.Sprintf("%d optimizations", len(plans))
	}

	prompt := fmt.Sprintf("eggy needs an administrator to run %s.", names)
	source := batchSource(plans, " with prompt "+appleScriptString(prompt)+" with administrator privileges")

	result, err := command.Command{Path: "/usr/bin/osascript", Args: []string{"-e", source}}.Run(ctx)
	if err != nil {
		return nil, err
	}

	if result.ExitCode != 0 {
		if strings.Contains(result.Stderr, "(-128)") {
			return nil, errDeclined
		}

		return nil, failure(result, fmt.Sprintf("/usr/bin/osascript exited with %d.", result.ExitCode))
	}

	return readBatch(result.Stdout, len(plans))
}
