// Package store provides persistence for short links.
package store

import (
	"crypto/rand"
	"fmt"
	"sync"
	"time"
)

// Link is a single shortened URL.
type Link struct {
	Code      string
	URL       string
	CreatedAt time.Time
}

// Stats holds usage counters for a link. LastAccessedAt is the zero time if
// the link has never been resolved.
type Stats struct {
	Code           string
	URL            string
	CreatedAt      time.Time
	HitCount       int64
	LastAccessedAt time.Time
}

// Store creates and looks up short links.
type Store interface {
	Create(url string) (Link, error)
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

// NewMemoryStore returns an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{links: make(map[string]*memoryLink)}
}

// Create generates a new short code for url and stores it.
func (s *MemoryStore) Create(url string) (Link, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for {
		code, err := randomCode(6)
		if err != nil {
			return Link{}, err
		}
		if _, exists := s.links[code]; exists {
			continue
		}
		link := Link{Code: code, URL: url, CreatedAt: time.Now().UTC()}
		s.links[code] = &memoryLink{link: link}
		return link, nil
	}
}

// Get looks up a link by its short code.
func (s *MemoryStore) Get(code string) (Link, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	l, ok := s.links[code]
	if !ok {
		return Link{}, false, nil
	}
	return l.link, true, nil
}

// RecordHit increments code's hit count and sets its last-accessed time to
// now. It is a no-op if code doesn't exist.
func (s *MemoryStore) RecordHit(code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	l, ok := s.links[code]
	if !ok {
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
	if !ok {
		return Stats{}, false, nil
	}
	return Stats{
		Code:           l.link.Code,
		URL:            l.link.URL,
		CreatedAt:      l.link.CreatedAt,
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
