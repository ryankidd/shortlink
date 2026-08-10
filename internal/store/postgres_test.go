package store_test

import (
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/ryankidd/shortlink/internal/store"
)

// These tests exercise PostgresStore against a real database. They're
// skipped unless DATABASE_URL points at one; see docker-compose.yml for a
// way to start one locally.
func postgresStore(t *testing.T) *store.PostgresStore {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set, skipping postgres tests")
	}

	s, err := store.NewPostgresStore(dsn)
	if err != nil {
		t.Fatalf("connect to postgres: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestPostgresStoreCreateAndGet(t *testing.T) {
	s := postgresStore(t)

	link, err := s.Create("https://example.com/postgres", "", 0)
	if err != nil {
		t.Fatalf("create link: %v", err)
	}
	if link.Code == "" {
		t.Fatal("expected a non-empty short code")
	}
	if link.CreatedAt.IsZero() {
		t.Fatal("expected created_at to be set")
	}

	got, ok, err := s.Get(link.Code)
	if err != nil {
		t.Fatalf("get link: %v", err)
	}
	if !ok {
		t.Fatal("expected link to be found")
	}
	if got.URL != "https://example.com/postgres" {
		t.Fatalf("expected url %q, got %q", "https://example.com/postgres", got.URL)
	}
}

func TestPostgresStoreGetUnknownCode(t *testing.T) {
	s := postgresStore(t)

	_, ok, err := s.Get("doesnotexist")
	if err != nil {
		t.Fatalf("get link: %v", err)
	}
	if ok {
		t.Fatal("expected link not to be found")
	}
}

func TestPostgresStoreCreateWithCustomCode(t *testing.T) {
	s := postgresStore(t)

	code := fmt.Sprintf("custom-code-%d", time.Now().UnixNano())

	link, err := s.Create("https://example.com/custom", code, 0)
	if err != nil {
		t.Fatalf("create link: %v", err)
	}
	if link.Code != code {
		t.Fatalf("expected code %q, got %q", code, link.Code)
	}

	_, err = s.Create("https://example.com/other", code, 0)
	if !errors.Is(err, store.ErrCodeTaken) {
		t.Fatalf("expected ErrCodeTaken, got %v", err)
	}
}

func TestPostgresStoreExpiredLinkTreatedAsGone(t *testing.T) {
	s := postgresStore(t)

	link, err := s.Create("https://example.com/short-lived", "", time.Millisecond)
	if err != nil {
		t.Fatalf("create link: %v", err)
	}
	if link.ExpiresAt.IsZero() {
		t.Fatal("expected expires_at to be set")
	}

	time.Sleep(50 * time.Millisecond)

	if _, ok, err := s.Get(link.Code); err != nil || ok {
		t.Fatalf("expected expired link to be gone, got ok=%v err=%v", ok, err)
	}
	if _, ok, err := s.Stats(link.Code); err != nil || ok {
		t.Fatalf("expected expired link stats to be gone, got ok=%v err=%v", ok, err)
	}
	if err := s.RecordHit(link.Code); err != nil {
		t.Fatalf("record hit on expired link: %v", err)
	}
}

func TestPostgresStoreRecordHitAndStats(t *testing.T) {
	s := postgresStore(t)

	link, err := s.Create("https://example.com/stats", "", 0)
	if err != nil {
		t.Fatalf("create link: %v", err)
	}

	stats, ok, err := s.Stats(link.Code)
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if !ok {
		t.Fatal("expected stats to be found")
	}
	if stats.HitCount != 0 {
		t.Fatalf("expected 0 hits before any resolve, got %d", stats.HitCount)
	}
	if !stats.LastAccessedAt.IsZero() {
		t.Fatal("expected no last-accessed time before any resolve")
	}

	for i := 0; i < 2; i++ {
		if err := s.RecordHit(link.Code); err != nil {
			t.Fatalf("record hit: %v", err)
		}
	}

	stats, ok, err = s.Stats(link.Code)
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if !ok {
		t.Fatal("expected stats to be found")
	}
	if stats.HitCount != 2 {
		t.Fatalf("expected 2 hits, got %d", stats.HitCount)
	}
	if stats.LastAccessedAt.IsZero() {
		t.Fatal("expected a last-accessed time after recording a hit")
	}
}
