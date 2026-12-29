package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// toasts places and draws the window's short messages. MyGo's own look has no
// button to close them, which those that offer Undo need.
func toasts() {
	ui.ToastViewportBase(func(v ui.Element) {
		// At the top, clear of the rating buttons of a study session.
		v.Style(s.Margin(60, s.AutoMargin, s.AutoMargin, s.AutoMargin), s.Gap(8), s.Align(s.Center))
	}, func(t ui.ToastParts) {
		fill, ink := s.Palette.Inverse, s.Palette.InverseText
		if t.Type == "error" {
			fill, ink = s.Palette.Danger, s.Palette.AccentText
		}
		t.Root.Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.MaxWidth(480), s.Padding(8, 14), s.Radius(8),
			s.Background(fill), s.TextColor(ink), s.Shadow(s.BoxShadow{Y: 4, Blur: 16, Color: s.RGBA(0, 0, 0, 0.2)}))
		ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
			ui.Text(t.Title).Style(s.FontWeight(s.Medium))
			if t.Description != "" {
				ui.Text(t.Description).Style(s.Opacity(0.75))
			}
		})
		if t.Action != "" {
			hover := s.Hover(s.Background(s.RGBA(128, 128, 128, 0.5)))
			t.ActionButton().Style(s.Padding(4, 10), s.Radius(6), s.Background(s.RGBA(128, 128, 128, 0.3)), hover).
				Children(func() { ui.Text(t.Action) })
			t.CloseButton().Label("Dismiss").Style(s.Padding(4), s.Radius(6), hover).
				Children(func() { ui.Icon(iconClose) })
		}
	})
}
