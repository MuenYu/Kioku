package library

import (
	"context"
	"fmt"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"
)

// learnAhead lets a session show a card still being learned a little early,
// so that "again in 10 minutes" does not end the session.
const learnAhead = 20 * time.Minute

// studyNow is the SQL condition for a card c to be studied now. It takes the
// current time as ?2 and the current time plus learnAhead as ?3.
var studyNow = fmt.Sprintf("(c.due_at <= ?2 OR (c.state IN (%d, %d) AND c.due_at <= ?3))",
	StateLearning, StateRelearning)

// NextCard returns the card to study next in a deck, or in every deck if
// deckID is empty. ErrNotFound means that nothing is left to study.
//
// Cards that are due come first (reviews before new cards), then cards being
// learned that are nearly due.
func (l *Library) NextCard(deckID string) (Card, error) {
	now := l.now()
	return l.oneCard(`
		JOIN decks d ON d.id = c.deck_id AND d.deleted_at IS NULL
		WHERE c.deleted_at IS NULL AND (?1 = '' OR c.deck_id = ?1) AND `+studyNow+`
		ORDER BY c.due_at > ?2, c.state = ?4, c.due_at, c.id
		LIMIT 1`,
		deckID, now.UnixMilli(), now.Add(learnAhead).UnixMilli(), int(StateNew))
}

// Intervals tells how long until the card returns for each possible rating.
func (l *Library) Intervals(c Card) (map[Rating]time.Duration, error) {
	now := l.now()
	out := make(map[Rating]time.Duration, len(Ratings))
	for _, rating := range Ratings {
		next, err := c.Schedule.after(rating, now)
		if err != nil {
			return nil, err
		}
		out[rating] = next.Due.Sub(now)
	}
	return out, nil
}

// Review is one rating of a card, and what it takes to undo it.
type Review struct {
	Card   Card // the card after the rating
	id     string
	before Schedule // the schedule before the rating
}

// Answer records a review of a card and schedules the card again.
func (l *Library) Answer(cardID string, rating Rating) (Review, error) {
	var review Review
	err := l.db.TransactionFunc(context.Background(), func(tx *sqlite.Tx) error {
		card, err := studiedCard(tx, cardID)
		if err != nil {
			return err
		}
		// Read the clock and make the ID in here, so that reviews made at once
		// sort in the order in which they changed the card.
		now := l.now()
		review = Review{id: newID(), before: card.Schedule}
		if card.Schedule, err = card.Schedule.after(rating, now); err != nil {
			return err
		}
		review.Card = card
		if _, err := tx.Execute("INSERT INTO reviews (id, card_id, rating, reviewed_at) VALUES (?, ?, ?, ?)",
			review.id, cardID, int(rating), now.UnixMilli()); err != nil {
			return err
		}
		return saveSchedule(tx, card)
	})
	if err != nil {
		return Review{}, err
	}
	return review, nil
}

// UndoAnswer takes a review back and returns the card, scheduled as before it.
// Only the latest review of a card can be undone, then the one before it;
// ErrNotFound means that this is not the one.
func (l *Library) UndoAnswer(review Review) (Card, error) {
	var card Card
	err := l.db.TransactionFunc(context.Background(), func(tx *sqlite.Tx) error {
		var err error
		// Read the card again: its text may have been edited since.
		if card, err = studiedCard(tx, review.Card.ID); err != nil {
			return err
		}
		res, err := tx.Execute(`
			INSERT INTO review_undos (review_id, undone_at)
			SELECT ?1, ?2 WHERE ?1 = (
				SELECT r.id FROM reviews r
				WHERE r.card_id = ?3 AND NOT EXISTS (SELECT 1 FROM review_undos u WHERE u.review_id = r.id)
				ORDER BY r.reviewed_at DESC, r.id DESC LIMIT 1)`,
			review.id, l.now().UnixMilli(), card.ID)
		if err != nil {
			return err
		}
		if res.Changes == 0 {
			return ErrNotFound
		}
		card.Schedule = review.before
		return saveSchedule(tx, card)
	})
	if err != nil {
		return Card{}, err
	}
	return card, nil
}

// studiedCard reads a card that is neither deleted nor in a deleted deck.
func studiedCard(tx *sqlite.Tx, id string) (Card, error) {
	rows, err := tx.Query("SELECT "+cardColumns+` FROM cards c
		JOIN decks d ON d.id = c.deck_id AND d.deleted_at IS NULL
		WHERE c.id = ? AND c.deleted_at IS NULL`, id)
	cards, err := scanRows(rows, err, scanCard)
	if err != nil {
		return Card{}, err
	}
	if len(cards) == 0 {
		return Card{}, ErrNotFound
	}
	return cards[0], nil
}

func saveSchedule(tx *sqlite.Tx, c Card) error {
	s := c.Schedule
	_, err := tx.Execute(`UPDATE cards SET due_at = ?, state = ?, stability = ?, difficulty = ?, scheduled_days = ?,
			reps = ?, lapses = ?, remaining_steps = ?, last_reviewed_at = ? WHERE id = ?`,
		s.Due.UnixMilli(), int(s.State), s.Stability, s.Difficulty, s.ScheduledDays,
		s.Reps, s.Lapses, s.RemainingSteps, millis(s.LastReviewed), c.ID)
	return err
}

// Activity counts the reviews of each of the last days days in the user's
// time zone, without the undone ones, oldest first; the last entry is today.
func (l *Library) Activity(days int) ([]int, error) {
	now := l.now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	first := today.AddDate(0, 0, 1-days)
	times, err := query(l, func(r row) time.Time { return r.time(0) },
		`SELECT r.reviewed_at FROM reviews r
		WHERE r.reviewed_at >= ? AND NOT EXISTS (SELECT 1 FROM review_undos u WHERE u.review_id = r.id)`,
		first.UnixMilli())
	if err != nil {
		return nil, err
	}
	counts := make([]int, days)
	index := make(map[string]int, days)
	for i := range days {
		index[first.AddDate(0, 0, i).Format(time.DateOnly)] = i
	}
	for _, t := range times {
		if i, ok := index[t.In(now.Location()).Format(time.DateOnly)]; ok {
			counts[i]++
		}
	}
	return counts, nil
}
