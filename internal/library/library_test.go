package library

import (
	"os"
	"path/filepath"
	"strings"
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
	cards, err := l.Cards(decks[0].ID, "")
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
