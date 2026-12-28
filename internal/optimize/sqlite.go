package optimize

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/theBucky/eggy/internal/command"
)

var (
	errBusy = errors.New("The database is in use.")
	busy    = regexp.MustCompile(`database is (locked|busy)`)
)

func sqlite(ctx context.Context, database string, timeout time.Duration, statements ...string) (string, error) {
	printed, err := command.Command{
		Path: "/usr/bin/sqlite3",
		// An empty init file keeps the user's ~/.sqliterc from changing the output format.
		Args:    append([]string{"-init", "/dev/null", database, ".timeout 5000"}, statements...),
		Timeout: timeout,
	}.Output(ctx)

	if err != nil && busy.MatchString(err.Error()) {
		return "", errBusy
	}

	return strings.TrimSpace(printed), err
}
