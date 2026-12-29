package library

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

// clock is a time that tests move by hand.
type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func open(t *testing.T) (*Library, *clock) {
	t.Helper()
	c := &clock{time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)}
	l, err := Open(filepath.Join(t.TempDir(), "kioku.db"), c.now)
	check(t, err)
	t.Cleanup(func() { l.Close() })
	return l, c
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func addCard(t *testing.T, l *Library, deckID, front string) Card {
	t.Helper()
	c, err := l.AddCard(deckID, front, "back of "+front)
	check(t, err)
	return c
}

func addDeck(t *testing.T, l *Library, name string) Deck {
	t.Helper()
	d, err := l.CreateDeck(name)
	check(t, err)
	return d
}

func onlyDeck(t *testing.T, l *Library) Deck {
	t.Helper()
	decks, err := l.Decks()
	check(t, err)
	if len(decks) != 1 {
		t.Fatalf("got %d decks, want 1", len(decks))
	}
	return decks[0]
}

func TestDataSurvivesReopening(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kioku.db")
	l, err := Open(path, time.Now)
	check(t, err)
	deck := addDeck(t, l, "  Japanese ")
	card := addCard(t, l, deck.ID, "猫")
	answered, err := l.Answer(card.ID, Good)
	check(t, err)
	check(t, l.SetSetting("k", "v"))
	check(t, l.Close())

	l, err = Open(path, time.Now)
	check(t, err)
	defer l.Close()
	if got := onlyDeck(t, l); got.Name != "Japanese" || got.Total != 1 || got.New != 0 {
		t.Errorf("deck after reopening: %+v", got)
	}
	got, err := l.Card(card.ID)
	check(t, err)
	if got.Front != "猫" || got.Schedule.Stability != answered.Schedule.Stability ||
		got.Schedule.Due.UnixMilli() != answered.Schedule.Due.UnixMilli() {
		t.Errorf("card after reopening: %+v, want %+v", got, answered)
	}
	if v, _ := l.Setting("k"); v != "v" {
		t.Errorf("setting after reopening: %q", v)
	}
}

func TestOpenRefusesNewerSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kioku.db")
	l, err := Open(path, time.Now)
	check(t, err)
	_, err = l.db.Execute(t.Context(), "PRAGMA user_version = 999")
	check(t, err)
	check(t, l.Close())
	if _, err := Open(path, time.Now); err == nil {
		t.Error("opened a library of a newer schema")
	}
}

func TestBlankInputIsRefused(t *testing.T) {
	l, _ := open(t)
	if _, err := l.CreateDeck(" \n"); !errors.Is(err, ErrEmptyName) {
		t.Errorf("CreateDeck: %v", err)
	}
	deck := addDeck(t, l, "A")
	if _, err := l.AddCard(deck.ID, " ", "x"); !errors.Is(err, ErrEmptyFront) {
		t.Errorf("AddCard: %v", err)
	}
	if _, err := l.AddCard("missing", "x", "x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("AddCard to a missing deck: %v", err)
	}
}

func TestSearchMatchesBothSides(t *testing.T) {
	l, _ := open(t)
	deck := addDeck(t, l, "A")
	addCard(t, l, deck.ID, "Hello")
	addCard(t, l, deck.ID, "100%")
	for search, want := range map[string]int{"": 2, "hello": 1, "BACK OF": 2, "%": 1, "_": 0} {
		cards, err := l.Cards(deck.ID, search)
		check(t, err)
		if len(cards) != want {
			t.Errorf("search %q found %d cards, want %d", search, len(cards), want)
		}
	}
}

func TestDeleteAndRestore(t *testing.T) {
	l, _ := open(t)
	deck := addDeck(t, l, "A")
	card := addCard(t, l, deck.ID, "x")

	check(t, l.DeleteCard(card.ID))
	if d := onlyDeck(t, l); d.Total != 0 || d.Due != 0 {
		t.Errorf("deleted card still counted: %+v", d)
	}
	check(t, l.RestoreCard(card.ID))
	check(t, l.DeleteDeck(deck.ID))
	if _, err := l.NextCard(""); !errors.Is(err, ErrNotFound) {
		t.Errorf("a deleted deck's card is still studied: %v", err)
	}
	check(t, l.RestoreDeck(deck.ID))
	if d := onlyDeck(t, l); d.Total != 1 {
		t.Errorf("restored deck: %+v", d)
	}
}

func TestStudySession(t *testing.T) {
	l, clock := open(t)
	deck := addDeck(t, l, "A")
	first, second := addCard(t, l, deck.ID, "first"), addCard(t, l, deck.ID, "second")

	next := func() string {
		t.Helper()
		c, err := l.NextCard(deck.ID)
		if errors.Is(err, ErrNotFound) {
			return ""
		}
		check(t, err)
		return c.Front
	}
	answer := func(c Card, r Rating) Card {
		t.Helper()
		c, err := l.Answer(c.ID, r)
		check(t, err)
		return c
	}

	if got := next(); got != "first" {
		t.Fatalf("next = %q, want first", got)
	}
	answer(first, Again)
	if got := next(); got != "second" {
		t.Fatalf("a due card must come before one learned ahead: next = %q", got)
	}
	second = answer(second, Easy)
	if got := next(); got != "first" {
		t.Fatalf("a card being learned must return in the same session: next = %q", got)
	}
	answer(first, Easy)
	if got := next(); got != "" {
		t.Fatalf("the session should be over, got %q", got)
	}
	if d := onlyDeck(t, l); d.Due != 0 || d.New != 0 {
		t.Errorf("after the session: %+v", d)
	}

	clock.t = second.Schedule.Due
	if d := onlyDeck(t, l); d.Due == 0 {
		t.Error("the card did not become due on its day")
	}
}

func TestIntervalsMatchAnswers(t *testing.T) {
	l, clock := open(t)
	deck := addDeck(t, l, "A")
	card := addCard(t, l, deck.ID, "x")
	intervals, err := l.Intervals(card)
	check(t, err)
	if !(intervals[Again] < intervals[Hard] && intervals[Hard] < intervals[Good] && intervals[Good] < intervals[Easy]) {
		t.Errorf("intervals do not grow with the rating: %v", intervals)
	}
	answered, err := l.Answer(card.ID, Good)
	check(t, err)
	if got := answered.Schedule.Due.Sub(clock.t); got != intervals[Good] {
		t.Errorf("due in %v, the preview said %v", got, intervals[Good])
	}
}

func TestActivityCountsLocalDays(t *testing.T) {
	l, clock := open(t)
	clock.t = time.Date(2026, 3, 1, 23, 30, 0, 0, time.FixedZone("UTC+11", 11*3600))
	deck := addDeck(t, l, "A")
	card := addCard(t, l, deck.ID, "x")
	_, err := l.Answer(card.ID, Again)
	check(t, err)
	clock.t = clock.t.Add(time.Hour) // past midnight
	for range 2 {
		_, err := l.Answer(card.ID, Again)
		check(t, err)
	}
	got, err := l.Activity(3)
	check(t, err)
	if want := [3]int{0, 1, 2}; [3]int(got) != want {
		t.Errorf("activity = %v, want %v", got, want)
	}
}
