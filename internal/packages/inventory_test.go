package packages

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/theBucky/eggy/internal/testutil"
)

func TestInventoryCombinesAndSortsKegsAndCasks(t *testing.T) {
	const info = `{
		"formulae": [
			{"name": "shell", "full_name": "team/tools/shell", "versions": {"head": "HEAD"},
			 "installed": [{"version": "HEAD-abc"}], "pinned": false, "outdated": false},
			{"name": "ffmpeg", "full_name": "ffmpeg", "tap": "homebrew/core", "desc": "Play audio",
			 "homepage": "https://ffmpeg.org/", "versions": {"stable": "8.0", "head": "HEAD"},
			 "installed": [{"version": "6.0", "installed_on_request": true}, {"version": "7.1", "installed_on_request": false}],
			 "linked_keg": null, "pinned": false, "outdated": true}
		],
		"casks": [
			{"token": "orbstack", "full_token": "orbstack", "tap": "homebrew/cask", "desc": null,
			 "homepage": null, "version": "2.0", "installed": "1.9", "outdated": true},
			{"token": "app", "full_token": "team/tools/app", "version": "2", "installed": "1", "pinned": true, "outdated": true}
		]
	}`
	want := []Package{
		{Kind: Cask, Name: "app", FullName: "team/tools/app", Version: "1", Latest: "2", Requested: true, State: Pinned},
		{
			Kind: Formula, Name: "ffmpeg", FullName: "ffmpeg", Description: "Play audio",
			Homepage: "https://ffmpeg.org/", Tap: "homebrew/core", Version: "7.1", Latest: "8.0", Requested: true, State: Outdated,
		},
		{
			Kind: Cask, Name: "orbstack", FullName: "orbstack", Tap: "homebrew/cask",
			Version: "1.9", Latest: "2.0", Requested: true, State: Outdated,
		},
		{Kind: Formula, Name: "shell", FullName: "team/tools/shell", Version: "HEAD-abc", Latest: "HEAD-abc", State: Current},
	}

	if got, err := parseInventory(info); err != nil || !slices.Equal(got, want) {
		t.Fatalf("inventory: %+v, %v\nwant %+v", got, err, want)
	}
}

func TestLinkedKegAndPinOverrideNewerVersions(t *testing.T) {
	check := func(minor, revision uint8, linked, pinned bool) bool {
		older := fmt.Sprintf("6.%d", minor)
		want := Package{
			Kind: Formula, Name: "ffmpeg", FullName: "ffmpeg", Requested: true,
			Version: "7.1", Latest: "8.0", State: Outdated,
		}

		link := "null"
		if linked {
			link = fmt.Sprintf("%q", older)
			want.Version = older
		}
		if pinned {
			want.State = Pinned
		}
		if revision != 0 {
			want.Latest = fmt.Sprintf("8.0_%d", revision)
		}

		info := fmt.Sprintf(`{"formulae": [{
			"name": "ffmpeg", "full_name": "ffmpeg", "versions": {"stable": "8.0"},
			"installed": [{"version": %q, "installed_on_request": true}, {"version": "7.1"}],
			"linked_keg": %s, "revision": %d, "pinned": %t, "outdated": true
		}], "casks": []}`, older, link, revision, pinned)

		got, err := parseInventory(info)
		if err != nil || len(got) != 1 || got[0] != want {
			t.Logf("%s: got %+v, %v; want %+v", info, got, err, want)
			return false
		}
		return true
	}

	testutil.Check(t, 400, check)
}

func TestInventoryRejectsPartialResults(t *testing.T) {
	for _, info := range []string{
		`brew`, `{}`, `{"formulae":[]}`, `{"casks":[]}`, `{"formulae":[{}],"casks":[]}`,
		`{"formulae":[],"casks":[{"token":"app","full_token":"app","version":"2","installed":"1","outdated":true},{}]}`,
	} {
		if got, err := parseInventory(info); got != nil || !errors.Is(err, errShape) {
			t.Errorf("%s: got %+v, %v; want no packages and %v", info, got, err, errShape)
		}
	}
}
