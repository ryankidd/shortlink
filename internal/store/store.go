// Package store provides persistence for short links.
package store

import (
	"crypto/rand"
	"errors"
	"fmt"
	"sync"
	"time"
)

// ErrCodeTaken is returned by Create when a caller-supplied code is already
// in use.
var ErrCodeTaken = errors.New("code already taken")

// Link is a single shortened URL. ExpiresAt is the zero time if the link
// never expires.
type Link struct {
	Code      string
	URL       string
	CreatedAt time.Time
	ExpiresAt time.Time
}

// Stats holds usage counters for a link. LastAccessedAt is the zero time if
// the link has never been resolved; ExpiresAt is the zero time if the link
// never expires.
type Stats struct {
	Code           string
	URL            string
	CreatedAt      time.Time
	ExpiresAt      time.Time
	HitCount       int64
	LastAccessedAt time.Time
}

// Store creates and looks up short links.
type Store interface {
	// Create stores a new link for url. If code is empty, a random unique
	// code is generated; otherwise code is used as-is, and ErrCodeTaken is
	// returned if it's already in use. If ttl is non-zero, the link
	// expires ttl after creation and Get/Stats/RecordHit treat it as
	// nonexistent afterward.
	Create(url, code string, ttl time.Duration) (Link, error)
	Get(code string) (Link, bool, error)

	// RecordHit records a successful resolution of code, incrementing its
	// hit count and updating its last-accessed time.
	RecordHit(code string) error

	// Stats returns usage counters for code.
	Stats(code string) (Stats, bool, error)
}

// MemoryStore is an in-memory Store. It is safe for concurrent use.
type MemoryStore struct {
	mu    sync.RWMutex
	links map[string]*memoryLink
}

type memoryLink struct {
	link           Link
	hitCount       int64
	lastAccessedAt time.Time
}

func (l *memoryLink) expired() bool {
	return !l.link.ExpiresAt.IsZero() && time.Now().After(l.link.ExpiresAt)
}

// NewMemoryStore returns an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{links: make(map[string]*memoryLink)}
}

// Create generates a new short code for url and stores it, or uses code
// as-is if non-empty. If ttl is non-zero, the link expires ttl from now.
func (s *MemoryStore) Create(url, code string, ttl time.Duration) (Link, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = time.Now().UTC().Add(ttl)
	}

	if code != "" {
		if _, exists := s.links[code]; exists {
			return Link{}, ErrCodeTaken
		}
		link := Link{Code: code, URL: url, CreatedAt: time.Now().UTC(), ExpiresAt: expiresAt}
		s.links[code] = &memoryLink{link: link}
		return link, nil
	}

	for {
		code, err := randomCode(6)
		if err != nil {
			return Link{}, err
		}
		if _, exists := s.links[code]; exists {
			continue
		}
		link := Link{Code: code, URL: url, CreatedAt: time.Now().UTC(), ExpiresAt: expiresAt}
		s.links[code] = &memoryLink{link: link}
		return link, nil
	}
}

// Get looks up a link by its short code.
func (s *MemoryStore) Get(code string) (Link, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	l, ok := s.links[code]
	if !ok || l.expired() {
		return Link{}, false, nil
	}
	return l.link, true, nil
}

// RecordHit increments code's hit count and sets its last-accessed time to
// now. It is a no-op if code doesn't exist or has expired.
func (s *MemoryStore) RecordHit(code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	l, ok := s.links[code]
	if !ok || l.expired() {
		return nil
	}
	l.hitCount++
	l.lastAccessedAt = time.Now().UTC()
	return nil
}

// Stats returns usage counters for code.
func (s *MemoryStore) Stats(code string) (Stats, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	l, ok := s.links[code]
	if !ok || l.expired() {
		return Stats{}, false, nil
	}
	return Stats{
		Code:           l.link.Code,
		URL:            l.link.URL,
		CreatedAt:      l.link.CreatedAt,
		ExpiresAt:      l.link.ExpiresAt,
		HitCount:       l.hitCount,
		LastAccessedAt: l.lastAccessedAt,
	}, true, nil
}

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randomCode(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate short code: %w", err)
	}
	for i, b := range buf {
		buf[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(buf), nil
}
