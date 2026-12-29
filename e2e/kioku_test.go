//go:build e2e

package e2e

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/plugins/sqlite"
)

// Each test is something a user sets out to do, and what they should then see.

// "I am new here. I want to write my first cards, study them, and find
// everything as I left it tomorrow."
func TestNewUserWritesCardsStudiesThemAndFindsThemAfterARestart(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	k := launch(t, data)
	k.see("Start with a deck", "A deck holds the cards you want to remember. Kioku asks about each one just before you would forget it.")
	k.find("Create a deck")
	k.screenshot("01-first-run")

	k.press("create-first-deck")
	k.see("Deck name", "Japanese") // an example
	k.find("Cancel")
	k.find("Create")
	k.fill("deck-name", "Geography")
	k.screenshot("02-new-deck")
	k.press("save-deck")
	k.see("No cards yet. Add the first one.", "To study", "Total", "Search cards")

	k.press("add-card")
	k.see("New card", "What to ask", "The answer",
		"Type # for a heading, - for a list, ** around bold. ⌘] indents, ⌘↩ saves.")
	k.write("Capital of **France**?")
	k.keys("Tab")
	k.write("# Paris\nOn the *Seine*.")
	k.reads("card-front", "Capital of France?") // formatted, without the marks
	k.reads("card-back", "Paris\nOn the Seine.")
	k.screenshot("03-write-card")
	k.press("save-card")
	k.see("Card added")
	k.write("Capital of **Japan**?")
	k.keys("Tab")
	k.write("Tokyo")
	k.press("save-card")
	k.press("close-card")
	k.see("Capital of France? Paris On the Seine. New", "Capital of Japan? Tokyo New")
	k.screenshot("04-deck")

	k.press("study-deck")
	k.see("Capital of France?", "2 cards left")
	k.dontSee("Paris")
	k.keys("4") // too early: the answer does not show yet
	k.see("Capital of France?", "2 cards left")
	k.screenshot("05-question")
	k.press("show-answer")
	k.see("Paris", "Easy, 8d")
	k.screenshot("06-answer")
	k.press("rate-Easy")
	k.see("Capital of Japan?", "1 card left")
	k.keys("Space", "4") // the same, with the keyboard
	k.see("Well done", "You finished 2 reviews")
	k.screenshot("07-done")
	k.press("finish-study")

	k.quit()
	k = launch(t, data)
	k.see("All caught up", "2 reviews today", "Activity", "2 reviews in the last 26 weeks")
	k.screenshot("08-today-after-restart")
	k.click("Geography")
	k.see("Capital of France? Paris On the Seine. in 8d", "Capital of Japan? Tokyo in 8d")
	k.find("New") // above the list: how many of the cards are
	k.screenshot("09-deck-after-restart")
}

// "I want to study everything that is due, and be asked again about what I
// forgot before I stop."
func TestForgottenCardComesBackBeforeTheSessionEnds(t *testing.T) {
	t.Parallel()
	k := launch(t, t.TempDir())
	k.addDeck("Geography", "Capital of France?", "Paris")
	k.addDeck("Music", "Strings on a violin?", "Four")
	k.press("today")
	k.see("2 cards to study")
	k.screenshot("01-due-in-two-decks")

	k.press("study-all")
	k.see("Capital of France?", "2 cards left")
	k.press("show-answer")
	k.press("rate-Again")
	k.see("Strings on a violin?")
	k.screenshot("02-next-deck")
	k.press("show-answer")
	k.press("rate-Easy")
	k.see("Capital of France?", "1 card left")
	k.dontSee("Paris")
	k.screenshot("03-forgotten-card-again")
	k.press("show-answer")
	k.press("rate-Easy")
	k.see("Well done", "You finished 3 reviews")
	k.screenshot("04-done")
	k.press("finish-study")
	k.see("All caught up", "3 reviews today")
}

// "I rate how well I remembered, by key or by mouse, and want the deck to list
// each card's next time as the button I chose said."
func TestDeckListsEachCardsNextTimeAsItsButtonSaid(t *testing.T) {
	t.Parallel()
	k := launch(t, t.TempDir())
	k.addDeck("Geography", "Capital of France?", "Paris", "Capital of Japan?", "Tokyo",
		"Capital of Peru?", "Lima", "Capital of Kenya?", "Nairobi")
	k.press("study-deck")
	for _, card := range []struct{ question, key string }{
		{"Capital of France?", "1"}, {"Capital of Japan?", "2"}, {"Capital of Peru?", "3"}, {"Capital of Kenya?", "4"},
	} {
		k.see(card.question)
		k.keys("Space")
		k.see("Again, 1m", "Hard, 6m", "Good, 10m", "Easy, 8d")
		k.keys(card.key)
	}
	k.press("end-study")
	k.see("Capital of France? Paris in 1m", "Capital of Japan? Tokyo in 6m",
		"Capital of Peru? Lima in 10m", "Capital of Kenya? Nairobi in 8d")
	k.screenshot("01-rated-by-key")

	k.addDeck("Music", "Strings on a violin?", "Four", "Keys on a piano?", "88")
	k.press("study-deck")
	k.see("Strings on a violin?")
	k.click("Show answer")
	k.screenshot("02-choose-a-rating")
	k.click("Hard, 6m")
	k.see("Keys on a piano?")
	k.click("Show answer")
	k.click("Good, 10m")
	k.press("end-study")
	k.see("Strings on a violin? Four in 6m", "Keys on a piano? 88 in 10m")
	k.screenshot("03-rated-by-mouse")
}

// "I made mistakes in a card and in a deck's name. I want to find the card and
// correct both, and to be told when I leave something out."
func TestUserFindsAndCorrectsMistakes(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	k := launch(t, data)
	k.addDeck("Sience", "Water boils at?", "90 °C", "How much is half?", "50%")

	k.fill("search-cards", "BOILS") // on the front, in any case
	k.see("Water boils at?")
	k.dontSee("How much is half?")
	k.fill("search-cards", "50%") // on the back
	k.see("How much is half?")
	k.dontSee("Water boils at?")
	k.fill("search-cards", "melts")
	k.see("No card matches your search")
	k.fill("search-cards", "boils")
	k.screenshot("01-search")

	k.click("Water boils at?")
	k.see("Edit card")
	k.find("Save")
	k.find("Cancel")
	k.fill("card-back", "100 °C")
	k.screenshot("02-edit-card")
	k.press("save-card")
	k.fill("search-cards", "")
	k.see("Water boils at? 100 °C", "How much is half? 50%")

	k.click("Rename deck")
	k.find("Rename")
	k.fill("deck-name", "Science")
	k.press("save-deck")
	k.see("Science")
	k.dontSee("Sience")
	k.screenshot("03-corrected")

	k.press("add-card")
	k.fill("card-back", "An answer without a question")
	k.keys("CmdOrCtrl+Enter")
	k.see("Something went wrong", "A card needs a front.", "An answer without a question") // still there to complete
	k.screenshot("04-told-what-is-missing")
	k.press("close-card")
	k.click("Discard")
	k.click("New deck")
	k.keys("Enter")
	k.see("A deck needs a name.")
	k.keys("Escape")

	k.quit()
	k = launch(t, data)
	k.see("2 cards to study")
	k.click("Science")
	k.see("Water boils at? 100 °C")
	k.dontSee("90 °C")
}

// "I deleted the wrong things. I want them back."
func TestUserTakesBackDeletions(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	k := launch(t, data)
	k.addDeck("Music", "Strings on a violin?", "Four")
	k.addDeck("Geography", "Capital of France?", "Paris", "Capital of Japan?", "Tokyo")

	k.click("Delete card Capital of France?")
	k.see("Deleted card “Capital of France?”")
	k.dontSee("Capital of France? Paris")
	k.screenshot("01-card-deleted")
	k.click("Undo")
	k.see("Capital of France? Paris")
	k.dontSee("Deleted")
	k.screenshot("02-card-restored")

	k.click("Delete deck")
	k.see("Deleted deck “Geography”", "1 card to study")
	k.screenshot("03-deck-deleted")
	k.press("study-all") // the offer waits while the user goes on
	k.see("Strings on a violin?", "1 card left")
	k.press("end-study")
	k.click("Undo")
	k.see("3 cards to study")
	k.click("Geography")
	k.see("Capital of France? Paris", "Capital of Japan? Tokyo")
	k.screenshot("04-deck-restored")

	k.click("Delete card Capital of Japan?") // this one is meant
	k.click("Dismiss")
	k.dontSee("Undo")

	k.quit()
	k = launch(t, data)
	k.see("2 cards to study")
	k.click("Geography")
	k.see("Capital of France? Paris")
	k.dontSee("Capital of Japan?")
	k.screenshot("05-after-restart")
}

// "I had finished, then took back a deck I deleted. I want to go on with its
// card, when I say so."
func TestUserKeepsStudyingWhenACardComesBackAfterTheEnd(t *testing.T) {
	t.Parallel()
	k := launch(t, t.TempDir())
	k.addDeck("Music", "Strings on a violin?", "Four")
	k.addDeck("Geography", "Capital of France?", "Paris")
	k.click("Delete deck")
	k.press("study-all")
	k.see("Strings on a violin?")
	k.click("Show answer")
	k.click("Easy, 8d")
	k.see("You finished 1 review. Come back when the next ones are due.", "0 cards left")
	k.dontSee("Keep studying")
	k.screenshot("01-done")

	k.click("Undo")
	k.see("You finished 1 review. There is more to study now: 1 card.", "1 card left")
	k.dontSee("Come back")
	k.dontSee("Capital of France?") // not before the user says so
	k.screenshot("02-more-to-study")
	k.click("Keep studying")
	k.see("Capital of France?", "1 card left")
	k.screenshot("03-restored-card")
	k.click("Show answer")
	k.click("Easy, 8d")
	k.see("You finished 2 reviews. Come back when the next ones are due.")
	k.screenshot("04-done-again")
	k.click("Done")
	k.see("All caught up", "2 reviews today")
}

// "I deleted several cards, and one of them was a mistake."
func TestUserTakesBackTheRightOneOfSeveralDeletions(t *testing.T) {
	t.Parallel()
	k := launch(t, t.TempDir())
	k.addDeck("Geography", "Capital of France?", "Paris", "Capital of Japan?", "Tokyo", "Capital of Peru?", "Lima")
	k.click("Delete card Capital of France?")
	k.click("Delete card Capital of Japan?")
	k.click("Delete card Capital of Peru?")
	k.see("No cards yet", "Deleted card “Capital of Peru?”")
	k.screenshot("01-latest-deletion")

	k.click("Dismiss") // Peru was meant
	k.see("Deleted card “Capital of Japan?”")
	k.screenshot("02-the-one-before")
	k.click("Undo")
	k.see("Capital of Japan? Tokyo", "Deleted card “Capital of France?”")
	k.dontSee("Capital of France? Paris")
	k.dontSee("Capital of Peru?")
	k.screenshot("03-only-that-one-is-back")
}

// "My window is small. While I can still undo, I want to go on with my work."
func TestOfferToUndoIsNotInTheWayInASmallWindow(t *testing.T) {
	t.Parallel()
	k := launch(t, smallWindow(t))
	long := strings.TrimSpace(strings.Repeat("Everything about the capitals of the world ", 8))
	question := "Which city on the Seine has been the capital of France for most of its history, " +
		"and is known for its museums, its bridges and its cafés?"
	answer := "Paris. It has been the capital since the Middle Ages, though the government sat in Versailles, " +
		"in Bordeaux and in Vichy for a time."
	k.addDeck("Geography", question, answer)
	k.addDeck(long, "Any card?", "Yes")
	k.click("Delete deck")
	offer := "Deleted deck “" + long + "”"
	k.see(offer)
	k.click("Geography")
	k.see(question + " " + answer)
	k.screenshot("01-deck")

	k.click("New deck")
	k.see("Deck name")
	k.keys("Escape")
	k.click("Commands")
	k.see("Go to Today")
	k.keys("Escape")

	k.click("Study")
	k.see(question, "Undo")
	k.click("Show answer")
	k.see(answer)
	k.screenshot("02-study")
	for _, part := range []string{offer, "Undo", "Dismiss"} {
		k.apart(part, question, answer)
	}
	k.click("Easy, 8d")
	k.see("Well done")
	k.click("Done")
	k.press("today")
	k.click("Undo")
	k.see("Everything about", "1 card to study")
}

// "I pressed the wrong key. I want to take it back and rate the card as I meant."
func TestUserTakesBackAWrongRatingAndGivesTheRightOne(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	k := launch(t, data)
	k.addDeck("Geography", "Capital of France?", "Paris", "Capital of Japan?", "Tokyo")
	k.press("study-deck")
	k.see("Capital of France?", "2 cards left")
	k.dontSee("Undo rating") // there is none yet
	k.keys("Space", "3")     // Easy was meant
	k.see("Capital of Japan?", "Undo rating")
	k.dontSee("Tokyo")
	k.screenshot("01-wrong-rating-given")
	k.keys("U")
	k.see("Capital of France?", "Paris", "Again, 1m", "Hard, 6m", "Good, 10m", "Easy, 8d", "2 cards left")
	k.dontSee("Capital of Japan?")
	k.dontSee("Undo rating")
	k.screenshot("02-taken-back")
	k.keys("4")
	k.see("Capital of Japan?", "1 card left")
	k.dontSee("Tokyo")
	k.screenshot("03-rated-as-meant")
	k.press("end-study")
	k.see("Capital of France? Paris in 8d", "Capital of Japan? Tokyo New")
	k.screenshot("04-next-time-in-the-deck")

	k.quit()
	k = launch(t, data)
	k.see("1 review today", "1 review in the last 26 weeks", "1 card to study")
	k.click("Geography")
	k.see("Capital of France? Paris in 8d", "Capital of Japan? Tokyo New")
	k.screenshot("05-after-restart")
	k.press("study-deck")
	k.see("Capital of Japan?")
	k.dontSee("Undo rating")
}

// "I was careless with the last few cards and only noticed at the end. I want to
// go back through them."
func TestUserGoesBackThroughSeveralCardsFromTheEnd(t *testing.T) {
	t.Parallel()
	k := launch(t, t.TempDir())
	k.addDeck("Geography", "Capital of France?", "Paris", "Capital of Japan?", "Tokyo", "Capital of Peru?", "Lima")
	k.press("study-deck")
	for _, question := range []string{"Capital of France?", "Capital of Japan?", "Capital of Peru?"} {
		k.see(question)
		k.keys("Space", "4")
	}
	k.see("You finished 3 reviews", "0 cards left", "Undo rating")
	k.screenshot("01-done")
	k.click("Undo rating")
	k.see("Capital of Peru?", "Lima", "Easy, 8d", "1 card left")
	k.dontSee("Well done")
	k.screenshot("02-back-to-the-last-card")
	k.click("Undo rating")
	k.see("Capital of Japan?", "Tokyo", "Easy, 8d", "2 cards left")
	k.screenshot("03-and-the-one-before")
	k.keys("U")
	k.see("Capital of France?", "Paris", "Easy, 8d", "3 cards left")
	k.dontSee("Undo rating")
	k.screenshot("04-and-the-first")

	k.keys("4")
	k.see("Capital of Japan?")
	k.keys("Space", "4")
	k.see("Capital of Peru?")
	k.click("Undo rating")
	k.see("Capital of Japan?", "Tokyo")
	k.keys("4")
	k.see("Capital of Peru?")
	k.keys("Space") // shows the answer, rather than press the button again
	k.see("Capital of Peru?", "Lima")
	k.keys("4")
	k.see("You finished 3 reviews")
	k.press("finish-study")
	k.see("Capital of France? Paris in 8d", "Capital of Japan? Tokyo in 8d", "Capital of Peru? Lima in 8d")
}

// "I finished, restored a deck and went on. Then I saw that a rating from before
// the end was wrong."
func TestUserGoesBackPastTheEndTheyStudiedOnFrom(t *testing.T) {
	t.Parallel()
	k := launch(t, t.TempDir())
	k.addDeck("Music", "Strings on a violin?", "Four")
	k.addDeck("Geography", "Capital of France?", "Paris")
	k.click("Delete deck")
	k.press("study-all")
	k.see("Strings on a violin?")
	k.keys("Space", "3")                         // Easy was meant
	k.see("Strings on a violin?", "1 card left") // Good asks again soon
	k.keys("Space", "4")
	k.see("You finished 2 reviews")
	k.screenshot("01-done")
	k.click("Undo") // the deletion
	k.see("You finished 2 reviews. There is more to study now: 1 card.")
	k.screenshot("02-deck-restored")
	k.click("Keep studying")
	k.see("Capital of France?", "1 card left")
	k.screenshot("03-studying-on")

	k.click("Undo rating")
	k.see("Strings on a violin?", "Four", "2 cards left", "Undo rating")
	k.dontSee("Easy, 8d") // as it was the second time
	k.screenshot("04-last-rating-before-the-end")
	k.click("Undo rating")
	k.see("Strings on a violin?", "Four", "Easy, 8d", "2 cards left")
	k.dontSee("Undo rating")
	k.screenshot("05-and-the-one-before")
	k.keys("4")
	k.see("Capital of France?", "1 card left")
	k.keys("Space", "4")
	k.see("You finished 2 reviews")
	k.press("finish-study")
	k.see("All caught up", "2 reviews today")
	k.click("Music")
	k.see("Strings on a violin? Four in 8d")
	k.screenshot("06-rated-as-meant")
}

// "I forgot a card, then answered it again a moment later. I want to go back over
// both, one at a time."
func TestForgottenCardIsTakenBackOneRatingAtATime(t *testing.T) {
	t.Parallel()
	k := launch(t, t.TempDir())
	k.addDeck("Geography", "Capital of France?", "Paris")
	k.press("study-deck")
	k.keys("Space")
	k.see("Again, 1m", "Hard, 6m", "Good, 10m", "Easy, 8d")
	k.keys("1")
	k.see("Capital of France?", "Show answer")
	k.keys("Space")
	k.see("Easy, 1d")
	k.dontSee("Easy, 8d")
	k.screenshot("01-asked-a-second-time")
	k.keys("4")
	k.see("You finished 2 reviews")
	k.keys("U")
	k.see("Capital of France?", "Paris", "Easy, 1d", "Undo rating") // as it was the second time
	k.dontSee("Easy, 8d")
	k.screenshot("02-second-rating-taken-back")
	k.keys("U")
	k.see("Capital of France?", "Paris", "Again, 1m", "Hard, 6m", "Good, 10m", "Easy, 8d") // as it was at first
	k.dontSee("Undo rating")
	k.screenshot("03-first-rating-taken-back")
	k.keys("4")
	k.see("You finished 1 review.")
	k.press("finish-study")
	k.see("Capital of France? Paris in 8d")
}

// "I took ratings back. They must not count as work I did today."
func TestRatingsTakenBackDoNotCountForToday(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	k := launch(t, data)
	k.addDeck("Geography", "Capital of France?", "Paris", "Capital of Japan?", "Tokyo")
	k.press("today")
	k.press("study-all")
	k.keys("Space", "4", "Space", "4")
	k.see("You finished 2 reviews")
	k.press("finish-study")
	k.see("2 reviews today", "2 reviews in the last 26 weeks", "All caught up")
	k.screenshot("01-two-reviews-today")

	k.click("Geography")
	k.addCards("Capital of Peru?", "Lima", "Capital of Kenya?", "Nairobi")
	k.press("today")
	k.press("study-all")
	k.keys("Space", "4", "Space", "4")
	k.see("You finished 2 reviews")
	k.screenshot("02-two-more")
	k.keys("U")
	k.see("Capital of Kenya?", "Nairobi")
	k.screenshot("03-one-taken-back")
	k.press("end-study")
	k.see("3 reviews today", "3 reviews in the last 26 weeks", "1 card to study")
	k.screenshot("04-three-count-for-today")

	k.quit()
	k = launch(t, data)
	k.see("3 reviews today", "3 reviews in the last 26 weeks", "1 card to study")
}

// "When I leave a session, or start another, its ratings are final."
func TestNothingToTakeBackAfterLeavingTheSession(t *testing.T) {
	t.Parallel()
	k := launch(t, t.TempDir())
	k.addDeck("Geography", "Capital of France?", "Paris", "Capital of Japan?", "Tokyo", "Capital of Peru?", "Lima")
	k.press("study-deck")
	k.keys("Space", "4")
	k.see("Capital of Japan?", "Undo rating")
	k.screenshot("01-rated-a-card")
	k.keys("Escape")
	k.see("Capital of France? Paris in 8d")
	k.screenshot("02-left-the-session")
	k.keys("U")
	k.press("study-deck")
	k.see("Capital of Japan?", "2 cards left")
	k.dontSee("Undo rating")
	k.keys("U")
	k.see("Capital of Japan?", "2 cards left")
	k.screenshot("03-nothing-to-undo-in-a-new-one")

	k.keys("Space", "4")
	k.see("Capital of Peru?", "Undo rating")
	k.screenshot("04-rated-another")
	k.keys("CmdOrCtrl+K") // straight into another session
	k.typeText("study all")
	k.screenshot("05-start-another-session")
	k.keys("Enter")
	k.see("Capital of Peru?", "1 card left")
	k.dontSee("Undo rating")
	k.screenshot("06-nothing-to-undo-there-either")
	k.keys("U")
	k.see("Capital of Peru?", "1 card left")
	k.press("end-study")
	k.see("Capital of France? Paris in 8d", "Capital of Japan? Tokyo in 8d")
}

// "I deleted a card and rated another, both by mistake. In my small window I want
// to see which button takes back which."
func TestUserTellsUndoingARatingFromUndoingADeletion(t *testing.T) {
	t.Parallel()
	k := launch(t, smallWindow(t))
	k.addDeck("Geography", "Capital of France?", "Paris", "Capital of Japan?", "Tokyo")
	k.click("Delete card Capital of Japan?")
	k.press("study-deck")
	k.keys("Space", "4")
	k.see("You finished 1 review", "Deleted card “Capital of Japan?”")
	k.screenshot("01-both-offers")
	k.apart("Undo rating", "End session", "0 cards left", "Well done", "Undo")

	k.click("Undo rating")
	k.see("Capital of France?", "Paris", "1 card left", "Deleted card “Capital of Japan?”")
	k.screenshot("02-rating-taken-back")
	k.keys("4")
	k.see("You finished 1 review")
	k.click("Undo")
	k.see("You finished 1 review. There is more to study now: 1 card.", "Undo rating")
	k.dontSee("Deleted card")
	k.screenshot("03-card-restored")
}

// "I would rather type than look for buttons." Neither the palette nor the
// sidebar offers plugins, which Kioku does not have.
func TestUserGetsAroundWithTheCommandPalette(t *testing.T) {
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
	k.see("What do you want to do?", "Study all decks", "New deck", "Go to Today")
	noPlugins()
	k.screenshot("01-commands")
	k.typeText("new deck")
	k.keys("Enter")
	k.typeText("Science")
	k.keys("Enter")
	k.see("Science", "No cards yet")
	k.screenshot("02-deck-created")

	k.addCards("Water boils at?", "100 °C")
	k.keys("CmdOrCtrl+K")
	k.typeText("today")
	k.keys("Enter")
	k.see("1 card to study")
	k.keys("CmdOrCtrl+K")
	k.typeText("deck") // finds the decks as well, whatever their names
	k.see("Go to Science")
	k.keys("CmdOrCtrl+A")
	k.typeText("science")
	k.see("Go to Science")
	k.screenshot("03-go-to-deck")
	k.keys("Enter")
	k.see("Water boils at? 100 °C")
	k.keys("CmdOrCtrl+K")
	k.typeText("study all")
	k.keys("Enter")
	k.see("Water boils at?", "1 card left")
	k.screenshot("04-study")
}

// "I look for things in the menu bar." Only in a real window: there is no menu
// bar without one.
func TestUserStudiesFromTheMenuBar(t *testing.T) {
	if !inWindow {
		t.Skip("needs a real window")
	}
	t.Parallel()
	k := launch(t, t.TempDir())
	k.see("Start with a deck")
	k.menu("File", "Study All Decks")
	k.see("Nothing to study right now")
	k.screenshot("01-nothing-to-study")
	k.menu("File", "New Deck")
	k.fill("deck-name", "Geography")
	k.press("save-deck")
	k.see("No cards yet")
	k.addCards("Capital of France?", "Paris")
	k.menu("File", "Study All Decks")
	k.see("Capital of France?", "1 card left")
	k.screenshot("02-studying")
	k.menu("View") // opens nothing here, but fails if there is no such menu
}

// "I cannot see the window. I want to hear what each part of it is."
func TestScreenReaderNamesThePartsOfTheWindow(t *testing.T) {
	t.Parallel()
	k := launch(t, t.TempDir())
	hears := func(role, label string) {
		t.Helper()
		k.until(role+" "+label, func() error {
			for _, n := range k.nodes() {
				if n.Role == role && n.Label == label {
					return nil
				}
			}
			return fmt.Errorf("there is none")
		})
	}
	k.addDeck("Geography", "Capital of France?", "Paris", "Capital of Japan?", "Tokyo")
	hears("tree", "Navigation")
	hears("list", "Cards")
	hears("button", "Delete card Capital of France?")
	k.click("New deck")
	hears("dialog", "New deck")
	k.keys("Escape")
	k.click("Rename deck")
	hears("dialog", "Rename deck")
	k.keys("Escape")
	k.click("Capital of France?")
	hears("dialog", "Edit card")
	k.keys("Escape")
	k.press("add-card")
	hears("dialog", "New card")
	k.keys("Escape")
	k.see("Geography 2 cards due")
	k.keys("CmdOrCtrl+K")
	hears("comboBox", "Commands")
	k.keys("Escape")
	k.press("study-deck")
	hears("progress", "Session progress")
	hears("article", "Card")
	hears("button", "End session")
	k.keys("Space")
	hears("button", "Easy, 8d")
	k.keys("4")
	k.press("end-study")
	k.see("Geography 1 card due")
}

// "My library is damaged. I want to be told, not shown an empty app." Always
// headless, where the app prints the dialogs it showed: nothing here can read
// or close a native one.
func TestUserIsToldWhenTheLibraryCannotBeRead(t *testing.T) {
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
	app.Env = append(os.Environ(), "KIOKU_DATA_DIR="+data, "KIOKU_HEADLESS=1", "MYGO_LOCALE=en")
	out, err := app.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("the app kept running:\n%s", out)
	}
	if err != nil {
		t.Errorf("the app did not end cleanly: %v", err)
	}
	if want := "dialog: Kioku could not open your library | sqlite: no such table: reviews"; !strings.Contains(string(out), want) {
		t.Errorf("the app did not show %q:\n%s", want, out)
	}
}

// smallWindow returns a data folder in which the user left the window as small as
// it gets.
func smallWindow(t *testing.T) (dataDir string) {
	t.Helper()
	dataDir = t.TempDir()
	state := `{"main": {"x": 0, "y": 40, "width": 760, "height": 520}}`
	if err := os.WriteFile(filepath.Join(dataDir, "window-state.json"), []byte(state), 0o644); err != nil {
		t.Fatal(err)
	}
	return dataDir
}

// addDeck creates a deck with cards, given as fronts and backs in turn, and
// leaves its page open.
func (k *kioku) addDeck(name string, sides ...string) {
	k.t.Helper()
	k.click("New deck")
	k.fill("deck-name", name)
	k.press("save-deck")
	k.see("No cards yet")
	k.addCards(sides...)
}

func (k *kioku) addCards(sides ...string) {
	k.t.Helper()
	k.press("add-card")
	for i := 0; i < len(sides); i += 2 {
		k.fill("card-front", sides[i])
		k.fill("card-back", sides[i+1])
		k.press("save-card")
	}
	k.press("close-card")
}
