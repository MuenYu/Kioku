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

// Answer records a review of a card and schedules the card again.
func (l *Library) Answer(cardID string, rating Rating) (Card, error) {
	card, err := l.Card(cardID)
	if err != nil {
		return Card{}, err
	}
	now := l.now()
	next, err := card.Schedule.after(rating, now)
	if err != nil {
		return Card{}, err
	}
	card.Schedule = next
	_, err = l.db.Transaction(context.Background(), []sqlite.Statement{
		{SQL: "INSERT INTO reviews (id, card_id, rating, reviewed_at) VALUES (?, ?, ?, ?)",
			Args: []any{newID(), cardID, int(rating), now.UnixMilli()}},
		{SQL: `UPDATE cards SET due_at = ?, state = ?, stability = ?, difficulty = ?, scheduled_days = ?,
				reps = ?, lapses = ?, remaining_steps = ?, last_reviewed_at = ? WHERE id = ?`,
			Args: []any{next.Due.UnixMilli(), int(next.State), next.Stability, next.Difficulty, next.ScheduledDays,
				next.Reps, next.Lapses, next.RemainingSteps, millis(next.LastReviewed), cardID}},
	})
	return card, err
}

// Activity counts the reviews of each of the last days days in the user's
// time zone, oldest first; the last entry is today.
func (l *Library) Activity(days int) ([]int, error) {
	now := l.now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	first := today.AddDate(0, 0, 1-days)
	times, err := query(l, func(r row) time.Time { return r.time(0) },
		"SELECT reviewed_at FROM reviews WHERE reviewed_at >= ?", first.UnixMilli())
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
