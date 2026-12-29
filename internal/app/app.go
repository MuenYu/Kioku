// Package app is Kioku's window: its state, and the views that show it.
//
// App holds the state in signals and has a method for everything the user can
// do. The other files hold one view each; they read the signals and call the
// methods.
package app

import (
	"errors"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/MuenYu/kioku/internal/library"
	"github.com/MuenYu/kioku/locales"
)

// activityDays is how many days the Today page shows: 26 whole weeks.
const activityDays = 26 * 7

// pageToday is the home page, as the sidebar names it. A deck's page is
// deckPage(id).
const pageToday = "today"

func deckPage(id string) string { return "deck/" + id }

// App is the state of the window.
type App struct {
	lib *library.Library

	page     *ui.Signal[string]
	decks    *ui.Signal[[]library.Deck]
	activity *ui.Signal[[]int]
	// revision grows with every change of the library. Views that query it
	// read this, to query again.
	revision *ui.Signal[int]

	study      *ui.Signal[*studyCard] // nil unless a session is on
	paletteOn  *ui.Signal[bool]
	deckEditor *ui.Signal[*deckDraft]
	cardEditor *ui.Signal[*cardDraft]
	askDiscard *ui.Signal[bool]      // whether to lose what cardEditor holds
	deleted    *ui.Signal[*deletion] // the latest one the user can undo

	window *ui.Context // set while the window is open
}

// New returns the state over an open library. It fails if the library cannot
// be read: there is no window yet to show the error in.
func New(lib *library.Library) (*App, error) {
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
		askDiscard: ui.NewSignal(false),
		deleted:    ui.NewSignal[*deletion](nil),
	}
	if err := a.recount(); err != nil {
		return nil, err
	}
	return a, nil
}

// refresh reads the library again after a change.
func (a *App) refresh() {
	a.report(a.recount())
	a.revision.Update(func(n int) int { return n + 1 })
}

// recount reads the counts again. They change with time alone, as cards become
// due and a new day starts.
func (a *App) recount() error {
	decks, err := a.lib.Decks()
	if err != nil {
		return err
	}
	activity, err := a.lib.Activity(activityDays)
	if err != nil {
		return err
	}
	a.decks.Set(decks)
	a.activity.Set(activity)
	return nil
}

// recountEveryMinute runs for as long as the window is open.
func (a *App) recountEveryMinute() {
	a.window.After(time.Minute, func() {
		if a.window != nil {
			a.report(a.recount())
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
		a.window.AddToast(ui.Toast{Title: locales.ErrorTitle(), Description: errorDetail(err), Type: "error"})
	}
	return err == nil
}

// errorDetail says what the user left out. Other errors are for whoever looks
// into them, and stay as they are.
func errorDetail(err error) string {
	switch {
	case errors.Is(err, library.ErrEmptyName):
		return locales.ErrorEmptyName()
	case errors.Is(err, library.ErrEmptyFront):
		return locales.ErrorEmptyFront()
	}
	return err.Error()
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
	a.offerUndo(locales.UndoDeletedDeck(d.Name), func() error { return a.lib.RestoreDeck(d.ID) })
}

// Cards

func (a *App) newCard(deckID string) {
	a.cardEditor.Set(&cardDraft{deckID: deckID, front: newSide(""), back: newSide("")})
}

func (a *App) editCard(c library.Card) {
	a.cardEditor.Set(&cardDraft{id: c.ID, deckID: c.DeckID, front: newSide(c.Front), back: newSide(c.Back)})
}

// saveCard saves the draft, and tells whether it could.
func (a *App) saveCard(draft *cardDraft) bool {
	var err error
	if draft.id == "" {
		_, err = a.lib.AddCard(draft.deckID, draft.front.markdown(), draft.back.markdown())
	} else {
		err = a.lib.EditCard(draft.id, draft.front.markdown(), draft.back.markdown())
	}
	if !a.report(err) {
		return false
	}
	a.refresh()
	return true
}

// closeCard closes the card's dialog, or asks first if text would be lost.
func (a *App) closeCard() {
	if a.cardEditor.Peek().unsaved() {
		a.askDiscard.Set(true)
		return
	}
	a.dropCard()
}

// dropCard closes the card's dialog, whatever is in it.
func (a *App) dropCard() {
	a.cardEditor.Peek().settled = true
	a.cardEditor.Set(nil)
}

func (a *App) deleteCard(c library.Card) {
	if !a.report(a.lib.DeleteCard(c.ID)) {
		return
	}
	a.refresh()
	a.offerUndo(locales.UndoDeletedCard(firstLine(c.Front)), func() error { return a.lib.RestoreCard(c.ID) })
}

// Study

// studyCard is one step of a study session: a card, first asked, then
// revealed. Each answer replaces it with the next one.
type studyCard struct {
	deckID    string // empty when studying every deck
	card      library.Card
	intervals map[library.Rating]string
	revealed  *ui.Signal[bool]
	reviews   []library.Review // this session's ratings that still count, newest last
	done      bool             // nothing is left; card is empty
}

// StudyAll starts a session over every deck.
func (a *App) StudyAll() { a.startStudy("") }

func (a *App) startStudy(deckID string) {
	if a.dueIn(deckID) == 0 {
		a.toast(locales.StudyNothing())
		return
	}
	a.showNext(deckID, nil)
}

// showNext goes on with the session, which has these reviews so far.
func (a *App) showNext(deckID string, reviews []library.Review) {
	card, err := a.lib.NextCard(deckID)
	if errors.Is(err, library.ErrNotFound) {
		a.study.Set(&studyCard{deckID: deckID, reviews: reviews, revealed: ui.NewSignal(false), done: true})
		return
	}
	if !a.report(err) {
		a.endStudy()
		return
	}
	a.showCard(deckID, reviews, card, false)
}

// showCard makes card the current one. If that fails it ends the session, as
// showNext does: the step on screen is over, and must not be rated again.
func (a *App) showCard(deckID string, reviews []library.Review, card library.Card, revealed bool) {
	intervals, err := a.lib.Intervals(card)
	if !a.report(err) {
		a.endStudy()
		return
	}
	step := &studyCard{
		deckID: deckID, reviews: reviews, card: card, revealed: ui.NewSignal(revealed),
		intervals: make(map[library.Rating]string, len(intervals)),
	}
	for rating, d := range intervals {
		step.intervals[rating] = waitTime.say(d)
	}
	a.study.Set(step)
}

func (a *App) answer(step *studyCard, rating library.Rating) {
	// A key pressed twice must not rate the next card, or this one again.
	if !step.revealed.Peek() || a.study.Peek() != step {
		return
	}
	review, err := a.lib.Answer(step.card.ID, rating)
	if !a.report(err) {
		return
	}
	a.refresh()
	a.showNext(step.deckID, append(step.reviews, review))
}

func (a *App) canUndoAnswer() bool {
	step := a.study.Get()
	return step != nil && len(step.reviews) > 0
}

// undoAnswer takes back the session's latest rating and asks for it again.
func (a *App) undoAnswer() {
	if !a.canUndoAnswer() {
		return
	}
	step := a.study.Peek()
	last := len(step.reviews) - 1
	card, err := a.lib.UndoAnswer(step.reviews[last])
	if !a.report(err) {
		return
	}
	a.refresh()
	a.showCard(step.deckID, step.reviews[:last], card, true)
}

// endStudy leaves the session, and with it the chance to undo its ratings.
func (a *App) endStudy() { a.study.Set(nil) }
