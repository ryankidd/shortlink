// Command shortlinkd runs the shortlink HTTP server.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/ryankidd/shortlink/internal/server"
	"github.com/ryankidd/shortlink/internal/store"
)

func main() {
	addr := ":" + envOr("PORT", "8080")

	s, err := newStore()
	if err != nil {
		log.Fatalf("set up store: %v", err)
	}

	handler := server.WithCORS(server.New(s), os.Getenv("ALLOWED_ORIGIN"))

	log.Printf("shortlinkd listening on %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}

// newStore returns a PostgresStore backed by DATABASE_URL if set, or an
// in-memory store otherwise.
func newStore() (store.Store, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return store.NewMemoryStore(), nil
	}
	return store.NewPostgresStore(dsn)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
