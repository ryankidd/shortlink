// Package server provides the HTTP API for creating and resolving short links.
package server

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"github.com/ryankidd/shortlink/internal/store"
)

var codePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)

// New returns an http.Handler wiring the short link API to s.
func New(s store.Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /links", createLink(s))
	mux.HandleFunc("GET /links/{code}/stats", linkStats(s))
	mux.HandleFunc("GET /{code}", resolveLink(s))
	return mux
}

// WithCORS wraps h to add CORS headers allowing cross-origin requests from
// origin, so a frontend served on a different port can call the API. If
// origin is empty, h is returned unchanged.
func WithCORS(h http.Handler, origin string) http.Handler {
	if origin == "" {
		return h
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		h.ServeHTTP(w, r)
	})
}

type createRequest struct {
	URL        string `json:"url"`
	Code       string `json:"code"`
	TTLSeconds int    `json:"ttl_seconds"`
}

type linkResponse struct {
	Code      string     `json:"code"`
	URL       string     `json:"url"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

func createLink(s store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req createRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		if !isValidURL(req.URL) {
			http.Error(w, "url must be an absolute http(s) URL", http.StatusBadRequest)
			return
		}
		if req.Code != "" && !codePattern.MatchString(req.Code) {
			http.Error(w, "code must be 1-32 characters of letters, digits, underscore, or hyphen", http.StatusBadRequest)
			return
		}
		if req.TTLSeconds < 0 {
			http.Error(w, "ttl_seconds must not be negative", http.StatusBadRequest)
			return
		}

		link, err := s.Create(req.URL, req.Code, time.Duration(req.TTLSeconds)*time.Second)
		if errors.Is(err, store.ErrCodeTaken) {
			http.Error(w, "code already taken", http.StatusConflict)
			return
		}
		if err != nil {
			http.Error(w, "failed to create link", http.StatusInternalServerError)
			return
		}

		resp := linkResponse{Code: link.Code, URL: link.URL}
		if !link.ExpiresAt.IsZero() {
			resp.ExpiresAt = &link.ExpiresAt
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(resp)
	}
}

func resolveLink(s store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")
		link, ok, err := s.Get(code)
		if err != nil {
			http.Error(w, "failed to resolve link", http.StatusInternalServerError)
			return
		}
		if !ok {
			http.NotFound(w, r)
			return
		}
		if err := s.RecordHit(code); err != nil {
			log.Printf("record hit for %s: %v", code, err)
		}
		http.Redirect(w, r, link.URL, http.StatusFound)
	}
}

type statsResponse struct {
	Code           string     `json:"code"`
	URL            string     `json:"url"`
	CreatedAt      time.Time  `json:"created_at"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
	HitCount       int64      `json:"hit_count"`
	LastAccessedAt *time.Time `json:"last_accessed_at,omitempty"`
}

func linkStats(s store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")
		stats, ok, err := s.Stats(code)
		if err != nil {
			http.Error(w, "failed to load stats", http.StatusInternalServerError)
			return
		}
		if !ok {
			http.NotFound(w, r)
			return
		}

		resp := statsResponse{
			Code:      stats.Code,
			URL:       stats.URL,
			CreatedAt: stats.CreatedAt,
			HitCount:  stats.HitCount,
		}
		if !stats.ExpiresAt.IsZero() {
			resp.ExpiresAt = &stats.ExpiresAt
		}
		if !stats.LastAccessedAt.IsZero() {
			resp.LastAccessedAt = &stats.LastAccessedAt
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}
}

func isValidURL(raw string) bool {
	if raw == "" {
		return false
	}
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}
