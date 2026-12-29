package app

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/MuenYu/kioku/internal/library"
)

// Most of what a user does is tested in e2e/. Here are the promises that need
// time to pass, which these tests do by moving a clock.

// newTester shows the app over a library with one card, without a window.
func newTester(t *testing.T) *ui.Tester {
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
	deck, err := lib.CreateDeck("Geography")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lib.AddCard(deck.ID, "Capital of France?", "Paris"); err != nil {
		t.Fatal(err)
	}
	a, err := New(lib)
	if err != nil {
		t.Fatal(err)
	}
	tt = ui.NewTester(a.View, 1040, 720)
	t.Cleanup(func() {
		if reads := tt.Untracked(); len(reads) > 0 {
			t.Errorf("parts of the window that will never update: %v", reads)
		}
		tt.Close()
		lib.Close()
	})
	return tt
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

// "Easy says 8 days. I leave Kioku open, and want it to ask me then, not before."
func TestCardIsAskedAgainWhenItsButtonSaid(t *testing.T) {
	tt := newTester(t)
	click(t, tt, "Study now", "Show answer", "Easy, 8d", "Done")
	wantText(t, tt, "All caught up", "1 review today")

	const day = 24 * time.Hour
	tt.Advance(7 * day)
	wantText(t, tt, "All caught up", "0 reviews today")
	tt.Advance(day + time.Minute) // the counts are read again every minute
	wantText(t, tt, "1 card to study")
	click(t, tt, "Study now")
	wantText(t, tt, "Capital of France?")
}

// "I deleted a deck by mistake and only noticed after a break."
func TestUndoIsStillOfferedAfterABreak(t *testing.T) {
	tt := newTester(t)
	click(t, tt, "Geography", "Delete deck")
	wantText(t, tt, "Start with a deck")
	tt.Advance(time.Hour)
	click(t, tt, "Undo")
	wantText(t, tt, "1 card to study")
}

// "I want to read at a glance how long until a card returns." It takes months
// of studying to see the longer ones in the app.
func TestWaitingTimesAreShortAndReadable(t *testing.T) {
	const day = 24 * time.Hour
	for wait, want := range map[time.Duration]string{
		0: "1m", 10 * time.Minute: "10m", 5 * time.Hour: "5h", 8 * day: "8d", 90 * day: "3mo", 730 * day: "2.0y",
	} {
		if got := shortDuration(wait); got != want {
			t.Errorf("a wait of %v reads %q, want %q", wait, got, want)
		}
	}
}
