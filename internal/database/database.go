package database

import (
	"database/sql"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	*sql.DB
}

func Initialize(databaseURL string) (*DB, error) {
	var db *sql.DB
	var err error

	if strings.HasPrefix(databaseURL, "postgres://") {
		db, err = sql.Open("postgres", databaseURL)
	} else {
		db, err = sql.Open("sqlite3", databaseURL+"?_journal_mode=WAL")
	}

	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	dbWrapper := &DB{db}
	if err := dbWrapper.createTables(); err != nil {
		return nil, err
	}

	return dbWrapper, nil
}

func (db *DB) createTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS links (
		id TEXT PRIMARY KEY,
		slug TEXT UNIQUE NOT NULL,
		original_url TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS clicks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		link_id TEXT NOT NULL,
		clicked_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		referrer_domain TEXT,
		device_type TEXT,
		country_code TEXT,
		FOREIGN KEY(link_id) REFERENCES links(id)
	);

	CREATE INDEX IF NOT EXISTS idx_links_slug ON links(slug);
	CREATE INDEX IF NOT EXISTS idx_clicks_link_id ON clicks(link_id);
	CREATE INDEX IF NOT EXISTS idx_clicks_clicked_at ON clicks(clicked_at);
	`

	_, err := db.Exec(schema)
	return err
}