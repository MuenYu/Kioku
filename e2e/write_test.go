//go:build e2e

package e2e

import (
	"strings"
	"testing"
)

// "I write Markdown. I want to see the formatting where I type, when I study and
// when I come back to the card."
func TestFormattingShowsWhereTheUserWritesAndStudies(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	k := launch(t, data)
	k.addDeck("Geography")
	k.press("add-card")
	k.write("# Paris\n**Paris**\nParis\n- Paris")
	k.screenshot("01-front")
	k.keys("Tab")
	k.write("# Tokyo\n")
	k.keys("CmdOrCtrl+B")
	k.write("Tokyo")
	k.keys("CmdOrCtrl+B")
	k.write("\nTokyo\n- Tokyo")
	k.screenshot("02-back")

	wantFields := func() {
		t.Helper()
		k.reads("card-front", "Paris\nParis\nParis\nParis") // no marks
		k.reads("card-back", "Tokyo\nTokyo\nTokyo\nTokyo")
		back := k.field("card-back").Bounds
		k.clickAt(back.X+back.Width/2, back.Y+back.Height/2)
		k.keys("Tab") // out of the fields, whose text cursor would be in the picture
		wantFormatted(t, "the front's field", k.lines(k.field("card-front")))
		wantFormatted(t, "the back's field", k.lines(k.field("card-back")))
	}
	wantFields()
	k.press("save-card")
	k.see("Card added")
	k.press("close-card")
	k.see("Paris Paris Paris Paris Tokyo Tokyo Tokyo Tokyo New")

	k.press("study-deck")
	k.see("1 card left")
	k.seeLeave("Card added") // it can cover the card, which would be in the picture
	wantFormatted(t, "the question", k.lines(k.find("Card")))
	k.screenshot("03-question")
	k.press("show-answer")
	k.see("Tokyo")
	card := k.lines(k.find("Card"))
	if len(card) != 8 {
		t.Fatalf("the card shows %d lines, want 8: %+v", len(card), card)
	}
	wantFormatted(t, "the question above its answer", card[:4])
	wantFormatted(t, "the answer", card[4:])
	k.screenshot("04-answer")

	k.quit()
	k = launch(t, data)
	k.click("Geography")
	k.click("Paris Paris Paris Paris")
	k.see("Edit card")
	wantFields()
	k.screenshot("05-edit-after-restart")
}

// "My hands stay on the keyboard, also when I write lists."
func TestUserWritesCardsWithTheKeyboardAlone(t *testing.T) {
	t.Parallel()
	k := launch(t, t.TempDir())
	k.addDeck("Geography")
	k.keys("Shift+CmdOrCtrl+N")
	k.see("New card")
	k.write("Rivers of France:\n- Seine\nRhône")
	k.keys("Tab") // on to the back, not deeper into the list
	k.write("- through Paris\nthrough Lyon")
	k.reads("card-front", "Rivers of France:\nSeine\nRhône")
	k.reads("card-back", "through Paris\nthrough Lyon")
	k.keys("Shift+Tab") // and back, to add something
	k.write("\nLoire")
	k.reads("card-front", "Rivers of France:\nSeine\nRhône\nLoire")
	k.screenshot("01-lists-on-both-sides")
	k.keys("CmdOrCtrl+Enter")
	k.see("Card added")
	k.reads("card-front", "")
	k.reads("card-back", "")

	k.write("- Capital of Japan?") // the next one, right away
	k.keys("Tab")
	k.write("- Tokyo")
	k.keys("Tab", "Tab", "Enter") // past Done to Add card
	k.until("the second card to be added", func() error {
		if v := k.field("card-front").Value; v != "" {
			return &notYet{v}
		}
		return nil
	})
	k.keys("Escape")
	k.see("Capital of Japan? Tokyo New", "Rivers of France: Seine Rhône Loire through Paris through Lyon New")
	k.dontSee("Discard")
	k.screenshot("02-both-cards")
}

type notYet struct{ value string }

func (e *notYet) Error() string { return "the field still reads " + e.value }

// "I correct one word. Everything else must stay as I had formatted it."
func TestCorrectingAWordKeepsTheFormatting(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	k := launch(t, data)
	k.addDeck("Geography")
	k.press("add-card")
	k.write("# Paris\n**Paris**\nParis\n- Paris")
	k.keys("Tab")
	k.write("# Tokyo\n**Tokyo**\nTokyo\n- Tokio")
	k.press("save-card")
	k.press("close-card")

	k.click("Paris Paris Paris Paris")
	k.keys("Tab", "CmdOrCtrl+Down", "Backspace", "Backspace")
	k.write("yo")
	k.keys("Tab")
	k.screenshot("01-corrected")
	k.press("save-card")
	k.see("Paris Paris Paris Paris Tokyo Tokyo Tokyo Tokyo New")

	k.quit()
	k = launch(t, data)
	k.press("study-all")
	k.press("show-answer")
	k.see("Tokyo")
	card := k.lines(k.find("Card"))
	if len(card) != 8 {
		t.Fatalf("the card shows %d lines, want 8: %+v", len(card), card)
	}
	wantFormatted(t, "the question", card[:4])
	wantFormatted(t, "the corrected answer", card[4:])
	k.screenshot("02-study-after-restart")
}

// "I touched something by mistake. What I wrote must not be gone."
func TestTextIsKeptUntilTheUserDiscardsIt(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	k := launch(t, data)
	k.addDeck("Geography", "Capital of France?", "Paris")
	ways := []struct {
		name  string
		leave func()
	}{
		{"a click outside", func() { k.clickAt(20, 400) }},
		{"Escape", func() { k.keys("Escape") }},
		{"the button", func() { k.press("close-card") }},
	}

	const question = "Discard what you wrote?"
	k.press("add-card")
	k.write("Capital of **Japan**")
	for i, way := range ways {
		way.leave()
		k.see(question, "It is not saved yet.")
		if i == 0 {
			k.screenshot("01-asked")
		}
		k.keys([]string{"Enter", "Escape", "Enter"}[i]) // neither discards
		k.dontSee(question)
		k.write("?") // and I can go on where I was
		k.reads("card-front", "Capital of Japan"+strings.Repeat("?", i+1))
	}
	k.screenshot("02-kept")
	k.keys("Escape")
	k.see(question)
	k.keys("CmdOrCtrl+Enter") // must not save behind the question
	k.see(question)
	k.click("Discard")
	k.dontSee("New card")
	k.dontSee("Japan")

	// The same for a change to a card, on its other side.
	k.click("Capital of France?")
	k.keys("Tab")
	k.write(", on the Seine")
	k.keys("Escape")
	k.see(question)
	k.click("Keep editing")
	k.reads("card-back", "Paris, on the Seine")
	k.press("close-card")
	k.see(question)
	k.screenshot("03-asked-about-a-change")
	k.click("Discard")
	k.see("Capital of France? Paris New")
	k.dontSee("Seine")

	// Nothing to lose, nothing to ask.
	for _, way := range ways {
		for _, open := range []func(){
			func() { k.press("add-card") },
			func() { k.click("Capital of France?") },
			func() { // typed and taken back
				k.click("Capital of France?")
				k.write("x")
				k.keys("Backspace")
			},
			func() { // already added
				k.press("add-card")
				k.fill("card-front", "Added by "+way.name)
				k.press("save-card")
			},
		} {
			open()
			k.see("Type # for a heading") // the dialog is there
			way.leave()
			k.dontSee(question)
			k.dontSee("Edit card")
			k.dontSee("New card")
		}
	}
	k.see("Added by Escape")

	k.quit()
	k = launch(t, data)
	k.click("Geography")
	k.see("Capital of France? Paris New")
	k.dontSee("Japan")
}

// "My window is small and my card is long."
func TestLongCardIsWrittenInASmallWindow(t *testing.T) {
	t.Parallel()
	k := launch(t, smallWindow(t))
	k.addDeck("Geography")
	k.press("add-card")
	long := "# Rivers\n- " + strings.Repeat("Everything about a river of France, from its source to the sea.\n", 12) + "the end"
	k.write(long)
	k.keys("Tab")
	k.write(long)
	k.screenshot("01-long-on-both-sides")
	parts := []string{"Front", "Back", "Done", "Add card"}
	for i, part := range parts {
		b := k.find(part).Bounds
		if b.X < 0 || b.Y < 0 || b.X+b.Width > 760 || b.Y+b.Height > 520 {
			t.Errorf("%q is outside the window: %+v", part, b)
		}
		k.apart(part, parts[i+1:]...)
	}
	for _, key := range []string{"card-front", "card-back"} {
		if b := k.field(key).Bounds; b.Y < 0 || b.Y+b.Height > 520 || b.Height < 80 {
			t.Errorf("%s has no room: %+v", key, b)
		}
	}
	k.click("Add card")
	k.see("Card added")
	k.click("Done")
	k.see("Rivers Everything about a river of France")
	k.screenshot("02-added")
}

// "In the list I want to read what I wrote, and to find a card by what I read."
func TestListAndSearchReadLikeTheCard(t *testing.T) {
	t.Parallel()
	k := launch(t, t.TempDir())
	k.addDeck("Maths")
	k.press("add-card")
	k.write("> What is **x** in 2 * x = 6?")
	k.keys("Tab")
	k.write("- three\nnot #4")
	k.press("save-card")
	k.see("Card added")
	k.write("5*6*")
	k.reads("card-front", "56")
	k.keys("CmdOrCtrl+Z") // these are not marks
	k.write("7")
	k.reads("card-front", "5*6*7")
	k.keys("Tab")
	k.write("210")
	k.press("save-card")
	k.press("close-card")
	k.see("What is x in 2 * x = 6? three not #4 New", "5*6*7 210 New")
	k.screenshot("01-list")

	k.fill("search-cards", "5*6*7")
	k.see("5*6*7 210")
	k.dontSee("What is x")
	k.fill("search-cards", "what is x in") // a part of it is bold
	k.see("What is x in")
	k.dontSee("5*6*7")
	k.screenshot("02-search")
	k.fill("search-cards", "")
	k.click("Delete card 5*6*7")
	k.see("Deleted card “5*6*7”")
	k.screenshot("03-deleted")

	k.click("Undo")
	k.press("study-deck") // the marks stay characters there, too
	k.keys("Space", "4")
	k.see("5*6*7")
}
