package app

import (
	"fmt"
	"path/filepath"
	"strings"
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

// newLibraryTester shows the app over an empty deck, and gives the library to
// tests about what Kioku keeps.
func newLibraryTester(t *testing.T) (_ *ui.Tester, _ *library.Library, deckID string) {
	t.Helper()
	lib, err := library.Open(filepath.Join(t.TempDir(), "kioku.db"), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	deck, err := lib.CreateDeck("Geography")
	if err != nil {
		t.Fatal(err)
	}
	a, err := New(lib)
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(a.View, 1040, 720)
	t.Cleanup(func() {
		tt.Close()
		lib.Close()
	})
	return tt, lib, deck.ID
}

// field returns what a text field reads.
func field(tt *ui.Tester, label string) string {
	info, _ := tt.AccessByRole(ui.RoleTextField, label)
	return info.Value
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

// "I finished, left Kioku open, and come back when my cards are due again."
func TestFinishedSessionOffersTheCardsThatBecameDue(t *testing.T) {
	tt, _, _ := newFaultyTester(t, "Capital of France?", "Capital of Japan?")
	click(t, tt, "Study now", "Show answer", "Easy, 8d", "Show answer", "Easy, 8d")
	wantText(t, tt, "You finished 2 reviews. Come back when the next ones are due.")
	tt.Advance(8*24*time.Hour + time.Minute)
	wantText(t, tt, "You finished 2 reviews. There is more to study now: 2 cards.")
	click(t, tt, "Keep studying")
	wantText(t, tt, "Capital of France?", "2 cards left")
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

// "I look for my decks." The sidebar and the home page both have them.
func TestUserSeesTheDecksInTheSidebarAndOnTheHomePage(t *testing.T) {
	tt := newTester(t)
	headings := 0
	for _, text := range tt.Texts() {
		if text == "Decks" {
			headings++
		}
	}
	if headings != 2 {
		t.Errorf("%d headings read “Decks”; the window shows %q", headings, tt.Texts())
	}
	if !tt.HasExactText("1 card") { // on the deck's tile
		t.Errorf("the deck does not say how many cards it has; the window shows %q", tt.Texts())
	}
}

// "I open Kioku early and late, and it greets me."
func TestHomePageGreetsByTheTimeOfDay(t *testing.T) {
	tt := newTester(t)
	for _, test := range []struct {
		hour     int
		greeting string
	}{
		{0, "Good evening"}, {4, "Good evening"}, {5, "Good morning"}, {11, "Good morning"},
		{12, "Good afternoon"}, {17, "Good afternoon"}, {18, "Good evening"}, {23, "Good evening"},
	} {
		now := tt.Now()
		then := time.Date(now.Year(), now.Month(), now.Day()+1, test.hour, 30, 0, 0, now.Location())
		tt.Advance(then.Sub(now))
		click(t, tt, "Geography", "Today")
		if !tt.HasExactText(test.greeting) {
			t.Errorf("no %q at %d:30; the window shows %q", test.greeting, test.hour, tt.Texts())
		}
	}
}

// "I have studied for years. My deck and the buttons should still tell me when
// each card returns, and the home page how much I did."
func TestLongWaitsAndLargeNumbersAreReadable(t *testing.T) {
	const (
		hour = 60 * 60 * 1000 // in milliseconds, as the library stores times
		day  = 24 * hour
	)
	waits := []struct {
		front string
		due   int64 // from now
		text  string
	}{
		{"Overdue", -day, "Due"}, {"Later today", 5 * hour, "in 5h"}, {"Next week", 8 * day, "in 8d"},
		{"Next season", 100 * day, "in 3mo"}, {"In two years", 730 * day, "in 2.0y"},
	}
	var fronts []string
	for _, wait := range waits {
		fronts = append(fronts, wait.front)
	}
	tt, broken, _ := newFaultyTester(t, fronts...)
	now := tt.Now().UnixMilli()
	for _, wait := range waits {
		// Remembered for 200 days so far, so that the next waits are long.
		broken(fmt.Sprintf(`UPDATE cards SET state = 2, stability = 200, difficulty = 5, reps = 9,
			last_reviewed_at = %d, due_at = %d WHERE front = '%s'`, now-200*day, now+wait.due, wait.front))
	}
	broken(fmt.Sprintf(`WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 1200)
		INSERT INTO reviews (id, card_id, rating, reviewed_at) SELECT 'r' || i, (SELECT id FROM cards LIMIT 1), 3, %d FROM n`, now-day))
	tt.Advance(time.Minute + time.Second) // the counts are read again every minute
	wantText(t, tt, "1200 reviews in the last 26 weeks", "1 card to study")
	for _, text := range []string{"5 cards", "1 due"} { // on the deck's tile
		if !tt.HasExactText(text) {
			t.Errorf("no %q; the window shows %q", text, tt.Texts())
		}
	}

	click(t, tt, "Geography")
	for _, wait := range waits {
		if !tt.HasExactText(wait.text) {
			t.Errorf("no %q; the window shows %q", wait.text, tt.Texts())
		}
	}
	click(t, tt, "Study", "Show answer")
	wantText(t, tt, "Again, 10m", "Hard, 12mo", "Good, 1.3y", "Easy, 1.9y")
}

// "I want to read at a glance how long until a card returns." It takes months
// of studying to see the longer ones in the app.
func TestWaitingTimesAreShortAndReadable(t *testing.T) {
	const day = 24 * time.Hour
	for wait, want := range map[time.Duration]string{
		0: "1m", 10 * time.Minute: "10m", 5 * time.Hour: "5h", 8 * day: "8d", 90 * day: "3mo", 730 * day: "2.0y",
	} {
		if got := waitTime.say(wait); got != want {
			t.Errorf("a wait of %v reads %q, want %q", wait, got, want)
		}
	}
}

// "I open a card I wrote long ago and correct its answer. The question must stay
// just as it is stored: Kioku may not write it anew in its own notation."
func TestOnlyTheSideThatWasChangedIsWrittenAnew(t *testing.T) {
	const front = "* a\n* b\n\n---\n\nsee[^1] \\(y\\)\n\n[^1]: note"
	tt, lib, deckID := newLibraryTester(t)
	card, err := lib.AddCard(deckID, front, "The answer")
	if err != nil {
		t.Fatal(err)
	}
	wantStored := func(back string) {
		t.Helper()
		got, err := lib.Card(card.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Front != front || got.Back != back {
			t.Errorf("the library has %q and %q, want %q and %q", got.Front, got.Back, front, back)
		}
	}

	const row = "a b see[1] (y) [1] note"
	click(t, tt, "Geography", row, "Save")
	wantStored("The answer")

	click(t, tt, row)
	tt.Type("x") // and taken back
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyTab)
	tt.Type("s")
	click(t, tt, "Save")
	wantStored("The answers")
}

// "Saving failed. I want to be told, and to still have what I wrote."
func TestTextIsKeptWhenSavingFails(t *testing.T) {
	tt, broken, _ := newFaultyTester(t, "Capital of France?")
	click(t, tt, "Geography", "Capital of France?")
	tt.Type(" Really?")
	broken("CREATE TRIGGER full BEFORE UPDATE ON cards BEGIN SELECT RAISE(ABORT, 'disk full'); END")
	click(t, tt, "Save")
	wantText(t, tt, "Something went wrong")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	wantText(t, tt, "Discard what you wrote?")
	click(t, tt, "Keep editing")
	if got := field(tt, "Front"); got != "Capital of France? Really?" {
		t.Errorf("the field reads %q", got)
	}
	broken("DROP TRIGGER full")
	click(t, tt, "Save")
	wantText(t, tt, "Capital of France? Really?")
	if tt.HasText("Edit card") {
		t.Error("the card was not saved")
	}
}

// "I paste what I copied elsewhere." Not in e2e/: it would replace what the
// person running the tests has copied.
func TestPastedMarkdownIsFormatted(t *testing.T) {
	for _, test := range []struct{ name, before, copied, field string }{
		{"Markdown", "", "# Paris\n\n- on the **Seine**", "Paris\non the Seine"},
		{"text without marks", "", "Paris\non the Seine", "Paris\non the Seine"},
		{"code within Markdown", "", "In Go:\n\n    x := 1\n\n        y := 2", "In Go:\nx := 1\n\n    y := 2"},
		{"a program, not Markdown", "", "class A:\n    x = 1\n\n    y = 2", "class A:\n    x = 1\n\n    y = 2"},
		{"text without marks but with a gap", "", "Paris\n\non the Seine", "Paris\n\non the Seine"},
		{"Markdown into code", "```\n", "# not a heading", "# not a heading"},
	} {
		t.Run(test.name, func(t *testing.T) {
			for way, paste := range map[string]func(tt *ui.Tester){
				"by key":  func(tt *ui.Tester) { tt.Key(ui.Cmd, ui.KeyV) },
				"by menu": func(tt *ui.Tester) { tt.Command("paste") },
			} {
				tt := newTester(t)
				click(t, tt, "Geography", "Add card")
				for _, r := range test.before {
					if r == '\n' {
						tt.Key(0, ui.KeyEnter)
					} else {
						tt.Type(string(r))
					}
				}
				tt.SetClipboard(test.copied)
				paste(tt)
				tt.Frame()
				if got := field(tt, "Front"); got != test.field {
					t.Errorf("%s: the field reads %q, want %q", way, got, test.field)
				}
				tt.Key(ui.Cmd, ui.KeyZ) // it was the wrong text
				tt.Frame()
				if got := field(tt, "Front"); got != "" {
					t.Errorf("%s: after undoing it the field reads %q", way, got)
				}
			}
		})
	}
}

// "I paste code. When I study, it must be code, line by line as I copied it."
func TestPastedCodeIsCodeInStudy(t *testing.T) {
	for _, test := range []struct{ name, copied, code string }{
		{"indented", "    x := 1\n\n    if x > 0 {\n        y := 2\n    }", "x := 1\n\nif x > 0 {\n    y := 2\n}\n"},
		{"fenced", "```go\n\nx := 1\n\n\n  # literal\n\ty\n\n\n```", "\nx := 1\n\n\n  # literal\n\ty\n\n\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			tt, _, _ := newFaultyTester(t) // no other card
			click(t, tt, "Geography", "Add card")
			tt.Type("Read this")
			tt.Key(0, ui.KeyTab)
			tt.SetClipboard(test.copied)
			tt.Key(ui.Cmd, ui.KeyV)
			click(t, tt, "Add card", "Done", "Read this") // and open it again
			if got, want := field(tt, "Back"), strings.TrimSuffix(test.code, "\n"); got != want {
				t.Errorf("the field reads %q, want %q", got, want)
			}
			tt.Type("!") // a changed front must not matter
			click(t, tt, "Save", "Study", "Show answer", "Copy code")
			if got := tt.Clipboard(); got != test.code {
				t.Errorf("the code in study is %q, want %q", got, test.code)
			}
		})
	}
}

// "I paste between words I already wrote. Code must be a block of its own, and my
// words must stay as they were."
func TestPastedBlocksDoNotMixWithTheWordsAroundThem(t *testing.T) {
	const code = "```go\nx := 1\n\n```"
	for _, test := range []struct {
		name, before, after, copied, stored string
	}{
		{"code between words", "start", "end", code, "start\n\n" + code + "\n\nend"},
		{"code in a quote", "> start", "end", code, "> start\n\n" + code + "\n\n> end"},
		{"code in a list", "- start", "end", code, "- start\n\n" + code + "\n\n- end"},
		{"code after words", "start", "", code, "start\n\n" + code},
		{"code before words", "", "end", code, code + "\n\nend"},
		{"code alone", "", "", code, code},
		{"code after a word of its own", "start", "end", "is\n\n" + code, "startis\n\n" + code + "\n\nend"},
		{"a heading between words", "start", "end", "# Paris", "start\n\n# Paris\n\nend"},
		{"a list between words", "start", "end", "- Paris\n- Lyon", "start\n\n- Paris\n- Lyon\n\nend"},
		{"bold words within a line", "start ", " end", "**Paris**", "start **Paris** end"},
		{"bold words at the start of a heading", "# ", "end", "**Paris**", "# **Paris**end"},
		{"bold words at the start of a quote", "> ", "end", "**Paris**", "> **Paris**end"},
		{"bold words at the start of a list item", "- ", "end", "**Paris**", "- **Paris**end"},
		{"bold words after a heading", "# start", "", "**Paris**", "# start**Paris**"},
		{"code and bold words in a heading", "# start", "end", code + "\n\n**Paris**", "# start\n\n" + code + "\n\n# **Paris**end"},
		{"two paragraphs after a heading", "# start", "", "**Paris**\n\nLyon", "# start**Paris**\n\nLyon"},
	} {
		t.Run(test.name, func(t *testing.T) {
			tt, lib, deckID := newLibraryTester(t)
			click(t, tt, "Geography", "Add card")
			for _, r := range test.before + test.after {
				tt.Type(string(r))
			}
			for range test.after {
				tt.Key(0, ui.KeyLeft)
			}
			written := field(tt, "Front")
			tt.SetClipboard(test.copied)
			tt.Key(ui.Cmd, ui.KeyV)
			pasted := field(tt, "Front")
			tt.Key(ui.Cmd, ui.KeyZ) // all of it at once
			if got := field(tt, "Front"); got != written {
				t.Errorf("after undoing it the field reads %q, want %q", got, written)
			}
			tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
			if got := field(tt, "Front"); got != pasted {
				t.Errorf("after doing it again the field reads %q, want %q", got, pasted)
			}
			click(t, tt, "Add card")
			cards, err := lib.Cards(deckID)
			if err != nil || len(cards) != 1 {
				t.Fatalf("got %d cards, %v", len(cards), err)
			}
			if got := cards[0].Front; got != test.stored {
				t.Errorf("the card is %q, want %q", got, test.stored)
			}
			if !strings.Contains(test.copied, code) {
				return
			}
			click(t, tt, "Done", "Study", "Copy code")
			if got := tt.Clipboard(); got != "x := 1\n\n" {
				t.Errorf("the code in study is %q", got)
			}
			after := test.after
			if strings.HasSuffix(test.copied, "**Paris**") {
				after = "Paris" + after
			}
			if test.before != "" && test.after != "" && !tt.HasExactText(after) {
				t.Errorf("no %q after the code; the window shows %q", after, tt.Texts())
			}
		})
	}
}

// "I select what I wrote and paste over it."
func TestPastedCodeReplacesTheSelection(t *testing.T) {
	tt, lib, deckID := newLibraryTester(t)
	click(t, tt, "Geography", "Add card")
	for _, r := range "start old" {
		tt.Type(string(r))
	}
	tt.Key(0, ui.KeyEnter)
	for _, r := range "> old end" {
		tt.Type(string(r))
	}
	for range " end" {
		tt.Key(0, ui.KeyLeft)
	}
	for range "old\nold" { // from the quote back into the first line
		tt.Key(ui.Shift, ui.KeyLeft)
	}
	tt.SetClipboard("```\nx := 1\n```")
	tt.Key(ui.Cmd, ui.KeyV)
	click(t, tt, "Add card")
	cards, err := lib.Cards(deckID)
	if err != nil || len(cards) != 1 {
		t.Fatalf("got %d cards, %v", len(cards), err)
	}
	if got, want := cards[0].Front, "start \n\n```\nx := 1\n```\n\n> &#32;end"; got != want {
		t.Errorf("the card is %q, want %q", got, want)
	}
}

// "I write Chinese with Pinyin." The input method shows the letters first, then
// puts the characters in their place.
func TestInputMethodWritesIntoFormattedText(t *testing.T) {
	tt := newTester(t)
	click(t, tt, "Geography", "Add card")
	for _, r := range "# " {
		tt.Type(string(r))
	}
	tt.Compose("bali", 4)
	tt.Compose("巴黎", 2)
	tt.Type("巴黎")
	tt.Frame()
	if got := field(tt, "Front"); got != "巴黎" {
		t.Errorf("the field reads %q", got)
	}
	click(t, tt, "Add card")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	wantText(t, tt, "巴黎")
	if tt.HasText("Discard what you wrote?") {
		t.Error("asked about a card that was added")
	}
}
