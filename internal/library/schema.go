package library

import (
	"context"
	"fmt"

	"github.com/egoist/mygo/plugins/sqlite"
)

// migrations bring the database from one schema version to the next: entry i
// takes version i to i+1. Never edit an entry that has shipped; append one.
var migrations = [][]string{
	{
		`CREATE TABLE decks (
			id         TEXT PRIMARY KEY,
			name       TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL,
			deleted_at INTEGER
		) STRICT`,

		// The columns from due_at on are the card's schedule. They only cache
		// what replaying the card's reviews would give.
		`CREATE TABLE cards (
			id               TEXT PRIMARY KEY,
			deck_id          TEXT NOT NULL REFERENCES decks(id),
			front            TEXT NOT NULL,
			back             TEXT NOT NULL,
			created_at       INTEGER NOT NULL,
			updated_at       INTEGER NOT NULL,
			deleted_at       INTEGER,
			due_at           INTEGER NOT NULL,
			state            INTEGER NOT NULL,
			stability        REAL NOT NULL,
			difficulty       REAL NOT NULL,
			scheduled_days   INTEGER NOT NULL,
			reps             INTEGER NOT NULL,
			lapses           INTEGER NOT NULL,
			remaining_steps  INTEGER NOT NULL,
			last_reviewed_at INTEGER
		) STRICT`,
		`CREATE INDEX cards_by_due ON cards(deck_id, due_at) WHERE deleted_at IS NULL`,

		// Reviews are append-only: never updated, never deleted.
		`CREATE TABLE reviews (
			id          TEXT PRIMARY KEY,
			card_id     TEXT NOT NULL REFERENCES cards(id),
			rating      INTEGER NOT NULL,
			reviewed_at INTEGER NOT NULL
		) STRICT`,
		`CREATE INDEX reviews_by_time ON reviews(reviewed_at)`,

		`CREATE TABLE settings (
			key   TEXT PRIMARY KEY,
			value TEXT NOT NULL
		) STRICT`,
	},
	{
		// A review that was taken back. The review itself stays, so that a
		// later sync only ever has rows to add.
		`CREATE TABLE review_undos (
			review_id TEXT PRIMARY KEY REFERENCES reviews(id),
			undone_at INTEGER NOT NULL
		) STRICT`,
	},
}

func migrate(db *sqlite.DB) error {
	ctx := context.Background()
	rows, err := db.Query(ctx, "PRAGMA user_version")
	if err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	version := row(rows.Values[0]).int(0)
	if version > len(migrations) {
		return fmt.Errorf("this library was made by a newer Kioku (schema %d, this app knows %d)", version, len(migrations))
	}
	for ; version < len(migrations); version++ {
		var batch []sqlite.Statement
		for _, sql := range migrations[version] {
			batch = append(batch, sqlite.Statement{SQL: sql})
		}
		batch = append(batch, sqlite.Statement{SQL: fmt.Sprintf("PRAGMA user_version = %d", version+1)})
		if _, err := db.Transaction(ctx, batch); err != nil {
			return fmt.Errorf("migrate to schema %d: %w", version+1, err)
		}
	}
	return nil
}
