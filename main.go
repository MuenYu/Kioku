// Kioku is a spaced-repetition flashcard app.
//
// This file opens the library and the window. The backend is in
// internal/library, the interface in internal/app.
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
	"github.com/MuenYu/kioku/locales"
)

func main() {
	// Everything Kioku writes goes to KIOKU_DATA_DIR if it is set: the library,
	// where the window was, and the crash log. It keeps tests and experiments
	// away from the user's own.
	if dir := os.Getenv("KIOKU_DATA_DIR"); dir != "" {
		mygo.App.SetPath(mygo.PathUserData, dir)
		mygo.App.SetPath(mygo.PathLogs, dir)
	}
	mygo.App.WhenReady(func() {
		if err := open(); err != nil {
			log.Println(err)
			mygo.Dialog.Message(mygo.MessageOptions{
				Type:    mygo.MessageError,
				Message: locales.StartupErrorTitle(),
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
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	lib, err := library.Open(filepath.Join(dir, "kioku.db"), time.Now)
	if err != nil {
		return err
	}
	state, err := app.New(lib)
	if err != nil {
		return err
	}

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

func menu(state *app.App) *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: locales.MenuFile(), Submenu: []*mygo.MenuItem{
			{Label: locales.MenuNewDeck(), Accelerator: "CmdOrCtrl+N", Click: func(*mygo.MenuItem, *mygo.Window) { state.NewDeck() }},
			{Label: locales.MenuStudyAllDecks(), Click: func(*mygo.MenuItem, *mygo.Window) { state.StudyAll() }},
			mygo.Separator(),
			{Role: mygo.RoleClose},
		}},
		{Role: mygo.RoleEditMenu},
		{Label: locales.MenuView(), Submenu: []*mygo.MenuItem{{Role: mygo.RoleToggleFullScreen}}},
		{Role: mygo.RoleWindowMenu},
	})
}
