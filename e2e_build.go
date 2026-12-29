//go:build e2e

package main

import (
	"os"

	"github.com/egoist/mygo/apptest"
	_ "github.com/egoist/mygo/plugins/automation" // lets the tests in e2e/ drive the app
)

// With KIOKU_HEADLESS the app runs on a fake desktop and shows no window.
func init() {
	if os.Getenv("KIOKU_HEADLESS") != "" {
		apptest.Install()
	}
}
