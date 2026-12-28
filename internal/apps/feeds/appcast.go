package feeds

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

type appcast struct {
	url     string
	channel string
}

type mac struct {
	system string
	arch   string
}

type enclosure struct {
	URL       string `xml:"url,attr"`
	Length    string `xml:"length,attr"`
	Signature string `xml:"sparkle:edSignature,attr"`
	DeltaFrom string `xml:"sparkle:deltaFrom,attr"`
	// Sparkle 2 moved these to elements of the item.
	Version      string `xml:"sparkle:version,attr"`
	ShortVersion string `xml:"sparkle:shortVersionString,attr"`
}

type translation struct {
	Language string `xml:"xml:lang,attr"`
	Format   string `xml:"sparkle:format,attr"`
	Text     string `xml:",chardata"`
}

type item struct {
	Version         string        `xml:"sparkle:version"`
	ShortVersion    string        `xml:"sparkle:shortVersionString"`
	Channel         string        `xml:"sparkle:channel"`
	MinimumSystem   string        `xml:"sparkle:minimumSystemVersion"`
	MaximumSystem   string        `xml:"sparkle:maximumSystemVersion"`
	Hardware        string        `xml:"sparkle:hardwareRequirements"`
	Date            string        `xml:"pubDate"`
	Descriptions    []translation `xml:"description"`
	NotesLinks      []translation `xml:"sparkle:releaseNotesLink"`
	FullNotesLinks  []translation `xml:"sparkle:fullReleaseNotesLink"`
	Enclosures      []enclosure   `xml:"enclosure"`
	DeltaEnclosures []enclosure   `xml:"sparkle:deltas>enclosure"`
}

func (i item) build() string {
	return cmp.Or(i.Enclosures[0].Version, strings.TrimSpace(i.Version))
}

func (i item) runsOn(on mac, channel string) bool {
	itemChannel := strings.TrimSpace(i.Channel)
	minimum := strings.TrimSpace(i.MinimumSystem)
	maximum := strings.TrimSpace(i.MaximumSystem)

	return (itemChannel == "" || itemChannel == channel) &&
		(on.arch == "arm64" || !strings.Contains(i.Hardware, "arm64")) &&
		(minimum == "" || compare(minimum, on.system) <= 0) &&
		(maximum == "" || compare(maximum, on.system) >= 0)
}

func localized(translations []translation) translation {
	for _, matches := range []func(translation) bool{
		func(t translation) bool { return t.Language == "" },
		func(t translation) bool { return strings.HasPrefix(t.Language, "en") },
		func(translation) bool { return true },
	} {
		if index := slices.IndexFunc(translations, matches); index != -1 {
			return translations[index]
		}
	}

	return translation{}
}

func (i item) notes(base string) (*Notes, error) {
	description := localized(i.Descriptions)

	if content := strings.TrimSpace(description.Text); content != "" {
		format := NotesFormat(description.Format)
		if format != Markdown && format != PlainText {
			format = HTML
		}

		return &Notes{Format: format, Content: content}, nil
	}

	link := cmp.Or(
		strings.TrimSpace(localized(i.NotesLinks).Text),
		strings.TrimSpace(localized(i.FullNotesLinks).Text),
	)
	if link == "" {
		return nil, nil
	}

	address, err := resolve(base, link)
	if err != nil {
		return nil, err
	}

	return &Notes{Format: Link, Content: address}, nil
}

// offer is a release with one of the files that lead to it.
type offer struct {
	release   Release
	signature string
}

// findOffers returns the newest release above the installed build, by delta first.
func findOffers(data []byte, source appcast, installed string, on mac) ([]offer, error) {
	var feed struct {
		Items []item `xml:"channel>item"`
	}

	if err := parseXML(data, &feed); err != nil {
		return nil, err
	}

	var newest *item

	for _, candidate := range feed.Items {
		if len(candidate.Enclosures) == 0 || candidate.Enclosures[0].URL == "" ||
			candidate.build() == "" || !candidate.runsOn(on, source.channel) {
			continue
		}

		if newest == nil || compare(candidate.build(), newest.build()) > 0 {
			newest = &candidate
		}
	}

	if newest == nil || compare(newest.build(), installed) <= 0 {
		return nil, nil
	}

	notes, err := newest.notes(source.url)
	if err != nil {
		return nil, err
	}

	archive := newest.Enclosures[0]
	files := []enclosure{archive}

	for _, delta := range newest.DeltaEnclosures {
		if delta.DeltaFrom == installed && delta.URL != "" {
			files = []enclosure{delta, archive}
			break
		}
	}

	offers := make([]offer, len(files))

	for index, file := range files {
		address, err := resolve(source.url, file.URL)
		if err != nil {
			return nil, err
		}

		// A feed without a usable length leaves the size unknown.
		size, _ := strconv.ParseInt(file.Length, 10, 64)

		offers[index] = offer{
			release: Release{
				Version: cmp.Or(archive.ShortVersion, strings.TrimSpace(newest.ShortVersion), newest.build()),
				Build:   newest.build(),
				Date:    parseDate(newest.Date),
				URL:     address,
				Size:    max(size, 0),
				Notes:   notes,
			},
			signature: file.Signature,
		}
	}

	return offers, nil
}
