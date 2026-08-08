package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ryankidd/shortlink/internal/server"
	"github.com/ryankidd/shortlink/internal/store"
)

func TestCreateAndResolveLink(t *testing.T) {
	handler := server.New(store.NewMemoryStore())
	srv := httptest.NewServer(handler)
	defer srv.Close()

	createBody := strings.NewReader(`{"url":"https://example.com/some/page"}`)
	resp, err := http.Post(srv.URL+"/links", "application/json", createBody)
	if err != nil {
		t.Fatalf("create request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	var created struct {
		Code string `json:"code"`
		URL  string `json:"url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if created.Code == "" {
		t.Fatal("expected a non-empty short code")
	}

	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resolveResp, err := client.Get(srv.URL + "/" + created.Code)
	if err != nil {
		t.Fatalf("resolve request failed: %v", err)
	}
	defer resolveResp.Body.Close()

	if resolveResp.StatusCode != http.StatusFound {
		t.Fatalf("expected 302, got %d", resolveResp.StatusCode)
	}
	if got := resolveResp.Header.Get("Location"); got != "https://example.com/some/page" {
		t.Fatalf("expected redirect to original URL, got %q", got)
	}
}

func TestResolveUnknownCode(t *testing.T) {
	handler := server.New(store.NewMemoryStore())
	srv := httptest.NewServer(handler)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/doesnotexist")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}
