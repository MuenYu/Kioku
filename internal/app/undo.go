package app

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// deletion is something the user deleted and may still want back.
type deletion struct {
	message string
	restore func() error
	before  *deletion // the one before it, offered again once this is settled
}

// offerUndo tells what was deleted, and offers it back until the user
// dismisses it: after that, nothing in the app can bring it back.
func (a *App) offerUndo(kind, name string, restore func() error) {
	message := fmt.Sprintf("Deleted %s “%s”", kind, name)
	a.deleted.Set(&deletion{message, restore, a.deleted.Peek()})
	a.window.Announce(message)
}

func (a *App) undo(d *deletion) {
	if a.report(d.restore()) {
		a.deleted.Set(d.before)
		a.refresh()
	}
}

// undoBar is a line below everything else. It takes its own space, so that it
// can stay for as long as the user likes without covering anything.
func (a *App) undoBar() {
	ui.DynamicOn(a.deleted.Get, func(d *deletion) {
		if d == nil {
			return
		}
		ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center), s.Padding(6, 12, 6, 20),
			s.Background(s.Palette.Surface), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Text(d.message).Style(s.Grow(1), s.Basis(0), s.SingleLine(true))
			ui.Button("Undo").OnClick(func() { a.undo(d) })
			iconButton(iconClose, "Dismiss", func() { a.deleted.Set(d.before) })
		})
	})
}
