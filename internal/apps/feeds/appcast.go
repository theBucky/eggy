package feeds

import (
	"bytes"
	"cmp"
	"slices"
	"strconv"
	"strings"
)

type appcast struct {
	url     string
	channel string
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

type trimmed string

func (t *trimmed) UnmarshalText(text []byte) error {
	*t = trimmed(bytes.TrimSpace(text))

	return nil
}

type translation struct {
	Language string  `xml:"xml:lang,attr"`
	Format   string  `xml:"sparkle:format,attr"`
	Text     trimmed `xml:",chardata"`
}

type item struct {
	Version         trimmed       `xml:"sparkle:version"`
	ShortVersion    trimmed       `xml:"sparkle:shortVersionString"`
	Channel         trimmed       `xml:"sparkle:channel"`
	MinimumSystem   trimmed       `xml:"sparkle:minimumSystemVersion"`
	MaximumSystem   trimmed       `xml:"sparkle:maximumSystemVersion"`
	Hardware        string        `xml:"sparkle:hardwareRequirements"`
	Date            string        `xml:"pubDate"`
	Descriptions    []translation `xml:"description"`
	NotesLinks      []translation `xml:"sparkle:releaseNotesLink"`
	FullNotesLinks  []translation `xml:"sparkle:fullReleaseNotesLink"`
	Enclosures      []enclosure   `xml:"enclosure"`
	DeltaEnclosures []enclosure   `xml:"sparkle:deltas>enclosure"`
}

type candidate struct {
	item
	archive enclosure
	build   string
}

func (i item) candidate() (candidate, bool) {
	if len(i.Enclosures) == 0 {
		return candidate{}, false
	}

	archive := i.Enclosures[0]
	build := cmp.Or(archive.Version, string(i.Version))

	return candidate{item: i, archive: archive, build: build}, archive.URL != "" && build != ""
}

func (i item) runsOn(on mac) bool {
	return (on.arch == "arm64" || !strings.Contains(i.Hardware, "arm64")) &&
		(i.MinimumSystem == "" || compare(string(i.MinimumSystem), on.system) <= 0) &&
		(i.MaximumSystem == "" || compare(string(i.MaximumSystem), on.system) >= 0)
}

func (i item) reaches(channel string) bool {
	return i.Channel == "" || string(i.Channel) == channel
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

	if description.Text != "" {
		format := NotesFormat(description.Format)
		if format != Markdown && format != PlainText {
			format = HTML
		}

		return &Notes{Format: format, Content: string(description.Text)}, nil
	}

	link := cmp.Or(localized(i.NotesLinks).Text, localized(i.FullNotesLinks).Text)
	if link == "" {
		return nil, nil
	}

	address, err := resolve(base, string(link))
	if err != nil {
		return nil, err
	}

	return &Notes{Format: Link, Content: address}, nil
}

type offer struct {
	release   Release
	signature string
}

func findOffers(data []byte, source appcast, installed string, on mac) ([]offer, error) {
	var feed struct {
		Items []item `xml:"channel>item"`
	}

	if err := parseXML(data, &feed); err != nil {
		return nil, err
	}

	var newest *candidate

	for _, item := range feed.Items {
		offered, ok := item.candidate()
		if !ok || !item.reaches(source.channel) || !item.runsOn(on) {
			continue
		}

		if newest == nil || compare(offered.build, newest.build) > 0 {
			newest = &offered
		}
	}

	if newest == nil || compare(newest.build, installed) <= 0 {
		return nil, nil
	}

	notes, err := newest.notes(source.url)
	if err != nil {
		return nil, err
	}

	files := []enclosure{newest.archive}

	for _, delta := range newest.DeltaEnclosures {
		if delta.DeltaFrom == installed && delta.URL != "" {
			files = []enclosure{delta, newest.archive}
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
				Version: cmp.Or(newest.archive.ShortVersion, string(newest.ShortVersion), newest.build),
				Build:   newest.build,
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
