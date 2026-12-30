package feeds

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/theBucky/eggy/internal/testutil"
)

var (
	source   = appcast{url: "https://example.com/updates/appcast.xml", channel: "beta"}
	thisMac  = mac{system: "15.2", arch: "arm64"}
	intelMac = mac{system: "15.2", arch: "x64"}
)

func feedOf(items string) []byte {
	return []byte(`<rss xmlns:sparkle="http://example.com/wrong"><channel>` + items + `</channel></rss>`)
}

func itemOf(build any, fields string) string {
	return fmt.Sprintf(`<item><sparkle:version>%v</sparkle:version>%s<enclosure url="%v.zip"/></item>`, build, fields, build)
}

func buildOf(t *testing.T, items, installed string, on mac) string {
	t.Helper()

	offers, err := findOffers(feedOf(items), source, installed, on)
	testutil.Must(t, err)

	if len(offers) == 0 {
		return ""
	}

	if len(offers) != 1 {
		t.Fatalf("expected a single full update, got %+v", offers)
	}
	return offers[0].release.Build
}

func TestFindOffersReadsReleaseAndDeltaForInstalledBuild(t *testing.T) {
	offers, err := findOffers(feedOf(`<item>
		<pubDate>Tue, 01 Jul 2025 10:00:00 +0000</pubDate>
		<sparkle:version>200</sparkle:version>
		<sparkle:shortVersionString>2.0</sparkle:shortVersionString>
		<description xml:lang="de">Neu</description>
		<description xml:lang="en" sparkle:format="markdown">New</description>
		<enclosure url="App 2.zip" length="5000" sparkle:edSignature="full"/>
		<sparkle:deltas>
			<enclosure url="90.delta" length="9" sparkle:deltaFrom="90" sparkle:edSignature="old"/>
			<enclosure url="/100.delta" length="10" sparkle:deltaFrom="100" sparkle:edSignature="patch"/>
		</sparkle:deltas>
	</item>`), source, "100", thisMac)
	testutil.Must(t, err)

	for index := range offers {
		offers[index].release.Date = offers[index].release.Date.UTC()
	}

	archive := Release{
		Version: "2.0",
		Build:   "200",
		Date:    time.Date(2025, 7, 1, 10, 0, 0, 0, time.UTC),
		URL:     "https://example.com/updates/App%202.zip",
		Size:    5000,
		Notes:   &Notes{Format: Markdown, Content: "New"},
	}
	delta := archive
	delta.URL, delta.Size = "https://example.com/100.delta", 10

	if expected := []offer{{delta, "patch"}, {archive, "full"}}; !reflect.DeepEqual(offers, expected) {
		t.Fatalf("got %+v", offers)
	}
}

func TestFindOffersReadsSparkle1Attributes(t *testing.T) {
	offers, err := findOffers(
		feedOf(`<item><enclosure url="a.zip" sparkle:version="200" sparkle:shortVersionString="2.0"/></item>`),
		source, "100", thisMac,
	)

	if err != nil || len(offers) != 1 || offers[0].release.Version != "2.0" || offers[0].release.Build != "200" {
		t.Fatalf("got %+v, %v", offers, err)
	}
}

func TestFindOffersDecodesTheDeclaredEncoding(t *testing.T) {
	feed := append(
		[]byte(`<?xml version="1.0" encoding="ISO-8859-1"?>`),
		feedOf(itemOf(200, "<description>Caf\xe9</description>"))...,
	)

	offers, err := findOffers(feed, source, "100", thisMac)
	testutil.Must(t, err)

	if len(offers) != 1 {
		t.Fatalf("expected one offer, got %+v", offers)
	}
	if notes := offers[0].release.Notes; notes == nil || notes.Content != "Café" {
		t.Fatalf("got %+v", notes)
	}
}

func TestFindOffersTakesNewestBuildAboveInstalled(t *testing.T) {
	if got := buildOf(t, itemOf(200, "")+itemOf(100, ""), "200", thisMac); got != "" {
		t.Fatalf("installed build offered again: %s", got)
	}
	newestWins := func(first uint8, rest []uint8, installed uint8) bool {
		builds := append(rest, first)
		var items strings.Builder

		for _, build := range builds {
			items.WriteString(itemOf(build, ""))
		}

		expected := ""
		if newest := slices.Max(builds); newest > installed {
			expected = fmt.Sprint(newest)
		}

		return buildOf(t, items.String(), fmt.Sprint(installed), thisMac) == expected
	}

	testutil.Check(t, 100, newestWins)
}

func TestFindOffersPassesOverBuildsForOthers(t *testing.T) {
	for _, test := range []struct {
		fields   string
		on       mac
		expected string
	}{
		{"<sparkle:channel>nightly</sparkle:channel>", thisMac, "200"},
		{"<sparkle:channel>beta</sparkle:channel>", thisMac, "300"},
		{"<sparkle:minimumSystemVersion>15.3</sparkle:minimumSystemVersion>", thisMac, "200"},
		{"<sparkle:minimumSystemVersion>15.2</sparkle:minimumSystemVersion>", thisMac, "300"},
		{"<sparkle:maximumSystemVersion>15.1</sparkle:maximumSystemVersion>", thisMac, "200"},
		{"<sparkle:maximumSystemVersion>15.2</sparkle:maximumSystemVersion>", thisMac, "300"},
		{"<sparkle:hardwareRequirements>arm64</sparkle:hardwareRequirements>", thisMac, "300"},
		{"<sparkle:hardwareRequirements>arm64</sparkle:hardwareRequirements>", intelMac, "200"},
	} {
		if build := buildOf(t, itemOf(300, test.fields)+itemOf(200, ""), "100", test.on); build != test.expected {
			t.Errorf("%s on %s offers %q", test.fields, test.on.arch, build)
		}
	}
}
