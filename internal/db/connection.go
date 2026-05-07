package db

import (
	"database/sql"
	"fmt"
	"net/url"

	_ "modernc.org/sqlite"
)

// OpenReadOnly opens a SQLite database in read-only mode.
func OpenReadOnly(dbPath string) (*sql.DB, error) {
	// Antigravity's state.vscdb is a standard SQLite file.
	// We use a URI with mode=ro to ensure we don't accidentally modify it.
	dsn := fmt.Sprintf("file:%s?mode=ro", url.QueryEscape(dbPath))
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Verify connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}
