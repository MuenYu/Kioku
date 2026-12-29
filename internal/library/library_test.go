package library

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"
)

// What a user does in the app is tested in e2e/. Here are the promises about
// their library that the interface cannot reasonably show.

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// writeDB makes a database file by running SQL statements.
func writeDB(t *testing.T, sql string) (path string) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "kioku.db")
	db, err := sqlite.Open(t.Context(), path, sqlite.OpenOptions{})
	check(t, err)
	for statement := range strings.SplitSeq(strings.TrimSpace(sql), ";\n") {
		_, err := db.Execute(t.Context(), statement)
		check(t, err)
	}
	check(t, db.Close())
	return path
}

// "I update Kioku. My cards, and when I will be asked about them, are as I left
// them."
func TestLibraryOfTheFirstVersionStillOpens(t *testing.T) {
	sql, err := os.ReadFile("testdata/v1.sql")
	check(t, err)
	now := time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)
	l, err := Open(writeDB(t, string(sql)), func() time.Time { return now })
	check(t, err)
	defer l.Close()

	decks, err := l.Decks()
	check(t, err)
	if len(decks) != 1 || decks[0].Name != "Geography" || decks[0].Total != 2 || decks[0].Due != 1 {
		t.Fatalf("decks: %+v", decks)
	}
	cards, err := l.Cards(decks[0].ID)
	check(t, err)
	want := map[string]struct {
		back string
		due  time.Time
	}{
		"Capital of France?": {"Paris", time.Date(2026, 3, 9, 9, 0, 0, 0, time.UTC)},
		"Capital of Japan?":  {"Tokyo", time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)},
	}
	if len(cards) != len(want) {
		t.Fatalf("got %d cards, want %d", len(cards), len(want))
	}
	for _, c := range cards {
		if w := want[c.Front]; c.Back != w.back || !c.Schedule.Due.Equal(w.due) {
			t.Errorf("card %q: answer %q, due %v; want %q, %v", c.Front, c.Back, c.Schedule.Due, w.back, w.due)
		}
	}
}

// "I update Kioku, rate a card I had before the update, and take that back."
func TestCardOfTheFirstVersionCanBeRatedAndUndone(t *testing.T) {
	sql, err := os.ReadFile("testdata/v1.sql")
	check(t, err)
	now := time.Date(2026, 3, 9, 9, 0, 0, 0, time.UTC)
	l, err := Open(writeDB(t, string(sql)), func() time.Time { return now })
	check(t, err)
	defer l.Close()
	decks, err := l.Decks()
	check(t, err)
	cards, err := l.Cards(decks[0].ID)
	check(t, err)
	if len(cards) != 2 { // one reviewed before, one new
		t.Fatalf("got %d cards, want 2", len(cards))
	}
	for _, before := range cards {
		review, err := l.Answer(before.ID, Good)
		check(t, err)
		wantCard(t, l, review.Card)
		if !review.Card.Schedule.Due.After(now) {
			t.Errorf("%s: rated Good, it is due %v", before.Front, review.Card.Schedule.Due)
		}
		_, err = l.UndoAnswer(review)
		check(t, err)
		wantCard(t, l, before)
	}
	wantReviewsToday(t, l, 0)
}

// newLibrary has one card. broken runs SQL on its file from outside.
func newLibrary(t *testing.T) (l *Library, card Card, broken func(sql string)) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "kioku.db")
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	l, err := Open(path, func() time.Time { return now })
	check(t, err)
	t.Cleanup(func() { l.Close() })
	deck, err := l.CreateDeck("Geography")
	check(t, err)
	card, err = l.AddCard(deck.ID, "Capital of France?", "Paris")
	check(t, err)
	db, err := sqlite.Open(t.Context(), path, sqlite.OpenOptions{})
	check(t, err)
	t.Cleanup(func() { db.Close() })
	return l, card, func(sql string) {
		t.Helper()
		_, err := db.Execute(t.Context(), sql)
		check(t, err)
	}
}

// wantCard fails unless the library holds the card exactly so.
func wantCard(t *testing.T, l *Library, want Card) {
	t.Helper()
	got, err := l.Card(want.ID)
	check(t, err)
	// Times are equal if they are the same millisecond, in any time zone.
	for _, s := range []*Schedule{&got.Schedule, &want.Schedule} {
		s.Due = s.Due.Truncate(time.Millisecond).UTC()
		s.LastReviewed = s.LastReviewed.Truncate(time.Millisecond).UTC()
	}
	if got != want {
		t.Errorf("the card is\n%+v, want\n%+v", got, want)
	}
}

func wantReviewsToday(t *testing.T, l *Library, want int) {
	t.Helper()
	days, err := l.Activity(1)
	check(t, err)
	if days[0] != want {
		t.Errorf("%d reviews today, want %d", days[0], want)
	}
}

// "The disk filled up as I rated a card, and again as I took a rating back. Then
// it must be as if I had not, and work once there is room."
func TestRatingOrUndoThatFailsHalfwayLeavesNothingHalfSaved(t *testing.T) {
	l, card, broken := newLibrary(t)
	first, err := l.Answer(card.ID, Again)
	check(t, err)
	for _, write := range []string{"INSERT ON reviews", "INSERT ON review_undos", "UPDATE ON cards"} {
		broken("CREATE TRIGGER full AFTER " + write + " BEGIN SELECT RAISE(ABORT, 'disk full'); END")
		if write != "INSERT ON review_undos" {
			if _, err := l.Answer(card.ID, Easy); err == nil {
				t.Errorf("%s failed, yet the rating reported no error", write)
			}
			wantCard(t, l, first.Card)
			wantReviewsToday(t, l, 1)
		}
		if write != "INSERT ON reviews" {
			if _, err := l.UndoAnswer(first); err == nil {
				t.Errorf("%s failed, yet the undo reported no error", write)
			}
			wantCard(t, l, first.Card)
			wantReviewsToday(t, l, 1)
		}
		broken("DROP TRIGGER full")
	}
	_, err = l.UndoAnswer(first)
	check(t, err)
	wantCard(t, l, card)
	wantReviewsToday(t, l, 0)
}

// Each of several ratings at once must build on the one before it, and each
// can then be undone.
func TestRatingsAtOnceAreAllKept(t *testing.T) {
	const ratings = 20
	l, card, _ := newLibrary(t)
	byReps := make([]Review, ratings+1)
	var lock sync.Mutex
	var wg sync.WaitGroup
	for range ratings {
		wg.Go(func() {
			review, err := l.Answer(card.ID, Again)
			lock.Lock()
			defer lock.Unlock()
			if err != nil {
				t.Error(err)
				return
			}
			byReps[review.Card.Schedule.Reps] = review
		})
	}
	wg.Wait()
	wantReviewsToday(t, l, ratings)
	for reps := ratings; reps > 0; reps-- {
		if byReps[reps].id == "" {
			t.Fatalf("no rating was the card's number %d: one was lost", reps)
		}
		wantCard(t, l, byReps[reps].Card)
		_, err := l.UndoAnswer(byReps[reps])
		check(t, err)
	}
	wantCard(t, l, card)
}

// "I corrected the card's text after rating it. Undo must not bring the mistake
// back."
func TestUndoKeepsTheTextEditedSince(t *testing.T) {
	l, card, _ := newLibrary(t)
	review, err := l.Answer(card.ID, Good)
	check(t, err)
	check(t, l.EditCard(card.ID, "Capital city of France?", "Paris, on the Seine"))
	undone, err := l.UndoAnswer(review)
	check(t, err)
	card.Front, card.Back = "Capital city of France?", "Paris, on the Seine"
	wantCard(t, l, card)
	wantCard(t, l, undone)
}

// An undo that is out of turn, or of something deleted, changes nothing.
func TestOnlyTheLatestRatingOfAnExistingCardCanBeUndone(t *testing.T) {
	l, card, _ := newLibrary(t)
	first, err := l.Answer(card.ID, Again)
	check(t, err)
	second, err := l.Answer(card.ID, Good)
	check(t, err)
	refused := func(why string, review Review) {
		t.Helper()
		if _, err := l.UndoAnswer(review); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s: undo said %v", why, err)
		}
	}
	refused("an older rating", first)
	check(t, l.DeleteCard(card.ID))
	refused("a deleted card", second)
	check(t, l.RestoreCard(card.ID))
	check(t, l.DeleteDeck(card.DeckID))
	refused("a deleted deck", second)
	if _, err := l.Answer(card.ID, Good); !errors.Is(err, ErrNotFound) {
		t.Errorf("rating a card of a deleted deck said %v", err)
	}
	check(t, l.RestoreDeck(card.DeckID))
	wantCard(t, l, second.Card)
	wantReviewsToday(t, l, 2)

	_, err = l.UndoAnswer(second)
	check(t, err)
	refused("a rating already undone", second)
	wantCard(t, l, first.Card)
	wantReviewsToday(t, l, 1)
}

// "I went back to an older Kioku. It must refuse a library it does not
// understand, not damage it."
func TestLibraryOfANewerVersionIsRefused(t *testing.T) {
	path := writeDB(t, "CREATE TABLE from_the_future (x);\nPRAGMA user_version = 999")
	before, err := os.ReadFile(path)
	check(t, err)
	if _, err := Open(path, time.Now); err == nil || !strings.Contains(err.Error(), "newer Kioku") {
		t.Errorf("opening it said: %v", err)
	}
	after, err := os.ReadFile(path)
	check(t, err)
	if string(before) != string(after) {
		t.Error("the library was changed")
	}
}

// "I study around midnight, and want each review to count for the day I did it."
func TestReviewsCountForTheUsersOwnDay(t *testing.T) {
	now := time.Date(2026, 3, 1, 23, 30, 0, 0, time.FixedZone("UTC+11", 11*3600))
	l, err := Open(filepath.Join(t.TempDir(), "kioku.db"), func() time.Time { return now })
	check(t, err)
	defer l.Close()
	deck, err := l.CreateDeck("Geography")
	check(t, err)
	card, err := l.AddCard(deck.ID, "Capital of France?", "Paris")
	check(t, err)
	review := func() {
		t.Helper()
		_, err := l.Answer(card.ID, Again)
		check(t, err)
	}
	review()
	now = now.Add(time.Hour) // past midnight, though not in UTC
	review()
	review()

	days, err := l.Activity(3)
	check(t, err)
	if want := [3]int{0, 1, 2}; [3]int(days) != want {
		t.Errorf("reviews of the last three days: %v, want %v", days, want)
	}
}
