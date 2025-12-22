package storage

import (
	"database/sql"
	_ "modernc.org/sqlite"
)

type Store struct {
	DB *sql.DB
}

// NewStore initializes SQLite database
func NewStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	createTable := `
	CREATE TABLE IF NOT EXISTS profiles (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		url TEXT UNIQUE,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	if _, err := db.Exec(createTable); err != nil {
		return nil, err
	}

	return &Store{DB : db}, nil
}

// SaveProfile inserts profile URL if not exists
func (s *Store) SaveProfile(url string) error {
	_, err := s.DB.Exec(
		"INSERT OR IGNORE INTO profiles (url) VALUES (?)",
		url,
	)
	return err
}

// ProfileExists checks if profile already stored
func (s *Store) ProfileExists(url string) (bool, error) {
	row := s.DB.QueryRow(
		"SELECT 1 FROM profiles WHERE url = ? LIMIT 1",
		url,
	)

	var exists int
	err := row.Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return true, nil
}