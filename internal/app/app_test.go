package app

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"
	"github.com/egoist/mygo/ui"

	"github.com/MuenYu/kioku/internal/library"
)

// Most of what a user does is tested in e2e/. Here are the promises that need
// time to pass, which these tests do by moving a clock, or something to fail.

// newTester shows the app over a library with one card, without a window.
func newTester(t *testing.T) *ui.Tester {
	t.Helper()
	tt, _, _ := newFaultyTester(t, "Capital of France?")
	return tt
}

// newFaultyTester is newTester with these cards and two ways to cause trouble:
// broken runs SQL on the library's file, and skew is added to its clock.
func newFaultyTester(t *testing.T, fronts ...string) (_ *ui.Tester, broken func(sql string), skew *time.Duration) {
	t.Helper()
	skew = new(time.Duration)
	// The library and the view must agree on the time: the tester's.
	var tt *ui.Tester
	now := func() time.Time {
		if tt == nil {
			return time.Unix(1_000_000, 0) // where a tester's clock starts
		}
		return tt.Now().Add(*skew)
	}
	path := filepath.Join(t.TempDir(), "kioku.db")
	lib, err := library.Open(path, now)
	if err != nil {
		t.Fatal(err)
	}
	deck, err := lib.CreateDeck("Geography")
	if err != nil {
		t.Fatal(err)
	}
	for _, front := range fronts {
		if _, err := lib.AddCard(deck.ID, front, "The answer"); err != nil {
			t.Fatal(err)
		}
	}
	db, err := sqlite.Open(t.Context(), path, sqlite.OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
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
	return tt, func(sql string) {
		t.Helper()
		if _, err := db.Execute(t.Context(), sql); err != nil {
			t.Fatal(err)
		}
	}, skew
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

// "I rated a card and an error came up. My rating was saved, so I must not be
// able to give it twice."
func TestSavedRatingCannotBeGivenTwiceWhenTheNextCardFailsToLoad(t *testing.T) {
	tt, broken, _ := newFaultyTester(t, "Capital of France?", "Capital of Japan?")
	click(t, tt, "Study now", "Show answer")
	broken("UPDATE cards SET state = 99 WHERE front = 'Capital of Japan?'") // no such state
	click(t, tt, "Easy, 8d")
	wantText(t, tt, "Something went wrong", "1 review today", "1 card to study")
	tt.Key(0, ui.Key4)
	tt.Advance(time.Second)
	wantText(t, tt, "1 review today")
}

// "Saving my rating failed, and so did my undo. I want to be told, stay where I
// am and try again."
func TestUserStaysOnTheCardWhenSavingFails(t *testing.T) {
	tt, broken, _ := newFaultyTester(t, "Capital of France?")
	full := "CREATE TRIGGER full BEFORE UPDATE ON cards BEGIN SELECT RAISE(ABORT, 'disk full'); END"
	click(t, tt, "Study now", "Show answer")
	broken(full)
	click(t, tt, "Easy, 8d")
	wantText(t, tt, "Something went wrong", "Capital of France?", "The answer", "1 card left")
	broken("DROP TRIGGER full")
	click(t, tt, "Easy, 8d")
	wantText(t, tt, "You finished 1 review.")

	broken(full)
	click(t, tt, "Undo rating")
	wantText(t, tt, "Something went wrong", "You finished 1 review.")
	broken("DROP TRIGGER full")
	click(t, tt, "Undo rating")
	wantText(t, tt, "Capital of France?", "The answer", "1 card left")
}

// "My rating was undone, but Kioku cannot tell when the card would return." It
// cannot if the computer's clock went back to before the card's last review.
func TestSessionEndsWhenAnUndoneCardCannotBeShown(t *testing.T) {
	tt, _, skew := newFaultyTester(t, "Capital of France?")
	click(t, tt, "Study now", "Show answer", "Again, 1m", "Show answer", "Good, 10m")
	*skew = -time.Hour
	click(t, tt, "Undo rating")
	wantText(t, tt, "Something went wrong", "1 review today")
	if tt.HasText("Undo rating") {
		t.Error("the session is still on")
	}
}

// "I held U a moment too long. I want one rating back, not all of them."
func TestHoldingTheUndoKeyUndoesOneRating(t *testing.T) {
	tt, _, _ := newFaultyTester(t, "Capital of France?", "Capital of Japan?")
	click(t, tt, "Study now", "Show answer", "Easy, 8d", "Show answer", "Easy, 8d")
	wantText(t, tt, "You finished 2 reviews.")
	tt.KeyPress(0, ui.KeyU)
	for range 5 {
		tt.KeyRepeat(0, ui.KeyU)
	}
	tt.KeyRelease(0, ui.KeyU)
	tt.Advance(time.Second)
	wantText(t, tt, "Capital of Japan?", "1 card left")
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
