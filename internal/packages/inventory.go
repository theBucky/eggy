package packages

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

var errShape = errors.New("brew described its packages in an unexpected shape.")

type formula struct {
	Name     string `json:"name"`
	FullName string `json:"full_name"`
	Tap      string `json:"tap"`
	Desc     string `json:"desc"`
	Homepage string `json:"homepage"`
	Versions struct {
		Stable string `json:"stable"`
	} `json:"versions"`
	Revision  int    `json:"revision"`
	Installed []keg  `json:"installed"`
	LinkedKeg string `json:"linked_keg"`
	Pinned    *bool  `json:"pinned"`
	Outdated  *bool  `json:"outdated"`
}

type keg struct {
	Version            string `json:"version"`
	InstalledOnRequest bool   `json:"installed_on_request"`
}

type cask struct {
	Token     string `json:"token"`
	FullToken string `json:"full_token"`
	Tap       string `json:"tap"`
	Desc      string `json:"desc"`
	Homepage  string `json:"homepage"`
	Version   string `json:"version"`
	Installed string `json:"installed"`
	Pinned    bool   `json:"pinned"`
	Outdated  *bool  `json:"outdated"`
}

func parseInventory(info string) ([]Package, error) {
	var installed struct {
		Formulae []formula `json:"formulae"`
		Casks    []cask    `json:"casks"`
	}

	if err := json.Unmarshal([]byte(info), &installed); err != nil {
		return nil, errShape
	}

	if installed.Formulae == nil || installed.Casks == nil {
		return nil, errShape
	}

	packages := make([]Package, 0, len(installed.Formulae)+len(installed.Casks))

	for _, f := range installed.Formulae {
		if f.Name == "" || f.FullName == "" || len(f.Installed) == 0 || f.Pinned == nil || f.Outdated == nil {
			return nil, errShape
		}

		version := f.LinkedKeg
		if version == "" {
			version = f.Installed[len(f.Installed)-1].Version
		}

		latest := f.Versions.Stable
		if latest == "" {
			latest = version
		} else if f.Revision > 0 {
			latest = fmt.Sprintf("%s_%d", latest, f.Revision)
		}

		packages = append(packages, Package{
			Kind:        Formula,
			Name:        f.Name,
			FullName:    f.FullName,
			Description: f.Desc,
			Homepage:    f.Homepage,
			Tap:         f.Tap,
			Version:     version,
			Latest:      latest,
			Requested:   slices.ContainsFunc(f.Installed, func(k keg) bool { return k.InstalledOnRequest }),
			State:       stateOf(*f.Pinned, *f.Outdated),
		})
	}

	for _, c := range installed.Casks {
		if c.Token == "" || c.FullToken == "" || c.Version == "" || c.Installed == "" || c.Outdated == nil {
			return nil, errShape
		}

		packages = append(packages, Package{
			Kind:        Cask,
			Name:        c.Token,
			FullName:    c.FullToken,
			Description: c.Desc,
			Homepage:    c.Homepage,
			Tap:         c.Tap,
			Version:     c.Installed,
			Latest:      c.Version,
			Requested:   true,
			State:       stateOf(c.Pinned, *c.Outdated),
		})
	}

	slices.SortStableFunc(packages, func(a, b Package) int { return strings.Compare(a.Name, b.Name) })

	return packages, nil
}

func stateOf(pinned, outdated bool) State {
	switch {
	case pinned:
		return Pinned
	case outdated:
		return Outdated
	default:
		return Current
	}
}
