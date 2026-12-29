package app

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/MuenYu/kioku/internal/library"
)

type deck = library.Deck

func deckID(d deck) string { return d.ID }

// todayView is the home page: what is due, the decks, and past activity.
func (a *App) todayView() {
	due := func() int { return a.dueIn("") }
	ui.Column().Style(pageStyle).Children(func() {
		ui.Text(greeting(ui.Current().Now())).Style(title)
		ui.Show(func() bool { return len(a.decks.Get()) == 0 }, a.welcome, func() {
			a.dueBanner(due)
			ui.Text("Decks").Style(heading)
			ui.Column().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(14)).Children(func() {
				ui.For(a.decks, deckID, a.deckTile)
			})
			ui.Text("Activity").Style(heading)
			a.activityPanel()
		})
	})
}

func (a *App) welcome() {
	ui.Column().Style(panel, s.Padding(48, 32), s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Icon(iconDeck).Style(s.Width(36), s.Height(36), s.TextColor(s.Palette.Accent))
		ui.Text("Start with a deck").Style(s.FontSize(18), s.FontWeight(s.Semibold))
		ui.Text("A deck holds the cards you want to remember. Kioku asks about each one just before you would forget it.").
			Style(muted, s.MaxWidth(380), s.TextAlign(s.Center), s.LineHeight(1.5))
		withIcon(ui.PrimaryButton(""), iconPlus, "Create a deck").Key("create-first-deck").OnClick(a.NewDeck)
	})
}

var bannerFill = s.LightDark(s.Hex("#e6f1ea"), s.Hex("#21332a"))

func (a *App) dueBanner(due func() int) {
	ui.Row().Style(panel, s.Background(bannerFill), s.BorderColor(s.Transparent), s.Padding(22, 26), s.Gap(16)).
		Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text(func() string {
					if due() == 0 {
						return "All caught up"
					}
					return count(due(), "card") + " to study"
				}).Style(s.FontSize(22), s.FontWeight(s.Bold))
				ui.Text(func() string {
					days := a.activity.Get()
					return count(days[len(days)-1], "review") + " today"
				}).Style(muted)
			})
			withIcon(ui.PrimaryButton(""), iconPlay, "Study now").Key("study-all").
				Style(s.Padding(10, 18)).
				Disabled(func() bool { return due() == 0 }).OnClick(a.StudyAll)
		})
}

func (a *App) deckTile(d deck) {
	ui.ButtonBase().Label(d.Name).OnClick(func() { a.goTo(deckPage(d.ID)) }).
		Style(panel, s.Direction(s.Vertical), s.Align(s.Stretch), s.Padding(18, 20), s.Gap(6),
			ui.Animate(&ui.Transition{Animation: ui.Snappy}),
			s.Hover(s.Y(-2), s.Shadow(s.BoxShadow{Y: 6, Blur: 18, Color: s.RGBA(0, 0, 0, 0.08)}))).
		Children(func() {
			ui.Text(d.Name).Style(s.FontSize(16), s.FontWeight(s.Semibold), s.SingleLine(true))
			ui.Row().Style(s.Gap(10)).Children(func() {
				ui.Text(count(d.Total, "card")).Style(small, s.Grow(1))
				if d.Due > 0 {
					ui.Text(fmt.Sprintf("%d due", d.Due)).
						Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
				} else if d.Total > 0 {
					ui.Icon(iconCheck).Style(s.TextColor(s.Palette.Accent))
				}
			})
		})
}

// activityPanel shows a square for each day, a column for each week: the more
// reviews, the stronger the color.
func (a *App) activityPanel() {
	summary := func() string {
		total := 0
		for _, n := range a.activity.Get() {
			total += n
		}
		return fmt.Sprintf("%s in the last %d weeks", count(total, "review"), activityDays/7)
	}
	ui.Column().Style(panel, s.Padding(20), s.Gap(12)).Children(func() {
		ui.Row().Style(s.Gap(4)).Children(func() {
			for week := range activityDays / 7 {
				ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
					for day := range 7 {
						ui.Box().Style(s.Height(14), s.Radius(4), s.Background(func() s.Color {
							return activityColor(a.activity.Get()[week*7+day])
						}))
					}
				})
			}
		})
		ui.Text(summary).Style(small)
	})
}

var activityShades = []s.Color{
	s.LightDark(s.Hex("#efece4"), s.Hex("#2f322e")),
	s.LightDark(s.Hex("#c3dfd0"), s.Hex("#2a4a3b")),
	s.LightDark(s.Hex("#84bda0"), s.Hex("#3b7a5b")),
	s.LightDark(s.Hex("#2f7d5b"), s.Hex("#5cb98d")),
}

func activityColor(reviews int) s.Color {
	switch {
	case reviews == 0:
		return activityShades[0]
	case reviews < 10:
		return activityShades[1]
	case reviews < 30:
		return activityShades[2]
	}
	return activityShades[3]
}
