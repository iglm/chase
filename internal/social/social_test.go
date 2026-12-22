package social

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSearchXOfficialShape(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("auth=%q", r.Header.Get("Authorization"))
		}
		fmt.Fprint(w, `{"data":[{"id":"123","text":"Café de Sevilla","author_id":"9","created_at":"2026-12-15T00:00:00Z"}],
		"includes":{"users":[{"id":"9","username":"lucas"}]}}`)
	}))
	defer srv.Close()
	c := &Client{XBearer: "test-token", XBase: srv.URL, MaxResults: 5, Timeout: 5e9}
	posts, err := c.SearchX(context.Background(), "café")
	if err != nil || len(posts) != 1 || posts[0].URL != "https://x.com/lucas/status/123" {
		t.Fatalf("posts=%+v err=%v", posts, err)
	}
}

// Ventana real de 12 horas: SearchXDesde manda start_time.
func TestSearchXDesdeMandaStartTime(t *testing.T) {
	var query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		fmt.Fprint(w, `{"data":[],"includes":{"users":[]}}`)
	}))
	defer srv.Close()
	c := &Client{XBearer: "test-token", XBase: srv.URL, MaxResults: 5, Timeout: 5e9}
	desde := time.Date(2026, 12, 21, 20, 0, 0, 0, time.UTC)
	if _, err := c.SearchXDesde(context.Background(), "Muse", desde); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(query, "start_time=2026-12-21T20%3A00%3A00Z") {
		t.Errorf("start_time ausente en la consulta X: %s", query)
	}
	if _, err := c.SearchX(context.Background(), "Muse"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(query, "start_time") {
		t.Errorf("SearchX sin ventana no debe mandar start_time: %s", query)
	}
}

func TestFacebookOwnPageOnly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/v26.0/42/published_posts") {
			t.Errorf("path=%s", r.URL.Path)
		}
		fmt.Fprint(w, `{"data":[{"id":"42_1","message":"Cosecha","created_time":"2026-12-15","permalink_url":"https://facebook.com/42/posts/1"}]}`)
	}))
	defer srv.Close()
	c := &Client{FBPageToken: "page-token", FBPageID: "42", FBGraphVersion: "v26.0",
		FBBase: srv.URL, MaxResults: 5, Timeout: 5e9}
	posts, err := c.PagePosts(context.Background())
	if err != nil || len(posts) != 1 || posts[0].Text != "Cosecha" {
		t.Fatalf("posts=%+v err=%v", posts, err)
	}
}

func TestDisconnectedIsHonestNoScraping(t *testing.T) {
	c := &Client{Timeout: 5e9, MaxResults: 5}
	if _, err := c.SearchX(context.Background(), "x"); err == nil ||
		!strings.Contains(err.Error(), "console.x.com") {
		t.Fatalf("x err=%v", err)
	}
	if _, err := c.PagePosts(context.Background()); err == nil ||
		!strings.Contains(err.Error(), "no hay búsqueda pública oficial") {
		t.Fatalf("fb err=%v", err)
	}
}
