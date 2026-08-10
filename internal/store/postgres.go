package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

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
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	if err := applyMigrations(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &PostgresStore{db: db}, nil
}

// Close closes the underlying database connection.
func (s *PostgresStore) Close() error {
	return s.db.Close()
}

// Create generates a new short code for url and stores it, or uses code
// as-is if non-empty. If ttl is non-zero, the link expires ttl from now.
func (s *PostgresStore) Create(url, code string, ttl time.Duration) (Link, error) {
	var expiresAt sql.NullTime
	if ttl > 0 {
		expiresAt = sql.NullTime{Time: time.Now().UTC().Add(ttl), Valid: true}
	}

	if code != "" {
		link, err := s.scanLink(s.db.QueryRow(`
			INSERT INTO links (code, url, expires_at) VALUES ($1, $2, $3)
			RETURNING code, url, created_at, expires_at
		`, code, url, expiresAt))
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

		link, err := s.scanLink(s.db.QueryRow(`
			INSERT INTO links (code, url, expires_at) VALUES ($1, $2, $3)
			ON CONFLICT (code) DO NOTHING
			RETURNING code, url, created_at, expires_at
		`, randCode, url, expiresAt))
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

func (s *PostgresStore) scanLink(row *sql.Row) (Link, error) {
	var link Link
	var expiresAt sql.NullTime
	if err := row.Scan(&link.Code, &link.URL, &link.CreatedAt, &expiresAt); err != nil {
		return Link{}, err
	}
	if expiresAt.Valid {
		link.ExpiresAt = expiresAt.Time
	}
	return link, nil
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

// Get looks up a link by its short code. An expired link is treated as
// nonexistent.
func (s *PostgresStore) Get(code string) (Link, bool, error) {
	link, err := s.scanLink(s.db.QueryRow(
		`SELECT code, url, created_at, expires_at FROM links
		 WHERE code = $1 AND (expires_at IS NULL OR expires_at > now())`, code,
	))
	if err == sql.ErrNoRows {
		return Link{}, false, nil
	}
	if err != nil {
		return Link{}, false, fmt.Errorf("select link: %w", err)
	}
	return link, true, nil
}

// RecordHit increments code's hit count and sets its last-accessed time to
// now. It is a no-op if code doesn't exist or has expired.
func (s *PostgresStore) RecordHit(code string) error {
	_, err := s.db.Exec(`
		UPDATE links SET hit_count = hit_count + 1, last_accessed_at = now()
		WHERE code = $1 AND (expires_at IS NULL OR expires_at > now())
	`, code)
	if err != nil {
		return fmt.Errorf("record hit: %w", err)
	}
	return nil
}

// Stats returns usage counters for code. An expired link is treated as
// nonexistent.
func (s *PostgresStore) Stats(code string) (Stats, bool, error) {
	var stats Stats
	var expiresAt, lastAccessedAt sql.NullTime
	err := s.db.QueryRow(`
		SELECT code, url, created_at, expires_at, hit_count, last_accessed_at
		FROM links WHERE code = $1 AND (expires_at IS NULL OR expires_at > now())
	`, code).Scan(&stats.Code, &stats.URL, &stats.CreatedAt, &expiresAt, &stats.HitCount, &lastAccessedAt)
	if err == sql.ErrNoRows {
		return Stats{}, false, nil
	}
	if err != nil {
		return Stats{}, false, fmt.Errorf("select stats: %w", err)
	}
	if expiresAt.Valid {
		stats.ExpiresAt = expiresAt.Time
	}
	if lastAccessedAt.Valid {
		stats.LastAccessedAt = lastAccessedAt.Time
	}
	return stats, true, nil
}
