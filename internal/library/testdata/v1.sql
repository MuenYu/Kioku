-- A library as the first version of Kioku wrote it on 1 March 2026. Never edit it:
-- it stands for the libraries that users have.
CREATE TABLE decks (
			id         TEXT PRIMARY KEY,
			name       TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL,
			deleted_at INTEGER
		) STRICT;
INSERT INTO decks VALUES('01a2c022-4925-73b1-9764-7bf51c4c0be9','Geography',1772355600000,1772355600000,NULL);
CREATE TABLE cards (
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
		) STRICT;
INSERT INTO cards VALUES('01a2c022-4925-7a12-9009-62127551e2e8','01a2c022-4925-73b1-9764-7bf51c4c0be9','Capital of France?','Paris',1772355600000,1772355600000,NULL,1773046800000,2,8.295600000000000306,1.0,8,1,0,0,1772355600000);
INSERT INTO cards VALUES('01a2c022-4926-7196-aa56-b99542efa043','01a2c022-4925-73b1-9764-7bf51c4c0be9','Capital of Japan?','Tokyo',1772355600000,1772355600000,NULL,1772355600000,0,0.0,0.0,0,0,0,0,NULL);
CREATE TABLE reviews (
			id          TEXT PRIMARY KEY,
			card_id     TEXT NOT NULL REFERENCES cards(id),
			rating      INTEGER NOT NULL,
			reviewed_at INTEGER NOT NULL
		) STRICT;
INSERT INTO reviews VALUES('01a2c022-4926-7952-9d8e-4ed4ac6c7a4d','01a2c022-4925-7a12-9009-62127551e2e8',4,1772355600000);
CREATE TABLE settings (
			key   TEXT PRIMARY KEY,
			value TEXT NOT NULL
		) STRICT;
INSERT INTO settings VALUES('plugin.cloze','on [cards:read]');
CREATE INDEX cards_by_due ON cards(deck_id, due_at) WHERE deleted_at IS NULL;
CREATE INDEX reviews_by_time ON reviews(reviewed_at);
PRAGMA user_version = 1;
