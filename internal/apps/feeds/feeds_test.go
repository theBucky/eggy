package feeds

import (
	"testing"
	"time"
)

func TestParseDate(t *testing.T) {
	for text, expected := range map[string]time.Time{
		"2025-07-01T10:00:00.000Z":       time.Date(2025, 7, 1, 10, 0, 0, 0, time.UTC),
		"Tue, 01 Jul 2025 10:00:00 GMT":  time.Date(2025, 7, 1, 10, 0, 0, 0, time.UTC),
		"Tue, 1 Jul 2025 18:00:00 +0800": time.Date(2025, 7, 1, 10, 0, 0, 0, time.UTC),
		"1 Jul 2025":                     time.Date(2025, 7, 1, 0, 0, 0, 0, time.Local),
		"2025-07-01 10:00:00":            time.Date(2025, 7, 1, 10, 0, 0, 0, time.Local),
		"1751364000":                     {},
	} {
		if date := parseDate(text); !date.Equal(expected) {
			t.Errorf("%s is read as %s", text, date)
		}
	}
}
