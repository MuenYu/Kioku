// Package library is Kioku's backend: decks, cards, reviews and the
// scheduling between them, stored in one SQLite file.
//
// It knows nothing about windows. Time comes from a clock given to
// Open, so tests decide what "now" is.
package library

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"
	"github.com/google/uuid"
)

var (
	// ErrNotFound means that the deck or card does not exist or was deleted.
	ErrNotFound = errors.New("not found")
	// ErrEmptyName means that a deck was given a blank name.
	ErrEmptyName = errors.New("a deck needs a name")
	// ErrEmptyFront means that a card was given a blank front.
	ErrEmptyFront = errors.New("a card needs a front")
)

// Library is an open collection. It is safe for use from any goroutine.
type Library struct {
	db  *sqlite.DB
	now func() time.Time
}

// Open opens the collection at path, creating it or migrating it to the
// current schema as needed. now is the clock, usually time.Now.
func Open(path string, now func() time.Time) (*Library, error) {
	db, err := sqlite.Open(context.Background(), path, sqlite.OpenOptions{})
	if err != nil {
		return nil, fmt.Errorf("open library: %w", err)
	}
	if err := migrate(db); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return &Library{db: db, now: now}, nil
}

// Close closes the database file.
func (l *Library) Close() error { return l.db.Close() }

// query runs a SELECT and converts each row with scan.
func query[T any](l *Library, scan func(row) T, sql string, args ...any) ([]T, error) {
	rows, err := l.db.Query(context.Background(), sql, args...)
	return scanRows(rows, err, scan)
}

// scanRows converts what a query returned, unless it failed.
func scanRows[T any](rows sqlite.Rows, err error, scan func(row) T) ([]T, error) {
	if err != nil {
		return nil, err
	}
	out := make([]T, 0, len(rows.Values))
	for _, values := range rows.Values {
		out = append(out, scan(values))
	}
	return out, nil
}

// change runs a statement that must affect a row, or returns ErrNotFound.
func (l *Library) change(sql string, args ...any) error {
	res, err := l.db.Execute(context.Background(), sql, args...)
	if err != nil {
		return err
	}
	if res.Changes == 0 {
		return ErrNotFound
	}
	return nil
}

// row reads typed columns of a result. The schema is STRICT, so a column
// always holds its declared type; NULL reads as the zero value.
type row []any

func (r row) text(i int) string { v, _ := r[i].(string); return v }
func (r row) int(i int) int     { v, _ := r[i].(int64); return int(v) }
func (r row) real(i int) float64 {
	v, _ := r[i].(float64)
	return v
}

// time reads Unix milliseconds; NULL is the zero time.
func (r row) time(i int) time.Time {
	ms, ok := r[i].(int64)
	if !ok {
		return time.Time{}
	}
	return time.UnixMilli(ms)
}

// millis is how times are stored: Unix milliseconds, or NULL for the zero time.
func millis(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t.UnixMilli()
}

// newID returns a UUIDv7, which sorts by creation time.
func newID() string { return uuid.Must(uuid.NewV7()).String() }

func clean(s string) string { return strings.TrimSpace(s) }
