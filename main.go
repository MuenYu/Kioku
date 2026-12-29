// Kioku is a spaced-repetition flashcard app.
//
// This file opens the library and the window. The backend is in
// internal/library and internal/plugin, the interface in internal/app.
package main

import (
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/MuenYu/kioku/internal/app"
	"github.com/MuenYu/kioku/internal/library"
)

func main() {
	mygo.App.WhenReady(func() {
		if err := open(); err != nil {
			log.Println(err)
			mygo.Dialog.Message(mygo.MessageOptions{
				Type:    mygo.MessageError,
				Message: "Kioku could not open your library",
				Detail:  err.Error(),
			})
			mygo.App.Quit()
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func open() error {
	dir, err := dataDir()
	if err != nil {
		return err
	}
	lib, err := library.Open(filepath.Join(dir, "kioku.db"), time.Now)
	if err != nil {
		return err
	}
	state := app.New(lib, filepath.Join(dir, "plugins"))

	mygo.App.SetMenu(menu(state))
	mygo.NewWindow(mygo.WindowOptions{
		Title:         "Kioku",
		Width:         1040,
		Height:        720,
		MinWidth:      760,
		MinHeight:     520,
		StateKey:      "main",
		TitleBarStyle: mygo.TitleBarHiddenInset,
		Vibrancy:      mygo.VibrancySidebar,
		Content:       ui.View(state.View),
	})
	return nil
}

// dataDir is where the library and the plugins live. KIOKU_DATA_DIR moves it,
// which keeps tests and experiments away from the user's own cards.
func dataDir() (string, error) {
	if dir := os.Getenv("KIOKU_DATA_DIR"); dir != "" {
		return dir, os.MkdirAll(dir, 0o755)
	}
	return mygo.App.Path(mygo.PathUserData)
}

func menu(state *app.App) *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: "File", Submenu: []*mygo.MenuItem{
			{Label: "New Deck", Accelerator: "CmdOrCtrl+N", Click: func(*mygo.MenuItem, *mygo.Window) { state.NewDeck() }},
			{Label: "Study All Decks", Click: func(*mygo.MenuItem, *mygo.Window) { state.StudyAll() }},
			mygo.Separator(),
			{Role: mygo.RoleClose},
		}},
		{Role: mygo.RoleEditMenu},
		{Label: "View", Submenu: []*mygo.MenuItem{{Role: mygo.RoleToggleFullScreen}}},
		{Role: mygo.RoleWindowMenu},
	})
}
