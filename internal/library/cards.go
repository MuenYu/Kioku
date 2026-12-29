package library

import (
	"context"
	"time"
)

// Card is a question and its answer, both Markdown, and when to ask it next.
type Card struct {
	ID       string
	DeckID   string
	Front    string
	Back     string
	Schedule Schedule
}

const cardColumns = `c.id, c.deck_id, c.front, c.back, c.due_at, c.state, c.stability, c.difficulty,
	c.scheduled_days, c.reps, c.lapses, c.remaining_steps, c.last_reviewed_at`

func scanCard(r row) Card {
	return Card{ID: r.text(0), DeckID: r.text(1), Front: r.text(2), Back: r.text(3), Schedule: Schedule{
		Due: r.time(4), State: State(r.int(5)), Stability: r.real(6), Difficulty: r.real(7),
		ScheduledDays: r.int(8), Reps: r.int(9), Lapses: r.int(10), RemainingSteps: r.int(11),
		LastReviewed: r.time(12),
	}}
}

// Cards lists the cards of a deck, newest first, whose front or back contains
// search. An empty search matches every card.
func (l *Library) Cards(deckID, search string) ([]Card, error) {
	return query(l, scanCard, `
		SELECT `+cardColumns+` FROM cards c
		WHERE c.deck_id = ?1 AND c.deleted_at IS NULL
			AND (instr(lower(c.front), lower(?2)) OR instr(lower(c.back), lower(?2)))
		ORDER BY c.id DESC`, deckID, clean(search))
}

// Card returns one card.
func (l *Library) Card(id string) (Card, error) {
	return l.oneCard("WHERE c.id = ? AND c.deleted_at IS NULL", id)
}

func (l *Library) oneCard(where string, args ...any) (Card, error) {
	cards, err := query(l, scanCard, "SELECT "+cardColumns+" FROM cards c "+where, args...)
	if err != nil {
		return Card{}, err
	}
	if len(cards) == 0 {
		return Card{}, ErrNotFound
	}
	return cards[0], nil
}

// AddCard adds a card to a deck. It is due at once.
func (l *Library) AddCard(deckID, front, back string) (Card, error) {
	front, back = clean(front), clean(back)
	if front == "" {
		return Card{}, ErrEmptyFront
	}
	now := l.now()
	c := Card{ID: newID(), DeckID: deckID, Front: front, Back: back, Schedule: newSchedule(now)}
	res, err := l.db.Execute(context.Background(), `
		INSERT INTO cards (id, deck_id, front, back, created_at, updated_at,
			due_at, state, stability, difficulty, scheduled_days, reps, lapses, remaining_steps)
		SELECT ?1, id, ?3, ?4, ?5, ?5, ?5, ?6, 0, 0, 0, 0, 0, 0
		FROM decks WHERE id = ?2 AND deleted_at IS NULL`,
		c.ID, deckID, front, back, now.UnixMilli(), int(StateNew))
	if err == nil && res.Changes == 0 {
		err = ErrNotFound
	}
	return c, err
}

// EditCard changes what a card says and keeps its schedule.
func (l *Library) EditCard(id, front, back string) error {
	front, back = clean(front), clean(back)
	if front == "" {
		return ErrEmptyFront
	}
	return l.change("UPDATE cards SET front = ?, back = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL",
		front, back, l.now().UnixMilli(), id)
}

// DeleteCard hides a card. RestoreCard brings it back.
func (l *Library) DeleteCard(id string) error { return l.setCardDeleted(id, l.now()) }

// RestoreCard undoes DeleteCard.
func (l *Library) RestoreCard(id string) error { return l.setCardDeleted(id, time.Time{}) }

func (l *Library) setCardDeleted(id string, at time.Time) error {
	return l.change("UPDATE cards SET deleted_at = ?, updated_at = ? WHERE id = ?",
		millis(at), l.now().UnixMilli(), id)
}
