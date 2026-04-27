package main

import (
	"database/sql"
	"errors"

	_ "modernc.org/sqlite"
)

type SQLiteStore struct {
	db *sql.DB
}

func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", "urls.db")
	if err != nil {
		return nil, err
	}

	createTable := `
	CREATE TABLE IF NOT EXISTS urls (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		short_code TEXT UNIQUE,
		long_url TEXT
	);`

	_, err = db.Exec(createTable)
	if err != nil {
		return nil, err
	}

	return &SQLiteStore{db: db}, nil
}

func (s *SQLiteStore) Save(shortCode string, longURL string) error {
	_, err := s.db.Exec(
		"INSERT INTO urls (short_code, long_url) VALUES (?, ?)",
		shortCode, longURL,
	)
	return err
}

func (s *SQLiteStore) Get(shortCode string) (string, error) {
	var longURL string
	err := s.db.QueryRow(
		"SELECT long_url FROM urls WHERE short_code = ?",
		shortCode,
	).Scan(&longURL)

	if err == sql.ErrNoRows {
		return "", errors.New("not found")
	}

	return longURL, err
}