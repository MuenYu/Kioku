package app

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/MuenYu/kioku/internal/library"
)

// newTester shows the app over an empty library, without a window.
func newTester(t *testing.T) (*App, *ui.Tester) {
	t.Helper()
	// The library and the view must agree on the time: the tester's.
	var tt *ui.Tester
	now := func() time.Time {
		if tt == nil {
			return time.Unix(1_000_000, 0) // where a tester's clock starts
		}
		return tt.Now()
	}
	lib, err := library.Open(filepath.Join(t.TempDir(), "kioku.db"), now)
	if err != nil {
		t.Fatal(err)
	}
	a, err := New(lib)
	if err != nil {
		t.Fatal(err)
	}
	tt = ui.NewTester(a.View, 1040, 720)
	t.Cleanup(func() {
		if reads := tt.Untracked(); len(reads) > 0 {
			t.Errorf("signals read outside a binding never update: %v", reads)
		}
		tt.Close()
		lib.Close()
	})
	return a, tt
}

func click(t *testing.T, tt *ui.Tester, labels ...string) {
	t.Helper()
	for _, label := range labels {
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %q: %v; the window shows %q", label, err, tt.Texts())
		}
		tt.Advance(time.Second)
	}
}

func wantText(t *testing.T, tt *ui.Tester, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if !tt.HasText(text) {
			t.Fatalf("no %q; the window shows %q", text, tt.Texts())
		}
	}
}

func (a *App) mustAdd(t *testing.T, deckName string, fronts ...string) library.Deck {
	t.Helper()
	d, err := a.lib.CreateDeck(deckName)
	if err != nil {
		t.Fatal(err)
	}
	for _, front := range fronts {
		if _, err := a.lib.AddCard(d.ID, front, "back of "+front); err != nil {
			t.Fatal(err)
		}
	}
	a.refresh()
	return d
}

func TestNewReturnsAReadError(t *testing.T) {
	lib, err := library.Open(filepath.Join(t.TempDir(), "kioku.db"), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	lib.Close()
	if _, err := New(lib); err == nil {
		t.Error("New hid that the library cannot be read")
	}
}

func TestStudyWithTheKeyboard(t *testing.T) {
	a, tt := newTester(t)
	a.mustAdd(t, "Words", "one", "two")
	tt.Frame()
	click(t, tt, "Study now")

	tt.Key(0, ui.Key4) // not revealed yet: rates nothing
	if got := a.study.Peek().answered; got != 0 {
		t.Fatalf("rated a card before its answer showed: %d", got)
	}
	for _, front := range []string{"one", "two"} {
		wantText(t, tt, front)
		tt.Key(0, ui.KeySpace)
		wantText(t, tt, "back of "+front)
		tt.Key(0, ui.Key4)
		tt.Advance(time.Second)
	}
	wantText(t, tt, "Well done", "You reviewed 2 cards")
	click(t, tt, "Done")
	wantText(t, tt, "All caught up", "2 reviews today")
}

func TestDeleteDeckCanBeUndone(t *testing.T) {
	a, tt := newTester(t)
	d := a.mustAdd(t, "Words", "one")
	a.goTo(deckPage(d.ID))
	tt.Frame()
	click(t, tt, "Delete deck")
	wantText(t, tt, "Start with a deck")
	click(t, tt, "Undo")
	wantText(t, tt, "1 card to study")
}

func TestEditingACard(t *testing.T) {
	a, tt := newTester(t)
	d := a.mustAdd(t, "Words", "one")
	a.goTo(deckPage(d.ID))
	tt.Frame()
	click(t, tt, "one")
	wantText(t, tt, "Edit card")
	tt.Type("!")
	click(t, tt, "Save")
	cards, err := a.lib.Cards(d.ID, "")
	if err != nil || len(cards) != 1 || cards[0].Front != "one!" {
		t.Errorf("cards %+v, %v", cards, err)
	}
}

func TestCountsFollowTime(t *testing.T) {
	a, tt := newTester(t)
	d := a.mustAdd(t, "Words", "one")
	tt.Frame()
	wantText(t, tt, "1 card to study")
	if _, err := a.lib.AddCard(d.ID, "two", ""); err != nil { // the app is not told
		t.Fatal(err)
	}
	tt.Advance(time.Minute)
	wantText(t, tt, "2 cards to study")
}

func TestShortDuration(t *testing.T) {
	const day = 24 * time.Hour
	for d, want := range map[time.Duration]string{
		0: "1m", 10 * time.Minute: "10m", 5 * time.Hour: "5h", 8 * day: "8d", 90 * day: "3mo", 730 * day: "2.0y",
	} {
		if got := shortDuration(d); got != want {
			t.Errorf("shortDuration(%v) = %q, want %q", d, got, want)
		}
	}
}
