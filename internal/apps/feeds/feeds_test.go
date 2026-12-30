package feeds

import (
	"reflect"
	"testing"
	"time"

	"github.com/theBucky/eggy/internal/testutil"
)

func expectRelease(t *testing.T, updates []Update, err error, want *Release, failure string) {
	t.Helper()
	switch {
	case failure != "":
		if len(updates) != 0 || err == nil || err.Error() != failure {
			t.Fatalf("got %+v, %v; want only error %q", updates, err, failure)
		}
	case err != nil:
		t.Fatal(err)
	case want == nil:
		if len(updates) != 0 {
			t.Fatalf("unexpected update: %+v", updates)
		}
	case len(updates) != 1 || updates[0].Verify == nil || !reflect.DeepEqual(updates[0].Release, *want):
		t.Fatalf("got %+v, want one verifiable release %+v", updates, *want)
	}
}

func TestParseDate(t *testing.T) {
	local := time.Local
	berlin, err := time.LoadLocation("Europe/Berlin")
	testutil.Must(t, err)
	time.Local = berlin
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
		"2024-02-29":                     time.Date(2024, 2, 29, 0, 0, 0, 0, time.Local),
		"2025-03-30 03:00:00":            time.Date(2025, 3, 30, 1, 0, 0, 0, time.UTC),
		"1751364000":                     {},
	} {
		if date := parseDate(text); !date.Equal(expected) {
			t.Errorf("%s is read as %s, want %s", text, date, expected)
		}
	}
}
