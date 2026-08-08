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
	handler := server.New(store.NewMemoryStore())

	log.Printf("shortlinkd listening on %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
