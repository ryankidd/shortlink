package store

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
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

// Create generates a new short code for url and stores it, or uses code
// as-is if non-empty.
func (s *PostgresStore) Create(url, code string) (Link, error) {
	if code != "" {
		var link Link
		err := s.db.QueryRow(`
			INSERT INTO links (code, url) VALUES ($1, $2)
			RETURNING code, url, created_at
		`, code, url).Scan(&link.Code, &link.URL, &link.CreatedAt)
		if isUniqueViolation(err) {
			return Link{}, ErrCodeTaken
		}
		if err != nil {
			return Link{}, fmt.Errorf("insert link: %w", err)
		}
		return link, nil
	}

	for {
		randCode, err := randomCode(6)
		if err != nil {
			return Link{}, err
		}

		var link Link
		err = s.db.QueryRow(`
			INSERT INTO links (code, url) VALUES ($1, $2)
			ON CONFLICT (code) DO NOTHING
			RETURNING code, url, created_at
		`, randCode, url).Scan(&link.Code, &link.URL, &link.CreatedAt)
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

// isUniqueViolation reports whether err is a Postgres unique-constraint
// violation (SQLSTATE 23505).
func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return pqErr.Code == "23505"
	}
	return false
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

// RecordHit increments code's hit count and sets its last-accessed time to
// now. It is a no-op if code doesn't exist.
func (s *PostgresStore) RecordHit(code string) error {
	_, err := s.db.Exec(
		`UPDATE links SET hit_count = hit_count + 1, last_accessed_at = now() WHERE code = $1`,
		code,
	)
	if err != nil {
		return fmt.Errorf("record hit: %w", err)
	}
	return nil
}

// Stats returns usage counters for code.
func (s *PostgresStore) Stats(code string) (Stats, bool, error) {
	var stats Stats
	var lastAccessedAt sql.NullTime
	err := s.db.QueryRow(`
		SELECT code, url, created_at, hit_count, last_accessed_at
		FROM links WHERE code = $1
	`, code).Scan(&stats.Code, &stats.URL, &stats.CreatedAt, &stats.HitCount, &lastAccessedAt)
	if err == sql.ErrNoRows {
		return Stats{}, false, nil
	}
	if err != nil {
		return Stats{}, false, fmt.Errorf("select stats: %w", err)
	}
	if lastAccessedAt.Valid {
		stats.LastAccessedAt = lastAccessedAt.Time
	}
	return stats, true, nil
}
