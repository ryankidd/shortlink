// Package server provides the HTTP API for creating and resolving short links.
package server

import (
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/ryankidd/shortlink/internal/store"
)

// New returns an http.Handler wiring the short link API to s.
func New(s store.Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /links", createLink(s))
	mux.HandleFunc("GET /{code}", resolveLink(s))
	return mux
}

type createRequest struct {
	URL string `json:"url"`
}

type linkResponse struct {
	Code string `json:"code"`
	URL  string `json:"url"`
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

		link, err := s.Create(req.URL)
		if err != nil {
			http.Error(w, "failed to create link", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(linkResponse{Code: link.Code, URL: link.URL})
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
		http.Redirect(w, r, link.URL, http.StatusFound)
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
