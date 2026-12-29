package library

import (
	"context"
	"time"
)

// Deck is a named group of cards, with counts as of when it was read.
type Deck struct {
	ID    string
	Name  string
	Total int // cards in the deck
	New   int // cards never reviewed
	Due   int // cards to study now, new ones included
}

// Decks lists the decks by name.
func (l *Library) Decks() ([]Deck, error) {
	return query(l, func(r row) Deck {
		return Deck{ID: r.text(0), Name: r.text(1), Total: r.int(2), New: r.int(3), Due: r.int(4)}
	}, `
		SELECT d.id, d.name,
			count(c.id),
			count(c.id) FILTER (WHERE c.state = ?1),
			count(c.id) FILTER (WHERE `+studyNow+`)
		FROM decks d
		LEFT JOIN cards c ON c.deck_id = d.id AND c.deleted_at IS NULL
		WHERE d.deleted_at IS NULL
		GROUP BY d.id
		ORDER BY d.name COLLATE NOCASE, d.id`,
		int(StateNew), l.now().UnixMilli(), l.now().Add(learnAhead).UnixMilli())
}

// CreateDeck adds an empty deck.
func (l *Library) CreateDeck(name string) (Deck, error) {
	name = clean(name)
	if name == "" {
		return Deck{}, ErrEmptyName
	}
	d := Deck{ID: newID(), Name: name}
	now := l.now().UnixMilli()
	_, err := l.db.Execute(context.Background(),
		"INSERT INTO decks (id, name, created_at, updated_at) VALUES (?, ?, ?, ?)", d.ID, name, now, now)
	return d, err
}

// RenameDeck changes a deck's name.
func (l *Library) RenameDeck(id, name string) error {
	name = clean(name)
	if name == "" {
		return ErrEmptyName
	}
	return l.change("UPDATE decks SET name = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL",
		name, l.now().UnixMilli(), id)
}

// DeleteDeck hides a deck from Decks, and its cards from the counts and from
// NextCard. The cards themselves are not marked: Card, Cards and EditCard still
// reach them by ID. RestoreDeck brings the deck back.
func (l *Library) DeleteDeck(id string) error { return l.setDeckDeleted(id, l.now()) }

// RestoreDeck undoes DeleteDeck.
func (l *Library) RestoreDeck(id string) error { return l.setDeckDeleted(id, time.Time{}) }

func (l *Library) setDeckDeleted(id string, at time.Time) error {
	return l.change("UPDATE decks SET deleted_at = ?, updated_at = ? WHERE id = ?",
		millis(at), l.now().UnixMilli(), id)
}
