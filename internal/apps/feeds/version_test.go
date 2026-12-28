package feeds

import (
	"math/rand"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"testing/quick"
)

type versionText string

func (versionText) Generate(random *rand.Rand, _ int) reflect.Value {
	parts := []string{"0", "1", "9", "10", "a", "b", "rc", ".", "-", " ", "("}

	for {
		version := strconv.Itoa(random.Intn(100))

		for range random.Intn(9) {
			version += parts[random.Intn(len(parts))]
		}

		if !strings.Contains(version, "..") {
			return reflect.ValueOf(versionText(version))
		}
	}
}

func TestCompareOrdersVersionsConsistently(t *testing.T) {
	consistent := func(a, b, c versionText) bool {
		ab, ba := compare(string(a), string(b)), compare(string(b), string(a))
		bc, ac := compare(string(b), string(c)), compare(string(a), string(c))

		return ab+ba == 0 && (ab > 0 || bc > 0 || ac <= 0)
	}

	if err := quick.Check(consistent, &quick.Config{MaxCount: 10_000}); err != nil {
		t.Fatal(err)
	}
}

func TestCompareRanksAsSparkleDoes(t *testing.T) {
	for _, pair := range [][2]string{
		{"1.0", "1.1"},
		{"0.9", "1.0a1"},
		{"1.0a1", "1.0b1"},
		{"1.0b", "1.0b2"},
		{"1.0b9", "1.0b10"},
		{"1.0b1", "1.0"},
		{"1.0rc", "1.0"},
		{"1.0", "1.0.1"},
		{"1.5.5", "1.5.6a1"},
		{"1.1.1b2", "1.1.2a1"},
		{"1.0 (1234)", "1.0 (1235)"},
		{"1.0b1 (1234)", "1.0 (1234)"},
		{"1.0b5 (1234)", "1.0.1b5 (1234)"},
		{"3.3 (5847)", "3.3.1b1 (5902)"},
		{"2.0.0.2429", "2.0.0.2430"},
		{"201210251627", "201211051041"},
	} {
		if older, newer := compare(pair[0], pair[1]), compare(pair[1], pair[0]); older != -1 || newer != 1 {
			t.Errorf("%s and %s compare as %d and %d", pair[0], pair[1], older, newer)
		}
	}

	for _, pair := range [][2]string{{"1.0", "1.0.0"}, {"1", "1.0.0"}} {
		if order := compare(pair[0], pair[1]); order != 0 {
			t.Errorf("%s and %s compare as %d", pair[0], pair[1], order)
		}
	}
}
