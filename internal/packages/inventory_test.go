package packages

import (
	"fmt"
	"reflect"
	"testing"
)

const ffmpeg = `{
	"name": "ffmpeg", "full_name": "ffmpeg", "tap": "homebrew/core", "desc": "Play audio",
	"homepage": "https://ffmpeg.org/", "versions": {"stable": "8.0", "head": "HEAD"}, "revision": %d,
	"installed": [
		{"version": "6.0", "installed_on_request": true},
		{"version": "7.1", "installed_on_request": false}
	],
	"linked_keg": %s, "pinned": %t, "outdated": true
}`

const orbstack = `{
	"token": "orbstack", "full_token": "orbstack", "tap": "homebrew/cask", "desc": null,
	"homepage": null, "version": "2.0", "installed": "1.9", "outdated": true
}`

func TestInventory(t *testing.T) {
	formula := Package{
		Kind: Formula, Name: "ffmpeg", FullName: "ffmpeg", Description: "Play audio",
		Homepage: "https://ffmpeg.org/", Tap: "homebrew/core", Version: "7.1", Latest: "8.0",
		Requested: true, State: Outdated,
	}
	linked, revised, pinned := formula, formula, formula
	linked.Version = "6.0"
	revised.Latest = "8.0_2"
	pinned.State = Pinned

	cask := Package{
		Kind: Cask, Name: "orbstack", FullName: "orbstack", Tap: "homebrew/cask",
		Version: "1.9", Latest: "2.0", Requested: true, State: Outdated,
	}

	for name, test := range map[string]struct {
		formula string
		want    Package
	}{
		"newest keg when none is linked": {fmt.Sprintf(ffmpeg, 0, "null", false), formula},
		"linked keg":                     {fmt.Sprintf(ffmpeg, 0, `"6.0"`, false), linked},
		"revision":                       {fmt.Sprintf(ffmpeg, 2, "null", false), revised},
		"pinned is never outdated":       {fmt.Sprintf(ffmpeg, 0, "null", true), pinned},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := parseInventory(fmt.Sprintf(`{"casks": [%s], "formulae": [%s]}`, orbstack, test.formula))

			if want := []Package{test.want, cask}; err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v, %v\nwant %+v", got, err, want)
			}
		})
	}
}

func TestInventoryRejectsUnknownShape(t *testing.T) {
	for _, info := range []string{`{"formulae": [{}], "casks": []}`, `{}`, `brew`} {
		_, err := parseInventory(info)

		if err == nil || err.Error() != "brew described its packages in an unexpected shape." {
			t.Fatalf("%s: got %v", info, err)
		}
	}
}
