package feeds

import (
	"testing"
	"time"
)

func answerOf(updates []Update, err error) string {
	if err != nil {
		return err.Error()
	}

	if len(updates) == 0 {
		return ""
	}

	return updates[0].Release.URL
}

func TestParseDate(t *testing.T) {
	// Go knows the zones of the Mac's own location by name.
	local := time.Local
	time.Local, _ = time.LoadLocation("Europe/Berlin")
	defer func() { time.Local = local }()

	for text, expected := range map[string]time.Time{
		"2025-07-01T10:00:00.000Z":       time.Date(2025, 7, 1, 10, 0, 0, 0, time.UTC),
		"Tue, 1 Jul 2025 18:00:00 +0800": time.Date(2025, 7, 1, 10, 0, 0, 0, time.UTC),
		"Tue, 01 Jul 2025 10:00 PDT":     time.Date(2025, 7, 1, 17, 0, 0, 0, time.UTC),
		"2025-07-01 18:00:00 +0800":      time.Date(2025, 7, 1, 10, 0, 0, 0, time.UTC),
		"2025-07-01":                     time.Date(2025, 7, 1, 0, 0, 0, 0, time.Local),
		"1 Jul 2025":                     time.Date(2025, 7, 1, 0, 0, 0, 0, time.Local),
		"2025-07-01 10:00:00":            time.Date(2025, 7, 1, 10, 0, 0, 0, time.Local),
		"Tue, 01 Jul 2025 10:00:00 CEST": time.Date(2025, 7, 1, 8, 0, 0, 0, time.UTC),
		"1751364000":                     {},
	} {
		if date := parseDate(text); !date.Equal(expected) {
			t.Errorf("%s is read as %s", text, date)
		}
	}
}
