package optimize

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func query(t *testing.T, database string, statements ...string) string {
	t.Helper()

	printed, err := sqlite(context.Background(), database, 10*time.Second, statements...)
	if err != nil {
		t.Fatal(err)
	}

	return printed
}

func TestCompactDatabaseVacuumsOnlySparseSoundDatabases(t *testing.T) {
	database := filepath.Join(t.TempDir(), "History.db")
	query(t, database, "CREATE TABLE visits (id INTEGER PRIMARY KEY, page BLOB);",
		"WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 200) INSERT INTO visits SELECT i, zeroblob(4000) FROM n;")

	if result, err := compactDatabase(context.Background(), database); err != nil || result != compact {
		t.Fatalf("full: got %v, %v", result, err)
	}

	query(t, database, "DELETE FROM visits WHERE id > 20;")

	if result, err := compactDatabase(context.Background(), database); err != nil || result != compacted {
		t.Fatalf("sparse: got %v, %v", result, err)
	}

	if got := query(t, database, "SELECT count(*) FROM visits;", "PRAGMA freelist_count;"); got != "20\n0" {
		t.Fatalf("after compacting: %q", got)
	}

	query(t, database, "CREATE TABLE junk AS SELECT zeroblob(400000);", "DROP TABLE junk;")
	query(t, database, "CREATE INDEX visited ON visits (id);", "PRAGMA writable_schema = ON;",
		"UPDATE sqlite_schema SET sql = 'CREATE INDEX visited ON visits (page)' WHERE name = 'visited';")

	corrupt, err := os.ReadFile(database)
	if err != nil {
		t.Fatal(err)
	}

	_, err = compactDatabase(context.Background(), database)
	if err == nil || err.Error() != "History.db failed its integrity check, so it was left as is." {
		t.Fatalf("corrupt: got %v", err)
	}

	if after, err := os.ReadFile(database); err != nil || !bytes.Equal(after, corrupt) {
		t.Fatalf("corrupt: changed, %v", err)
	}
}

func TestOnlyNotificationsOlderThan30DaysAreDeleted(t *testing.T) {
	database := filepath.Join(t.TempDir(), "db")
	delivered := func(age time.Duration) string {
		since := time.Now().Add(-age).Sub(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC))

		return fmt.Sprintf("%f", since.Seconds())
	}

	const month = 30 * 24 * time.Hour

	query(t, database, "CREATE TABLE record (name TEXT, delivered_date REAL);",
		fmt.Sprintf("INSERT INTO record VALUES ('old', %s), ('recent', %s), ('undelivered', NULL);",
			delivered(month+time.Hour), delivered(month-time.Hour)))

	if left := query(t, database, deleteOldRecords, "SELECT name FROM record;"); left != "recent\nundelivered" {
		t.Fatalf("kept %q", left)
	}
}

func TestQuarantineClearsTheHistory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	database := filepath.Join(home, "Library/Preferences/com.apple.LaunchServices.QuarantineEventsV2")
	write(t, database, "", 0o644)
	query(t, database, "CREATE TABLE LSQuarantineEvent (id);", "INSERT INTO LSQuarantineEvent VALUES (1), (2);")

	for _, want := range []Outcome{
		{Status: Applied, Message: "Cleared 2 download records."},
		{Status: Unchanged, Message: "No download history."},
	} {
		if outcome, err := quarantine(context.Background()); err != nil || outcome != want {
			t.Fatalf("got %+v, %v", outcome, err)
		}
	}
}
