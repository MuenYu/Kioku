// Package app is Kioku's window: its state, and the views that show it.
//
// App holds the state in signals and has a method for everything the user can
// do. The other files hold one view each; they read the signals and call the
// methods.
package app

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/MuenYu/kioku/internal/library"
	"github.com/MuenYu/kioku/internal/plugin"
)

// activityDays is how many days the Today page shows: 26 whole weeks.
const activityDays = 26 * 7

// Pages, as the sidebar names them. A deck's page is deckPage(id).
const (
	pageToday   = "today"
	pagePlugins = "plugins"
)

func deckPage(id string) string { return "deck/" + id }

// App is the state of the window.
type App struct {
	lib     *library.Library
	plugins *plugin.Host

	page     *ui.Signal[string]
	decks    *ui.Signal[[]library.Deck]
	activity *ui.Signal[[]int]
	// revision grows with every change of the library or the plugins.
	// Views that query them read it, to query again.
	revision *ui.Signal[int]

	study      *ui.Signal[*studyCard] // nil unless a session is on
	paletteOn  *ui.Signal[bool]
	deckEditor *ui.Signal[*deckDraft]
	cardEditor *ui.Signal[*cardDraft]

	window *ui.Context // set while the window is open
}

// New returns the state over an open library, with user plugins in pluginDir.
func New(lib *library.Library, pluginDir string) *App {
	a := &App{
		lib:        lib,
		page:       ui.NewSignal(pageToday),
		decks:      ui.NewSignalFunc([]library.Deck(nil), slices.Equal),
		activity:   ui.NewSignalFunc(make([]int, activityDays), slices.Equal),
		revision:   ui.NewSignal(0),
		study:      ui.NewSignal[*studyCard](nil),
		paletteOn:  ui.NewSignal(false),
		deckEditor: ui.NewSignal[*deckDraft](nil),
		cardEditor: ui.NewSignal[*cardDraft](nil),
	}
	a.plugins = plugin.NewHost(lib, pluginDir, a.toast)
	a.refresh()
	return a
}

// refresh reads the library again after a change.
func (a *App) refresh() {
	a.recount()
	a.revision.Update(func(n int) int { return n + 1 })
}

// recount reads the counts again. They change with time alone, as cards become
// due and a new day starts.
func (a *App) recount() {
	if decks, err := a.lib.Decks(); a.report(err) {
		a.decks.Set(decks)
	}
	if activity, err := a.lib.Activity(activityDays); a.report(err) {
		a.activity.Set(activity)
	}
}

// recountEveryMinute runs for as long as the window is open.
func (a *App) recountEveryMinute() {
	a.window.After(time.Minute, func() {
		if a.window != nil {
			a.recount()
			a.recountEveryMinute()
		}
	})
}

// toast shows a short message.
func (a *App) toast(message string) {
	if a.window != nil {
		a.window.Toast(message)
	}
}

// report shows an error to the user, and tells whether there was none.
func (a *App) report(err error) bool {
	if err != nil && a.window != nil {
		a.window.AddToast(ui.Toast{Title: "Something went wrong", Description: err.Error(), Type: "error"})
	}
	return err == nil
}

// deck finds a deck by ID. Bindings that call it follow the decks.
func (a *App) deck(id string) library.Deck {
	for _, d := range a.decks.Get() {
		if d.ID == id {
			return d
		}
	}
	return library.Deck{}
}

// dueIn counts the cards to study now in a deck, or in all if deckID is empty.
func (a *App) dueIn(deckID string) int {
	due := 0
	for _, d := range a.decks.Get() {
		if deckID == "" || d.ID == deckID {
			due += d.Due
		}
	}
	return due
}

func (a *App) goTo(page string) {
	a.study.Set(nil)
	a.page.Set(page)
}

// Decks

// deckDraft is the deck being created (no id) or renamed.
type deckDraft struct {
	id   string
	name *ui.Signal[string]
}

// NewDeck asks for the name of a new deck.
func (a *App) NewDeck() { a.deckEditor.Set(&deckDraft{name: ui.NewSignal("")}) }

func (a *App) renameDeck(d library.Deck) {
	a.deckEditor.Set(&deckDraft{id: d.ID, name: ui.NewSignal(d.Name)})
}

func (a *App) saveDeck(draft *deckDraft) {
	if draft.id != "" {
		if a.report(a.lib.RenameDeck(draft.id, draft.name.Peek())) {
			a.deckEditor.Set(nil)
			a.refresh()
		}
		return
	}
	deck, err := a.lib.CreateDeck(draft.name.Peek())
	if a.report(err) {
		a.deckEditor.Set(nil)
		a.refresh()
		a.goTo(deckPage(deck.ID))
	}
}

func (a *App) deleteDeck(d library.Deck) {
	if !a.report(a.lib.DeleteDeck(d.ID)) {
		return
	}
	a.goTo(pageToday)
	a.refresh()
	a.window.ToastAction(fmt.Sprintf("Deleted “%s”", d.Name), "Undo", func() {
		a.report(a.lib.RestoreDeck(d.ID))
		a.refresh()
	})
}

// Cards

// cardDraft is the card being written (no id) or edited.
type cardDraft struct {
	id          string
	deckID      string
	front, back *ui.Signal[string]
}

func (a *App) newCard(deckID string) {
	a.cardEditor.Set(&cardDraft{deckID: deckID, front: ui.NewSignal(""), back: ui.NewSignal("")})
}

func (a *App) editCard(c library.Card) {
	a.cardEditor.Set(&cardDraft{id: c.ID, deckID: c.DeckID, front: ui.NewSignal(c.Front), back: ui.NewSignal(c.Back)})
}

// saveCard saves the draft, and tells whether it could.
func (a *App) saveCard(draft *cardDraft) bool {
	var err error
	if draft.id == "" {
		_, err = a.lib.AddCard(draft.deckID, draft.front.Peek(), draft.back.Peek())
	} else {
		err = a.lib.EditCard(draft.id, draft.front.Peek(), draft.back.Peek())
	}
	if !a.report(err) {
		return false
	}
	a.refresh()
	return true
}

func (a *App) deleteCard(c library.Card) {
	if !a.report(a.lib.DeleteCard(c.ID)) {
		return
	}
	a.refresh()
	a.window.ToastAction("Card deleted", "Undo", func() {
		a.report(a.lib.RestoreCard(c.ID))
		a.refresh()
	})
}

// Study

// studyCard is one step of a study session: a card, first asked, then
// revealed. Each answer replaces it with the next one.
type studyCard struct {
	deckID      string // empty when studying every deck
	card        library.Card
	front, back string // as the plugins render them
	intervals   map[library.Rating]string
	revealed    *ui.Signal[bool]
	answered    int  // cards rated so far in this session
	done        bool // nothing is left; card is empty
}

// StudyAll starts a session over every deck.
func (a *App) StudyAll() { a.startStudy("") }

func (a *App) startStudy(deckID string) {
	if a.dueIn(deckID) == 0 {
		a.toast("Nothing to study right now")
		return
	}
	a.showNext(deckID, 0)
}

func (a *App) showNext(deckID string, answered int) {
	step := &studyCard{deckID: deckID, answered: answered, revealed: ui.NewSignal(false)}
	card, err := a.lib.NextCard(deckID)
	if errors.Is(err, library.ErrNotFound) {
		step.done = true
		a.study.Set(step)
		return
	}
	if !a.report(err) {
		return
	}
	intervals, err := a.lib.Intervals(card)
	if !a.report(err) {
		return
	}
	step.card = card
	step.front, step.back = a.plugins.Render(card.Front, card.Back)
	step.intervals = make(map[library.Rating]string, len(intervals))
	for rating, d := range intervals {
		step.intervals[rating] = shortDuration(d)
	}
	a.study.Set(step)
}

func (a *App) answer(step *studyCard, rating library.Rating) {
	// A key pressed twice must not rate the next card, or this one again.
	if !step.revealed.Peek() || a.study.Peek() != step {
		return
	}
	card, err := a.lib.Answer(step.card.ID, rating)
	if !a.report(err) {
		return
	}
	a.plugins.Reviewed(card, rating)
	a.refresh()
	a.showNext(step.deckID, step.answered+1)
}

func (a *App) endStudy() { a.study.Set(nil) }

// Plugins

func (a *App) setPluginEnabled(id string, on bool) {
	a.report(a.plugins.SetEnabled(id, on))
	a.refresh()
}

func (a *App) reloadPlugins() {
	a.plugins.Reload()
	a.refresh()
	a.toast("Plugins reloaded")
}

func (a *App) runCommand(id string) {
	a.report(a.plugins.Run(id))
	a.refresh()
}
