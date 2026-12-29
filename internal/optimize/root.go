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

func (e exit) failure(fallback string) error {
	return errors.New(cmp.Or(e.printed, fallback))
}

type plan struct {
	script    string
	interpret func(exit) (Outcome, error)
}

type guard struct {
	check   string
	stopped Outcome
}

const (
	exitRefused = 75
	exitStopped = 76
	exitUnsure  = 77
)

const unsure = "A safety check failed."

func guarded(ctx context.Context, g guard, prepare func() (step, error)) (step, error) {
	result, err := command.Command{Path: "/bin/sh", Args: []string{"-c", g.check}, Timeout: 10 * time.Second}.Run(ctx)

	if err == nil && result.ExitCode == 1 {
		return g.stopped, nil
	}

	if err != nil || result.ExitCode != 0 {
		return nil, errors.New(cmp.Or(strings.TrimSpace(result.Stdout+result.Stderr), unsure))
	}

	prepared, err := prepare()

	planned, ok := prepared.(plan)
	if !ok {
		return prepared, err
	}

	return plan{
		script: fmt.Sprintf("(%s) || case $? in 1) exit %d ;; *) exit %d ;; esac\n%s", g.check, exitStopped, exitUnsure, planned.script),
		interpret: func(e exit) (Outcome, error) {
			switch e.code {
			case exitStopped:
				return g.stopped, nil
			case exitUnsure:
				return Outcome{}, e.failure(unsure)
			default:
				return planned.interpret(e)
			}
		},
	}, nil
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

func batchSource(plans []plan, clauses string) string {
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

func runAsRoot(ctx context.Context, plans []plan) ([]exit, error) {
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

		return nil, result.Failure(fmt.Sprintf("/usr/bin/osascript exited with %d.", result.ExitCode))
	}

	return readBatch(result.Stdout, len(plans))
}
