package store_test

import (
	"os"
	"testing"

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
	t.Cleanup(func() { s.Close() })
	return s
}

func TestPostgresStoreCreateAndGet(t *testing.T) {
	s := postgresStore(t)

	link, err := s.Create("https://example.com/postgres")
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
