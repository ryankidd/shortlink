package store

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

// PostgresStore is a Postgres-backed Store.
type PostgresStore struct {
	db *sql.DB
}

// NewPostgresStore opens a connection to dsn, applies any pending
// migrations, and returns a ready-to-use PostgresStore.
func NewPostgresStore(dsn string) (*PostgresStore, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open connection: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	if err := applyMigrations(db); err != nil {
		db.Close()
		return nil, err
	}
	return &PostgresStore{db: db}, nil
}

// Close closes the underlying database connection.
func (s *PostgresStore) Close() error {
	return s.db.Close()
}

// Create generates a new short code for url and stores it.
func (s *PostgresStore) Create(url string) (Link, error) {
	for {
		code, err := randomCode(6)
		if err != nil {
			return Link{}, err
		}

		var link Link
		err = s.db.QueryRow(`
			INSERT INTO links (code, url) VALUES ($1, $2)
			ON CONFLICT (code) DO NOTHING
			RETURNING code, url, created_at
		`, code, url).Scan(&link.Code, &link.URL, &link.CreatedAt)
		if err == sql.ErrNoRows {
			// code collision, try again with a new one
			continue
		}
		if err != nil {
			return Link{}, fmt.Errorf("insert link: %w", err)
		}
		return link, nil
	}
}

// Get looks up a link by its short code.
func (s *PostgresStore) Get(code string) (Link, bool, error) {
	var link Link
	err := s.db.QueryRow(
		`SELECT code, url, created_at FROM links WHERE code = $1`, code,
	).Scan(&link.Code, &link.URL, &link.CreatedAt)
	if err == sql.ErrNoRows {
		return Link{}, false, nil
	}
	if err != nil {
		return Link{}, false, fmt.Errorf("select link: %w", err)
	}
	return link, true, nil
}
