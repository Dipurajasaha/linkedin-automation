package storage

import (
	"database/sql"

	// Pure Go SQLite driver (no CGO dependency)
	_ "modernc.org/sqlite"
)

// Store wraps the database connection
// This struct will be passed around wherever DB access is needed
type Store struct {
	DB *sql.DB
}

// NewStore initializes the SQLite database and required tables
func NewStore(path string) (*Store, error) {

	// Open SQLite database file
	// If file does not exist, it will be created
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	// IMPORTANT:
	// SQLite allows only ONE writer at a time.
	// These limits prevent "database is locked" errors later.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	// Table to store discovered LinkedIn profile URLs
	createProfilesTable := `
	CREATE TABLE IF NOT EXISTS profiles (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		url TEXT UNIQUE,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`
	if _, err := db.Exec(createProfilesTable); err != nil {
		return nil, err
	}

	// Table to store accepted connections
	// Keeps track of which connections have accepted the request
	createAccepted := `
	CREATE TABLE IF NOT EXISTS accepted_connections (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		profile_url TEXT UNIQUE,
		accepted_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`
	if _, err := db.Exec(createAccepted); err != nil {
		return nil, err
	}

	// Table to store sent messages (if messaging feature is used)
	createMessages := `
	CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		profile_url TEXT UNIQUE,
		message TEXT,
		sent_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`
	if _, err := db.Exec(createMessages); err != nil {
		return nil, err
	}


	// Return initialized Store
	return &Store{DB: db}, nil
}

// SaveProfile inserts a profile URL into the profiles table
// Uses INSERT OR IGNORE to avoid duplicates
func (s *Store) SaveProfile(url string) error {
	_, err := s.DB.Exec(
		"INSERT OR IGNORE INTO profiles (url) VALUES (?)",
		url,
	)
	return err
}

// ProfileExists checks whether a profile URL already exists in the database
func (s *Store) ProfileExists(url string) (bool, error) {

	row := s.DB.QueryRow(
		"SELECT 1 FROM profiles WHERE url = ? LIMIT 1",
		url,
	)

	var exists int
	err := row.Scan(&exists)

	// If no rows returned, profile does not exist
	if err == sql.ErrNoRows {
		return false, nil
	}

	// Any other error should be returned
	if err != nil {
		return false, err
	}

	return true, nil
}

// SaveAccepted stores an accepted connection profile URL
// Duplicate entries are ignored safely
func (s *Store) SaveAccepted(profileURL string) error {
	_, err := s.DB.Exec(
		"INSERT OR IGNORE INTO accepted_connections (profile_url) VALUES (?)",
		profileURL,
	)
	return err
}

// IsAccepted checks if a profile URL is already marked as accepted
func (s *Store) IsAccepted(profileURL string) (bool, error) {

	row := s.DB.QueryRow(
		"SELECT 1 FROM accepted_connections WHERE profile_url = ? LIMIT 1",
		profileURL,
	)

	var exists int
	err := row.Scan(&exists)

	// Not accepted yet
	if err == sql.ErrNoRows {
		return false, nil
	}

	// Any DB error should be returned
	if err != nil {
		return false, err
	}

	return true, nil
}

// MessageSent checks if a message has already been sent to the given profile URL
func (s *Store) MessageSent(profileURL string) (bool, error) {
	row := s.DB.QueryRow(
		"SELECT 1 FROM messages WHERE profile_url = ? LIMIT 1",
		profileURL,
	)

	var exists int 			// Dummy variable to scan into
	err:= row.Scan(&exists) // Check if a row was returned
	// No message sent yet
	if err == sql.ErrNoRows {
		return false, nil
	}
	// Any DB error should be returned
	if err != nil {
		return false, err
	}
	
	return true, nil
}

// SaveMessage records that a message has been sent to the given profile URL
func (s *Store) SaveMessage(profileURL, msg string) error {
	_, err := s.DB.Exec(
		"INSERT OR IGNORE INTO messages (profile_url, message) VALUES (?, ?)",
		profileURL,
		msg,
	)
	return err
}