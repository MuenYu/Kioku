//go:build e2e

package main

import (
	"fmt"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
	_ "github.com/egoist/mygo/plugins/automation" // lets the tests in e2e/ drive the app
)

// With KIOKU_HEADLESS the app runs on a fake desktop and shows no window. As it
// quits it prints the dialogs it showed, which a test cannot see otherwise.
func init() {
	if os.Getenv("KIOKU_HEADLESS") != "" {
		apptest.Install()
		// The fake desktop never gives a window the keyboard, and MyGo draws
		// such a window gray, as macOS does behind another app.
		mygo.App.OnWindowCreated(func(w *mygo.Window) { w.SetActiveAppearance(true) })
		mygo.App.OnQuit(func() {
			for _, d := range apptest.Dialogs() {
				fmt.Printf("dialog: %s | %s\n", d.Message.Message, d.Message.Detail)
			}
		})
	}
}
