package app

import (
	"fmt"
	"log"
	"reflect"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/MuenYu/kioku/internal/library"
	"github.com/MuenYu/kioku/locales"
)

// deckView is a deck's page: its counts, its actions and its cards.
func (a *App) deckView(id string) {
	deck := func() library.Deck { return a.deck(id) }
	search := ui.NewSignal("")
	cards := ui.NewMemoFunc(func() []library.Card {
		a.revision.Get()
		list, err := a.lib.Cards(id)
		if err != nil {
			// A memo must not change signals, so this cannot show a toast.
			log.Printf("list the cards of deck %s: %v", id, err)
			return nil
		}
		return slices.DeleteFunc(list, func(c library.Card) bool { return !matches(c, search.Get()) })
	}, func(x, y []library.Card) bool { return reflect.DeepEqual(x, y) })

	ui.Shortcut(ui.Shift|ui.Cmd, ui.KeyN, func() { a.newCard(id) })
	ui.Column().Style(pageStyle).Children(func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Text(func() string { return deck().Name }).Style(title, s.Grow(1), s.SingleLine(true))
			iconButton(iconEdit, locales.DeckRename(), func() { a.renameDeck(deck()) })
			iconButton(iconDelete, locales.DeckDelete(), func() { a.deleteDeck(deck()) })
		})
		ui.Row().Style(s.Gap(14), s.Align(s.Stretch)).Children(func() {
			stat(locales.DeckStatToStudy(), func() int { return deck().Due }, s.Palette.Accent)
			stat(locales.DeckStatNew(), func() int { return deck().New }, s.Palette.Text)
			stat(locales.DeckStatTotal(), func() int { return deck().Total }, s.Palette.Text)
		})
		ui.Row().Style(s.Gap(10)).Children(func() {
			withIcon(ui.PrimaryButton(""), iconPlay, locales.DeckStudy()).Key("study-deck").
				Disabled(func() bool { return deck().Due == 0 }).OnClick(func() { a.startStudy(id) })
			withIcon(ui.Button(""), iconPlus, locales.DeckAddCard()).Key("add-card").
				Tooltip(ui.ShortcutText(ui.Shift|ui.Cmd, ui.KeyN)).OnClick(func() { a.newCard(id) })
			ui.Spacer()
			ui.SearchField(search).Placeholder(locales.DeckSearch()).Label(locales.DeckSearch()).Key("search-cards").Style(s.Width(220))
		})
		ui.Show(func() bool { return len(cards.Get()) > 0 }, func() {
			ui.List(cards, func(c library.Card) string { return c.ID }, func(c library.Card, _ ui.ListRow) {
				a.cardRow(c)
			}).Label(locales.DeckCards()).Style(panel, s.Overflow(s.Clip))
		}, func() {
			ui.Text(func() string {
				if search.Get() != "" {
					return locales.DeckNoMatch()
				}
				return locales.DeckEmpty()
			}).Style(muted, s.TextAlign(s.Center), s.Padding(40))
		})
	})
}

// matches tells whether a side of the card contains search: as it reads in the
// list, or in its Markdown, such as the address of a link.
func matches(c library.Card, search string) bool {
	search = strings.ToLower(strings.TrimSpace(search))
	for _, text := range []string{c.Front, c.Back} {
		if strings.Contains(strings.ToLower(text), search) || strings.Contains(strings.ToLower(firstLine(text)), search) {
			return true
		}
	}
	return false
}

func stat(label string, value func() int, color s.Color) {
	ui.Column().Style(panel, s.Grow(1), s.Padding(14, 18), s.Gap(2)).Children(func() {
		ui.Text(func() string { return fmt.Sprint(value()) }).
			Style(s.FontSize(24), s.FontWeight(s.Bold), s.TextColor(color))
		ui.Text(label).Style(small)
	})
}

func (a *App) cardRow(c library.Card) {
	ui.Row().Group().OnClick(func() { a.editCard(c) }).Style(
		s.Padding(10, 10, 10, 18), s.Gap(16), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Children(func() {
		ui.Text(firstLine(c.Front)).Style(s.Grow(1), s.Basis(0), s.SingleLine(true), s.FontWeight(s.Medium))
		ui.Text(firstLine(c.Back)).Style(s.Grow(1), s.Basis(0), s.SingleLine(true), muted)
		ui.Text(dueText(c.Schedule, ui.Current())).Style(small, s.Width(56), s.TextAlign(s.End))
		ui.Row().Style(s.Opacity(0), s.GroupHover(s.Opacity(1)), s.GroupFocusWithin(s.Opacity(1))).Children(func() {
			iconButton(iconDelete, locales.DeckDeleteCard(firstLine(c.Front)), func() { a.deleteCard(c) })
		})
	})
}

func dueText(schedule library.Schedule, c *ui.Context) string {
	wait := schedule.Due.Sub(c.Now())
	switch {
	case schedule.State == library.StateNew:
		return locales.CardNew()
	case wait <= 0:
		return locales.CardDue()
	}
	return cardDueIn.say(wait)
}
