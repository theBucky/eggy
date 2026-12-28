module github.com/theBucky/eggy

go 1.27.3

ignore (
	./node_modules
	./refs
)

require (
	github.com/Masterminds/semver/v3 v3.5.0
	github.com/egoist/mygo v1.0.0-beta.17
	github.com/tidwall/jsonc v0.3.4
	go.yaml.in/yaml/v4 v4.0.0
	golang.org/x/sys v0.50.0
	golang.org/x/text v0.43.0
	howett.net/plist v1.0.1
)

require (
	github.com/cloudflare/circl v1.6.2 // indirect
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	golang.org/x/crypto v0.57.0 // indirect
	golang.org/x/image v0.46.0 // indirect
)

tool github.com/egoist/mygo/plugins/automation/cmd/mygo-automation
