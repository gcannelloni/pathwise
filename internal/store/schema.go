package store

import ()

// migrations are applied in order; PRAGMA user_version records how many ran.
var migrations = []string{
	`CREATE TABLE skills (
		id        INTEGER PRIMARY KEY,
		name      TEXT NOT NULL UNIQUE COLLATE NOCASE,
		parent_id INTEGER REFERENCES skills(id),
		custom    INTEGER NOT NULL DEFAULT 0
	);
	CREATE TABLE users (
		id         INTEGER PRIMARY KEY,
		name       TEXT NOT NULL,
		created_at INTEGER NOT NULL
	);
	CREATE TABLE holdings (
		user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		skill_id INTEGER NOT NULL REFERENCES skills(id),
		level    INTEGER NOT NULL CHECK (level BETWEEN 1 AND 4),
		years    REAL NOT NULL DEFAULT 0 CHECK (years >= 0),
		PRIMARY KEY (user_id, skill_id)
	);
	CREATE TABLE goals (
		user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		kind    TEXT NOT NULL,
		title   TEXT NOT NULL,
		level   INTEGER NOT NULL CHECK (level BETWEEN 1 AND 4)
	);
	CREATE TABLE goal_skills (
		user_id  INTEGER NOT NULL REFERENCES goals(user_id) ON DELETE CASCADE,
		skill_id INTEGER NOT NULL REFERENCES skills(id),
		excluded INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (user_id, skill_id, excluded)
	);
	CREATE TABLE steps (
		user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		skill_id   INTEGER NOT NULL REFERENCES skills(id),
		position   INTEGER NOT NULL,
		from_level INTEGER NOT NULL,
		to_level   INTEGER NOT NULL,
		hours      INTEGER NOT NULL,
		status     TEXT NOT NULL,
		note       TEXT NOT NULL DEFAULT '',
		done_at    INTEGER,
		PRIMARY KEY (user_id, skill_id)
	);
	CREATE TABLE events (
		id      INTEGER PRIMARY KEY,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		at      INTEGER NOT NULL,
		kind    TEXT NOT NULL,
		skill   TEXT NOT NULL,
		detail  TEXT NOT NULL
	);`,
	// The advisor's last report per user, stored as the JSON it is served as.
	`CREATE TABLE advice (
		user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		report  TEXT NOT NULL
	);`,
}
