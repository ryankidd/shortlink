package store_test

import (
	"testing"
	"time"

	"github.com/ryankidd/shortlink/internal/store"
)

func TestMemoryStoreExpiredLinkTreatedAsGone(t *testing.T) {
	s := store.NewMemoryStore()

	link, err := s.Create("https://example.com/short-lived", "", time.Millisecond)
	if err != nil {
		t.Fatalf("create link: %v", err)
	}

	time.Sleep(5 * time.Millisecond)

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

func TestMemoryStoreNoTTLNeverExpires(t *testing.T) {
	s := store.NewMemoryStore()

	link, err := s.Create("https://example.com/forever", "", 0)
	if err != nil {
		t.Fatalf("create link: %v", err)
	}
	if !link.ExpiresAt.IsZero() {
		t.Fatalf("expected no expiry, got %v", link.ExpiresAt)
	}

	if _, ok, err := s.Get(link.Code); err != nil || !ok {
		t.Fatalf("expected link to still resolve, got ok=%v err=%v", ok, err)
	}
}
