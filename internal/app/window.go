package app

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

// View is the window's content: the sidebar beside the current page, or a
// study session over the whole window.
func (a *App) View() {
	a.window = ui.Current()
	a.window.SetThemes(lightTheme(), darkTheme())
	ui.OnCleanup(func() { a.window = nil })
	seeThroughWhenVibrant(a.window)
	a.recountEveryMinute()

	studying := ui.NewMemo(func() bool { return a.study.Get() != nil })
	ui.Show(studying, a.studyView, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
			a.sidebar()
			ui.Column().Style(s.Grow(1), s.Background(s.Palette.Background)).Children(func() {
				ui.Row().DragWindow().Style(s.Height(44), s.NoShrink(true))
				ui.DynamicOn(a.page.Get, a.pageView)
			})
		})
	})

	// At the top, clear of the rating buttons of a study session.
	ui.ToastViewport(func(v ui.Element) { v.Style(s.Margin(60, s.AutoMargin, s.AutoMargin, s.AutoMargin)) })
	a.deckDialog()
	a.cardDialog()
	a.commandPalette()
	ui.Shortcut(ui.Cmd, ui.KeyK, func() { a.paletteOn.Set(true) })
}

func seeThroughWhenVibrant(c *ui.Context) {
	vibrant := c.Vibrancy()
	c.Root().Style(s.When(vibrant.Get, s.Background(s.Transparent)))
}

func (a *App) pageView(page string) {
	ui.ScrollView().Style(s.Grow(1)).Children(func() {
		switch deckID, isDeck := strings.CutPrefix(page, "deck/"); {
		case isDeck:
			a.deckView(deckID)
		case page == pagePlugins:
			a.pluginsView()
		default:
			a.todayView()
		}
	})
}

func (a *App) sidebar() {
	c := ui.Current()
	bar, vibrant := c.TitleBar(), c.Vibrancy()
	ui.Column().DragWindow().Style(
		s.Width(228), s.NoShrink(true), s.Gap(8),
		s.Padding(func() s.Edges { return s.Pad(max(bar.Get().Bottom, 12)+12, 10, 12, 10) }),
		s.When(func() bool { return !vibrant.Get() }, s.Background(s.Palette.SurfaceHover)),
	).Children(func() {
		ui.Sidebar(a.page, func() {
			ui.SidebarItem(pageToday, iconToday, "Today").Key(pageToday)
			ui.SidebarItem(pagePlugins, iconPlugin, "Plugins").Key(pagePlugins)
			ui.SidebarSectionWith("Decks", nil, ui.SidebarSectionOptions{
				Action: &ui.SidebarAction{Icon: iconPlus, Label: "New deck", OnClick: a.NewDeck},
			}, func() {
				ui.For(a.decks, deckID, func(d deck) {
					ui.SidebarItem(deckPage(d.ID), iconDeck, d.Name).Children(func() {
						if d.Due > 0 {
							ui.Badge(fmt.Sprint(d.Due)).Label(count(d.Due, "card") + " due")
						}
					})
				})
			})
		}).Label("Navigation").Style(s.Grow(1), s.Background(s.Transparent), s.Padding(0))

		withIcon(ui.Button(""), iconCommand, "Commands").Tooltip(ui.ShortcutText(ui.Cmd, ui.KeyK)).
			OnClick(func() { a.paletteOn.Set(true) }).
			Style(s.Background(s.Transparent), s.BorderWidth(0), s.Justify(s.Start), muted,
				s.Hover(s.Background(s.Palette.SurfacePressed)))
	})
}

// commandPalette is the ⌘K list of everything the app and its plugins can do.
func (a *App) commandPalette() {
	type action struct {
		command.Item
		run func()
	}
	actions := func() []action {
		a.revision.Get()
		list := []action{
			{command.Item{ID: "study", Title: "Study all decks", Disabled: a.dueIn("") == 0}, a.StudyAll},
			{command.Item{ID: "new-deck", Title: "New deck", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyN}}, a.NewDeck},
			{command.Item{ID: "today", Title: "Go to Today"}, func() { a.goTo(pageToday) }},
			{command.Item{ID: "plugins", Title: "Go to Plugins"}, func() { a.goTo(pagePlugins) }},
		}
		for _, d := range a.decks.Get() {
			list = append(list, action{
				command.Item{ID: deckPage(d.ID), Title: "Go to " + d.Name, Keywords: "deck"},
				func() { a.goTo(deckPage(d.ID)) },
			})
		}
		for _, c := range a.plugins.Commands() {
			list = append(list, action{
				command.Item{ID: "plugin/" + c.ID, Title: c.Title, Detail: c.By, Keywords: "plugin"},
				func() { a.runCommand(c.ID) },
			})
		}
		return list
	}

	state := command.NewState()
	state.Open = a.paletteOn
	state.Label = "Commands"
	state.Placeholder = "What do you want to do?"
	command.Palette(state, func() []command.Item {
		var items []command.Item
		for _, act := range actions() {
			items = append(items, act.Item)
		}
		return items
	}, func(id string) {
		for _, act := range actions() {
			if act.ID == id {
				act.run()
				return
			}
		}
	})
}
