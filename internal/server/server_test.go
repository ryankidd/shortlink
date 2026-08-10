package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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
	defer func() { _ = resp.Body.Close() }()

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
	defer func() { _ = resolveResp.Body.Close() }()

	if resolveResp.StatusCode != http.StatusFound {
		t.Fatalf("expected 302, got %d", resolveResp.StatusCode)
	}
	if got := resolveResp.Header.Get("Location"); got != "https://example.com/some/page" {
		t.Fatalf("expected redirect to original URL, got %q", got)
	}
}

func TestLinkStats(t *testing.T) {
	handler := server.New(store.NewMemoryStore())
	srv := httptest.NewServer(handler)
	defer srv.Close()

	createBody := strings.NewReader(`{"url":"https://example.com/some/page"}`)
	resp, err := http.Post(srv.URL+"/links", "application/json", createBody)
	if err != nil {
		t.Fatalf("create request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	var created struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	statsResp, err := http.Get(srv.URL + "/links/" + created.Code + "/stats")
	if err != nil {
		t.Fatalf("stats request failed: %v", err)
	}
	defer func() { _ = statsResp.Body.Close() }()

	var stats struct {
		Code           string     `json:"code"`
		URL            string     `json:"url"`
		HitCount       int64      `json:"hit_count"`
		LastAccessedAt *time.Time `json:"last_accessed_at"`
	}
	if err := json.NewDecoder(statsResp.Body).Decode(&stats); err != nil {
		t.Fatalf("decode stats: %v", err)
	}
	if stats.HitCount != 0 {
		t.Fatalf("expected 0 hits before any resolve, got %d", stats.HitCount)
	}
	if stats.LastAccessedAt != nil {
		t.Fatal("expected no last-accessed time before any resolve")
	}

	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	for i := 0; i < 3; i++ {
		if _, err := client.Get(srv.URL + "/" + created.Code); err != nil {
			t.Fatalf("resolve request failed: %v", err)
		}
	}

	statsResp2, err := http.Get(srv.URL + "/links/" + created.Code + "/stats")
	if err != nil {
		t.Fatalf("stats request failed: %v", err)
	}
	defer func() { _ = statsResp2.Body.Close() }()

	var stats2 struct {
		HitCount       int64      `json:"hit_count"`
		LastAccessedAt *time.Time `json:"last_accessed_at"`
	}
	if err := json.NewDecoder(statsResp2.Body).Decode(&stats2); err != nil {
		t.Fatalf("decode stats: %v", err)
	}
	if stats2.HitCount != 3 {
		t.Fatalf("expected 3 hits after 3 resolves, got %d", stats2.HitCount)
	}
	if stats2.LastAccessedAt == nil {
		t.Fatal("expected a last-accessed time after resolving")
	}
}

func TestCreateLinkWithCustomAlias(t *testing.T) {
	handler := server.New(store.NewMemoryStore())
	srv := httptest.NewServer(handler)
	defer srv.Close()

	createBody := strings.NewReader(`{"url":"https://example.com/some/page","code":"my-alias"}`)
	resp, err := http.Post(srv.URL+"/links", "application/json", createBody)
	if err != nil {
		t.Fatalf("create request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	var created struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if created.Code != "my-alias" {
		t.Fatalf("expected code %q, got %q", "my-alias", created.Code)
	}
}

func TestCreateLinkAliasCollision(t *testing.T) {
	handler := server.New(store.NewMemoryStore())
	srv := httptest.NewServer(handler)
	defer srv.Close()

	body := `{"url":"https://example.com/some/page","code":"taken"}`
	resp, err := http.Post(srv.URL+"/links", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("create request failed: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	resp2, err := http.Post(srv.URL+"/links", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("create request failed: %v", err)
	}
	defer func() { _ = resp2.Body.Close() }()
	if resp2.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409, got %d", resp2.StatusCode)
	}
}

func TestCreateLinkInvalidAlias(t *testing.T) {
	handler := server.New(store.NewMemoryStore())
	srv := httptest.NewServer(handler)
	defer srv.Close()

	body := `{"url":"https://example.com/some/page","code":"has a space"}`
	resp, err := http.Post(srv.URL+"/links", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("create request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestCreateLinkWithTTL(t *testing.T) {
	handler := server.New(store.NewMemoryStore())
	srv := httptest.NewServer(handler)
	defer srv.Close()

	body := `{"url":"https://example.com/some/page","ttl_seconds":60}`
	resp, err := http.Post(srv.URL+"/links", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("create request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	var created struct {
		Code      string     `json:"code"`
		ExpiresAt *time.Time `json:"expires_at"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if created.ExpiresAt == nil {
		t.Fatal("expected expires_at to be set")
	}
	if until := time.Until(*created.ExpiresAt); until <= 0 || until > 61*time.Second {
		t.Fatalf("expected expires_at ~60s from now, got %v from now", until)
	}
}

func TestCreateLinkRejectsNegativeTTL(t *testing.T) {
	handler := server.New(store.NewMemoryStore())
	srv := httptest.NewServer(handler)
	defer srv.Close()

	body := `{"url":"https://example.com/some/page","ttl_seconds":-1}`
	resp, err := http.Post(srv.URL+"/links", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("create request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestWithCORSSetsHeaders(t *testing.T) {
	handler := server.WithCORS(server.New(store.NewMemoryStore()), "http://localhost:5173")
	srv := httptest.NewServer(handler)
	defer srv.Close()

	req, err := http.NewRequest(http.MethodOptions, srv.URL+"/links", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("preflight request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", resp.StatusCode)
	}
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("expected CORS origin header, got %q", got)
	}
}

func TestWithoutCORSOriginPassesThrough(t *testing.T) {
	handler := server.WithCORS(server.New(store.NewMemoryStore()), "")
	srv := httptest.NewServer(handler)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/doesnotexist")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected no CORS header, got %q", got)
	}
}

func TestLinkStatsUnknownCode(t *testing.T) {
	handler := server.New(store.NewMemoryStore())
	srv := httptest.NewServer(handler)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/links/doesnotexist/stats")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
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
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}
