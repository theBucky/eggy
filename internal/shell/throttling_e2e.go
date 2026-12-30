//go:build e2e

package shell

import "github.com/egoist/mygo"

// WebKit stops requestAnimationFrame in covered windows.
const throttling = mygo.ThrottlingOff
