package testutil

import (
	"math/rand"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"testing/quick"
	"time"
)

func Must(t testing.TB, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}

func Gate(t testing.TB, dir string) *os.File {
	t.Helper()

	path := filepath.Join(dir, "gate")
	Must(t, syscall.Mkfifo(path, 0o600))
	pipe, err := os.OpenFile(path, os.O_RDWR, 0)
	Must(t, err)
	t.Cleanup(func() { pipe.Close() })
	return pipe
}

func Await[T any](t testing.TB, done <-chan T) (result T) {
	t.Helper()

	select {
	case result = <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for result")
	}
	return result
}

func Poll(t testing.TB, attempt func() error) {
	t.Helper()

	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if err := attempt(); err == nil {
			return
		} else if time.Now().After(deadline) {
			t.Fatal(err)
		}
	}
}

func ExpectFile(t testing.TB, path, want string) {
	t.Helper()

	got, err := os.ReadFile(path)
	Must(t, err)
	if string(got) != want {
		t.Fatalf("%s holds %q, want %q", path, got, want)
	}
}

func Check(t testing.TB, count int, property any) {
	t.Helper()

	config := quick.Config{MaxCount: count, Rand: rand.New(rand.NewSource(1))}
	Must(t, quick.Check(property, &config))
}
