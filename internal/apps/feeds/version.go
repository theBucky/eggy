package feeds

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

type kind int

const (
	number kind = iota
	text
	period
	separator
	dash
)

func (k kind) separates() bool {
	return k == period || k == separator
}

type part struct {
	kind kind
	text string
}

func kindOf(char rune) kind {
	switch {
	case char == '.':
		return period
	case char == '-':
		return dash
	case '0' <= char && char <= '9':
		return number
	case unicode.IsSpace(char) || unicode.IsPunct(char):
		return separator
	default:
		return text
	}
}

func split(version string) []part {
	var parts []part

	for _, char := range version {
		kind := kindOf(char)
		last := len(parts) - 1

		if last >= 0 && kind == dash {
			break
		}

		if last < 0 || kind != parts[last].kind || kind.separates() {
			parts = append(parts, part{kind, string(char)})
		} else {
			parts[last].text += string(char)
		}
	}

	return parts
}

func leadingNumbers(parts []part) int {
	end := slices.IndexFunc(parts, func(p part) bool { return p.kind != number && p.kind != period })
	if end == -1 {
		return len(parts)
	}

	return end
}

func pad(shorter, longer []part) []part {
	start := leadingNumbers(shorter)
	var missing []part

	for index := start; index < leadingNumbers(longer); index++ {
		if longer[index].kind == period {
			missing = append(missing, part{period, "."})
		} else {
			missing = append(missing, part{number, "0"})
		}
	}

	return slices.Insert(shorter, start, missing...)
}

func compareNumbers(a, b string) int {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")

	return cmp.Or(cmp.Compare(len(a), len(b)), strings.Compare(a, b))
}

// compare follows Sparkle's SUStandardVersionComparator rather than semver.
func compare(a, b string) int {
	partsA, partsB := split(a), split(b)
	partsA = pad(partsA, partsB)
	partsB = pad(partsB, partsA)

	for index := range min(len(partsA), len(partsB)) {
		partA, partB := partsA[index], partsB[index]

		switch {
		case partA.kind == partB.kind || partA.kind.separates() && partB.kind.separates():
			order := 0

			switch partA.kind {
			case number:
				order = compareNumbers(partA.text, partB.text)
			case text:
				order = strings.Compare(partA.text, partB.text)
			}

			if order != 0 {
				return order
			}
		case partB.kind == text || partA.kind == number:
			return 1
		default:
			return -1
		}
	}

	switch {
	case len(partsA) > len(partsB):
		return beyond(partsA[len(partsB)])
	case len(partsB) > len(partsA):
		return -beyond(partsB[len(partsA)])
	default:
		return 0
	}
}

// beyond ranks a version above the one it extends, unless the extension is a word such as "beta".
func beyond(extra part) int {
	if extra.kind == text {
		return -1
	}

	return 1
}
