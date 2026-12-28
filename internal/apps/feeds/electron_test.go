package feeds

import (
	"reflect"
	"testing"
)

func TestPickArchive(t *testing.T) {
	for _, test := range []struct {
		arch     string
		urls     []string
		expected string
	}{
		{"arm64", []string{"App-x64.zip", "App-arm64.zip"}, "App-arm64.zip"},
		{"x64", []string{"App-arm64.zip", "App-x64.zip"}, "App-x64.zip"},
		{"x64", []string{"App-arm64.zip", "App.zip"}, "App.zip"},
		{"arm64", []string{"App.dmg", "App.zip"}, "App.zip"},
		{"x64", []string{"App-arm64.zip"}, ""},
		{"arm64", []string{"App-arm64.dmg", "App-x64.zip"}, ""},
	} {
		var files []archiveFile
		for _, url := range test.urls {
			files = append(files, archiveFile{URL: url})
		}

		file, err := pickArchive(files, test.arch)
		if file.URL != test.expected || (err == nil) != (test.expected != "") {
			t.Errorf("%v on %s gives %q, %v", test.urls, test.arch, file.URL, err)
		}
	}
}

func TestParseUpdateInfo(t *testing.T) {
	info, err := parseUpdateInfo([]byte(`version: 2.0.0
files:
  - url: App-arm64.zip
    sha512: abc==
    size: 10
    blockMapSize: 5
path: App-arm64.zip
releaseDate: 2025-07-01T10:00:00.000Z
`))
	expected := updateInfo{
		Version:     "2.0.0",
		Files:       []archiveFile{{URL: "App-arm64.zip", SHA512: "abc==", Size: 10}},
		ReleaseDate: "2025-07-01T10:00:00.000Z",
	}

	if err != nil || !reflect.DeepEqual(info, expected) {
		t.Fatalf("got %+v, %v", info, err)
	}

	if _, err := parseUpdateInfo([]byte("version: 2.0.0")); err != errMalformed {
		t.Fatalf("got %v", err)
	}
}
