//go:build e2e

package e2e

import (
	"os"
	"path/filepath"
	"testing"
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

// Bundled plugins: a command that adds cards, and a hook that changes how they
// show. Both stay on after a restart.
func TestBundledPlugins(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	k := launch(t, data)
	k.press("plugins")
	k.see("Cloze", "Starter deck", "Session goal")
	k.press("plugin-cloze")
	k.press("plugin-starter-deck")
	k.screenshot("01-plugins")

	k.quit()
	k = launch(t, data)
	k.keys("CmdOrCtrl+K")
	k.typeText("starter")
	k.see("Create the Japanese starter deck")
	k.screenshot("02-command")
	k.keys("Enter")
	k.see("Added 5 cards", "5 cards to study")
	k.screenshot("03-starter-deck")

	k.press("study-all")
	k.press("show-answer")
	k.see("kioku")
	k.screenshot("04-study")
	k.press("end-study")

	k.keys("CmdOrCtrl+K")
	k.typeText("new deck")
	k.keys("Enter")
	k.fill("deck-name", "Sentences")
	k.press("save-deck")
	k.press("add-card")
	k.fill("card-front", "Water boils at {{100 °C}} at sea level.")
	k.see("[ … ]")
	k.screenshot("05-cloze-preview")
	k.press("save-card")
	k.press("close-card")
	k.press("study-deck")
	k.see("[ … ]")
	k.dontSee("100 °C")
	k.press("show-answer")
	k.see("100 °C")
	k.screenshot("06-cloze-answer")
}

// A plugin that the user drops into the folder: it needs their consent to run,
// and its failure is shown without breaking the cards.
func TestUserPlugin(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	k := launch(t, data)
	k.press("plugins")

	write(t, filepath.Join(data, "plugins", "shout", "manifest.json"),
		`{"id": "shout", "name": "Shout", "version": "0.1.0", "api": 1, "permissions": ["cards:read", "cards:write"],
		  "description": "Shows cards in capitals."}`)
	write(t, filepath.Join(data, "plugins", "shout", "main.js"), `
		kioku.onRender(({front, back}) => {
			if (front === "fail") throw new Error("cannot shout this");
			return {front: front.toUpperCase(), back};
		});
		kioku.addCommand({id: "add", title: "Add a card to shout", run() {
			const deck = kioku.addDeck("Loud");
			kioku.addCard(deck.id, "hello", "world");
			kioku.addCard(deck.id, "fail", "still works");
		}});`)
	k.press("reload-plugins")
	k.see("Shout", "Shows cards in capitals.")
	k.press("plugin-shout")

	k.keys("CmdOrCtrl+K")
	k.typeText("shout")
	k.keys("Enter")
	k.press("today")
	k.press("study-all")
	k.see("HELLO")
	k.screenshot("01-rendered-by-user-plugin")
	k.press("show-answer")
	k.press("rate-Easy")
	k.see("fail")
	k.press("show-answer")
	k.see("still works")
	k.press("end-study")
	k.press("plugins")
	k.see("cannot shout this")
	k.screenshot("02-error-is-shown")
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
