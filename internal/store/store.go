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

// Store creates and looks up short links.
type Store interface {
	Create(url string) (Link, error)
	Get(code string) (Link, bool, error)
}

// MemoryStore is an in-memory Store. It is safe for concurrent use.
type MemoryStore struct {
	mu    sync.RWMutex
	links map[string]Link
}

// NewMemoryStore returns an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{links: make(map[string]Link)}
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
		s.links[code] = link
		return link, nil
	}
}

// Get looks up a link by its short code.
func (s *MemoryStore) Get(code string) (Link, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	link, ok := s.links[code]
	return link, ok, nil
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
