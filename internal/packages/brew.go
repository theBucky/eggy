package packages

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/theBucky/eggy/internal/command"
)

var errMissing = errors.New("Homebrew is not installed.")

type brew struct {
	args   []string
	env    []string
	report func(text string)
}

func (b brew) run(ctx context.Context) (string, error) {
	quiet := []string{"HOMEBREW_NO_AUTO_UPDATE=1", "HOMEBREW_NO_ENV_HINTS=1", "HOMEBREW_NO_EMOJI=1"}
	program := command.Login(append(quiet, b.env...), "brew", b.args...)
	program.Report = b.report

	result, err := program.Run(ctx)
	if err != nil {
		return "", err
	}

	switch result.ExitCode {
	case 0:
		return result.Stdout, nil
	case 127:
		return "", errMissing
	}

	// brew prints its headlines to stderr as well, so a failure reads from the first error on.
	message := strings.ToValidUTF8(result.Stderr, "\uFFFD")
	if _, after, found := strings.Cut(message, "Error: "); found {
		message = after
	}

	if message = strings.TrimSpace(message); message != "" {
		return "", errors.New(message)
	}

	return "", fmt.Errorf("brew exited with %d.", result.ExitCode)
}
