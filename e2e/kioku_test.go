//go:build e2e

package e2e

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/plugins/sqlite"
)

// The main path: from an empty app to a finished study session, and the same
// data after a restart.
func TestCreateStudyRestart(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	k := launch(t, data)
	k.see("Start with a deck")
	k.screenshot("01-first-run")

	k.press("create-first-deck")
	k.fill("deck-name", "Geography")
	k.screenshot("02-new-deck")
	k.press("save-deck")
	k.see("No cards yet")

	k.press("add-card")
	k.fill("card-front", "Capital of **France**?")
	k.fill("card-back", "# Paris\n\nOn the *Seine*, since the 3rd century BC.")
	k.screenshot("03-write-card")
	k.press("save-card")
	k.see("Card added")
	k.fill("card-front", "Capital of **Japan**?")
	k.fill("card-back", "# Tokyo")
	k.press("save-card")
	k.press("close-card")
	k.see("Capital of France?", "Capital of Japan?")
	k.screenshot("04-deck")

	k.fill("search-cards", "seine")
	k.see("Capital of France?")
	k.dontSee("Capital of Japan?")
	k.fill("search-cards", "")

	k.press("study-deck")
	k.see("Capital of France?", "2 cards left")
	k.dontSee("Paris")
	k.screenshot("05-question")
	k.press("show-answer")
	k.see("Paris")
	k.screenshot("06-answer")
	k.press("rate-Easy")
	k.see("Capital of Japan?", "1 card left")
	k.keys("Space", "4") // the same, with the keyboard
	k.see("Well done", "You reviewed 2 cards")
	k.screenshot("07-done")
	k.press("finish-study")

	k.quit()
	k = launch(t, data)
	k.see("All caught up", "2 reviews today", "Geography")
	k.screenshot("08-after-restart")
}

// Deleting a card or a deck can be undone, and what came back is still there
// after a restart.
func TestUndoDelete(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	k := launch(t, data)
	k.press("create-first-deck")
	k.fill("deck-name", "Geography")
	k.press("save-deck")
	k.press("add-card")
	k.fill("card-front", "Capital of France?")
	k.fill("card-back", "Paris")
	k.press("save-card")
	k.fill("card-front", "Capital of Japan?")
	k.fill("card-back", "Tokyo")
	k.press("save-card")
	k.press("close-card")

	k.pressButton("Delete card Capital of France?")
	k.see("Card deleted")
	k.dontSee("Capital of France?")
	k.screenshot("01-card-deleted")
	k.pressButton("Undo")
	k.see("Capital of France?", "Capital of Japan?")
	k.screenshot("02-card-restored")

	k.pressButton("Delete deck")
	k.see("Deleted “Geography”", "Start with a deck")
	k.screenshot("03-deck-deleted")
	k.pressButton("Undo")
	k.see("Geography", "2 cards to study")
	k.screenshot("04-deck-restored")

	k.quit()
	k = launch(t, data)
	k.see("Geography", "2 cards to study")
	k.pressButton("Geography")
	k.see("Capital of France?", "Paris", "Capital of Japan?", "Tokyo")
	k.screenshot("05-after-restart")
}

// The command palette creates a deck and goes to pages. Neither it nor the
// sidebar offers plugins, which Kioku does not have.
func TestCommandPalette(t *testing.T) {
	t.Parallel()
	k := launch(t, t.TempDir())
	noPlugins := func() {
		t.Helper()
		k.dontSee("Plugin")
		k.dontSee("plugin")
	}
	k.see("Start with a deck")
	noPlugins()

	k.keys("CmdOrCtrl+K")
	k.see("New deck", "Go to Today")
	noPlugins()
	k.screenshot("01-commands")
	k.typeText("new deck")
	k.keys("Enter")
	k.fill("deck-name", "Sentences")
	k.press("save-deck")
	k.see("No cards yet")
	k.screenshot("02-deck-created")

	k.press("add-card")
	k.fill("card-front", "Water boils at?")
	k.fill("card-back", "100 °C")
	k.press("save-card")
	k.press("close-card")
	k.press("today")
	k.see("1 card to study")
	k.keys("CmdOrCtrl+K")
	k.typeText("sentences")
	k.see("Go to Sentences")
	k.keys("Enter")
	k.see("Water boils at?")

	k.keys("CmdOrCtrl+K")
	k.typeText("study all")
	k.keys("Enter")
	k.see("Water boils at?", "1 card left")
	k.dontSee("100 °C")
	k.press("end-study")
	k.see("Add card")
}

// A library that opens but cannot be read stops the app with the error, rather
// than showing an empty window. Always headless: nothing here can close the
// native dialog.
func TestUnreadableLibrary(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	launch(t, data).quit()
	db, err := sqlite.Open(t.Context(), filepath.Join(data, "kioku.db"), sqlite.OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Execute(t.Context(), "DROP TABLE reviews"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), patience)
	defer cancel()
	app := exec.CommandContext(ctx, binary)
	app.Env = append(os.Environ(), "KIOKU_DATA_DIR="+data, "KIOKU_HEADLESS=1")
	out, err := app.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("the app kept running:\n%s", out)
	}
	if err != nil || !strings.Contains(string(out), "no such table: reviews") {
		t.Fatalf("the app ended with %v:\n%s", err, out)
	}
}
