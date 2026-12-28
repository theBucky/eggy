package optimize

import (
	"cmp"
	"errors"
	"fmt"
	"strings"

	"github.com/theBucky/eggy/internal/command"
)

func failure(result command.Result, fallback string) error {
	return errors.New(cmp.Or(strings.TrimSpace(result.Stderr), fallback))
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}

	return fmt.Sprintf("%d %s", n, many)
}

func list(names []string) string {
	last := len(names) - 1

	switch len(names) {
	case 1, 2:
		return strings.Join(names, " and ")
	default:
		return strings.Join(names[:last], ", ") + ", and " + names[last]
	}
}
