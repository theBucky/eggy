package feeds

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"syscall"

	"github.com/theBucky/eggy/internal/apps/bundle"
	"github.com/theBucky/eggy/internal/apps/verify"
)

const googleServer = "https://update.googleapis.com/service/update2/json"

func googleUpdaterFeed(app bundle.Bundle) *Feed {
	return &Feed{
		URL:   googleServer,
		Check: func(ctx context.Context) ([]Update, error) { return checkGoogle(ctx, app) },
	}
}

func checkGoogle(ctx context.Context, app bundle.Bundle) ([]Update, error) {
	system, err := syscall.Sysctl("kern.osproductversion")
	if err != nil {
		return nil, err
	}

	installed := map[string]any{
		"appid":   app.Info["KSProductID"],
		"version": app.Version,
		// Like Chrome's About page, this asks on demand, which the server doesn't throttle.
		"installsource": "ondemand",
		"updatecheck":   map[string]any{},
	}

	if channel, ok := app.Info["KSChannelID"]; ok {
		installed["ap"] = channel
	}

	question, err := json.Marshal(map[string]any{
		"request": map[string]any{
			"protocol": "4.0",
			// The server offers no package to an updater that can't run an installer.
			"acceptformat": "crx3,download,run",
			"os":           map[string]any{"platform": "Mac OS X", "version": system, "arch": arch},
			"arch":         arch,
			"apps":         []any{installed},
		},
	})
	if err != nil {
		return nil, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, googleServer, bytes.NewReader(question))
	if err != nil {
		return nil, err
	}

	request.Header.Set("Accept", "application/json")
	request.Header.Set("Content-Type", "application/json")

	_, body, err := fetch(request)
	if err != nil {
		return nil, err
	}

	type download struct {
		Size int64
		Out  struct{ SHA256 string }
		URLs []struct{ URL string }
	}

	var reply struct {
		Response struct {
			Apps []struct {
				Status      string
				UpdateCheck struct {
					Status      string
					NextVersion string
					Pipelines   []struct{ Operations []download }
				}
			}
		}
	}

	// Google prefixes its JSON so that it can't run as a script.
	if json.Unmarshal(bytes.TrimPrefix(body, []byte(")]}'")), &reply) != nil || len(reply.Response.Apps) != 1 {
		return nil, errMalformed
	}

	answer := reply.Response.Apps[0]
	offered := answer.UpdateCheck

	switch {
	case answer.Status == "" || answer.Status == "ok" && offered.Status == "":
		return nil, errMalformed
	case answer.Status != "ok":
		return nil, fmt.Errorf("The update server answered %s.", answer.Status)
	case offered.Status == "noupdate":
		return nil, nil
	case offered.Status != "ok":
		return nil, fmt.Errorf("The update server answered %s.", offered.Status)
	case offered.NextVersion == "" || len(offered.Pipelines) == 0 || len(offered.Pipelines[0].Operations) == 0:
		return nil, errMalformed
	}

	archive := offered.Pipelines[0].Operations[0]

	checksum, err := hex.DecodeString(archive.Out.SHA256)
	if err != nil || len(checksum) == 0 {
		return nil, errMalformed
	}

	for _, candidate := range archive.URLs {
		if !strings.HasPrefix(candidate.URL, "https:") {
			continue
		}

		return []Update{{
			Release: Release{
				Version: offered.NextVersion,
				Build:   offered.NextVersion,
				URL:     candidate.URL,
				Size:    archive.Size,
			},
			Verify: func(ctx context.Context, archive, replacement string) error {
				if err := verify.Checksum(archive, sha256.New(), checksum); err != nil {
					return err
				}

				return verify.Signer(ctx, app.Path, replacement)
			},
		}}, nil
	}

	return nil, errors.New("The update offers no secure download.")
}
