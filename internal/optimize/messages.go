package optimize

import (
	"fmt"
	"strings"
)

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
