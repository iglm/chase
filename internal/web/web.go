// Package web is Chase's token-light internet: search and fetch in
// pure Go (standard library only), no browser, no Python, no cookies.
//
// Design, cheapest first:
//   - Search through a configured provider chain: self-hosted SearXNG
//     (no key, owner's server), Brave Search API, or Tavily. Results
//     are title+URL+snippet only, capped, so a search costs 0 model
//     tokens and almost no context.
//   - Fetch/read any public link through the universal reader
//     github.com/iglm/lectura-web-universal (Lucas's own MIT repo,
//     metadata first: OpenGraph/Twitter Cards/JSON-LD/oEmbed/RSS,
//     FxEmbed for X, then readable text), capped in bytes/chars.
//     No JavaScript, no login, no cookies: a wall stays a wall.
//   - SSRF guard: only http/https, no URL credentials, every resolved
//     IP must be public (private/loopback/link-local rejected) unless
//     the owner explicitly allows private targets, redirects are
//     revalidated, response size and time are capped.
//
// What this deliberately is NOT: a logged-in browser agent (that is
// what browser-use / Agent Reach cookie channels do). Chase never
// reuses anyone's session cookies and never evades a login wall.
package web

import (
	"github.com/iglm/chase/internal/httpx"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/lectura-web-universal/lector"
)

// Result is one search hit: just enough to cite, nothing more.
type Result struct {
	Title   string
	URL     string
	Snippet string
}

// Page is one public link read by lectura-web-universal, reduced to
// citable structured data. Via says which metadata path answered
// (opengraph | json-ld | fxembed | texto).
type Page struct {
	URL         string
	Title       string
	Text        string
	Via         string
	Author      string
	Description string
	Site        string
	Published   string
	Warning     string
	Feeds       []string
	OEmbed      string
}

// Client holds provider configuration. Zero value = fetch only;
// search needs at least one provider (see FromEnv / chase setup).
type Client struct {
	SearXNGURL   string // e.g. http://127.0.0.1:8080 (owner's instance)
	BraveKey     string
	TavilyKey    string
	Timeout      time.Duration
	MaxResults   int
	MaxBytes     int64
	MaxChars     int
	AllowPrivate bool         // owner opt-in: fetch LAN/localhost targets
	HTTP         *http.Client // search providers only; reading is lector's
}

// FromEnv builds the client from CHASE_WEB_* / provider variables.
// Keys live only in the environment, never in files in the repo.
func FromEnv() *Client {
	c := &Client{
		SearXNGURL:   strings.TrimRight(os.Getenv("CHASE_SEARXNG_URL"), "/"),
		BraveKey:     os.Getenv("CHASE_BRAVE_API_KEY"),
		TavilyKey:    os.Getenv("CHASE_TAVILY_API_KEY"),
		Timeout:      12 * time.Second,
		MaxResults:   5,
		MaxBytes:     2 << 20,
		MaxChars:     6000,
		AllowPrivate: os.Getenv("CHASE_WEB_ALLOW_PRIVATE") == "1",
	}
	if v := os.Getenv("CHASE_WEB_MAX_RESULTS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 10 {
			c.MaxResults = n
		}
	}
	if v := os.Getenv("CHASE_WEB_TIMEOUT_MS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 1000 {
			c.Timeout = time.Duration(n) * time.Millisecond
		}
	}
	return c
}

// SearchProviders lists configured providers in chain order.
func (c *Client) SearchProviders() []string {
	var out []string
	if c.SearXNGURL != "" {
		out = append(out, "searxng")
	}
	if c.BraveKey != "" {
		out = append(out, "brave")
	}
	if c.TavilyKey != "" {
		out = append(out, "tavily")
	}
	return out
}

// SearchEnabled reports whether any search provider is configured.
func (c *Client) SearchEnabled() bool { return len(c.SearchProviders()) > 0 }

// Status is the one-line honest state for /status. No secrets.
func (c *Client) Status(lang string) string {
	p := c.SearchProviders()
	if lang == "en" {
		if len(p) == 0 {
			return "reads any public link via lectura-web-universal (search: no provider yet — chase setup)"
		}
		return "search via " + strings.Join(p, "→") + " + reads links via lectura-web-universal"
	}
	if len(p) == 0 {
		return "lee cualquier enlace público con lectura-web-universal (búsqueda: sin proveedor aún — chase setup)"
	}
	return "busca vía " + strings.Join(p, "→") + " + lee enlaces con lectura-web-universal"
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return httpx.Client(c.Timeout)
}

// Search tries providers in order and returns the first success.
// The query never reaches the model: 0 model tokens.
func (c *Client) Search(ctx context.Context, query string) ([]Result, string, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, "", fmt.Errorf("consulta vacía / empty query")
	}
	if !c.SearchEnabled() {
		return nil, "", fmt.Errorf("sin proveedor de búsqueda: configura CHASE_SEARXNG_URL, CHASE_BRAVE_API_KEY o CHASE_TAVILY_API_KEY (chase setup) / no search provider configured")
	}
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	var errs []string
	for _, p := range c.SearchProviders() {
		var res []Result
		var err error
		switch p {
		case "searxng":
			res, err = c.searchSearXNG(ctx, query)
		case "brave":
			res, err = c.searchBrave(ctx, query)
		case "tavily":
			res, err = c.searchTavily(ctx, query)
		}
		if err == nil && len(res) > 0 {
			if len(res) > c.MaxResults {
				res = res[:c.MaxResults]
			}
			return res, p, nil
		}
		if err != nil {
			errs = append(errs, p+": "+err.Error())
		} else {
			errs = append(errs, p+": sin resultados")
		}
	}
	return nil, "", fmt.Errorf("búsqueda falló (%s)", strings.Join(errs, "; "))
}

func (c *Client) getJSON(ctx context.Context, rawurl string, headers map[string]string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawurl, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Chase/0.5 (+https://github.com/iglm/chase)")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out)
}

func (c *Client) searchSearXNG(ctx context.Context, q string) ([]Result, error) {
	// SearXNG is the owner's own instance (often localhost on the
	// server), so the SSRF guard for arbitrary pages does not apply
	// to this configured endpoint.
	u := c.SearXNGURL + "/search?q=" + url.QueryEscape(q) + "&format=json&language=es"
	var body struct {
		Results []struct {
			Title   string `json:"title"`
			URL     string `json:"url"`
			Content string `json:"content"`
		} `json:"results"`
	}
	if err := c.getJSON(ctx, u, nil, &body); err != nil {
		return nil, err
	}
	var out []Result
	for _, r := range body.Results {
		out = append(out, Result{r.Title, r.URL, trimSnippet(r.Content)})
	}
	return out, nil
}

func (c *Client) searchBrave(ctx context.Context, q string) ([]Result, error) {
	u := "https://api.search.brave.com/res/v1/web/search?q=" + url.QueryEscape(q) +
		"&count=" + strconv.Itoa(c.MaxResults)
	var body struct {
		Web struct {
			Results []struct {
				Title       string `json:"title"`
				URL         string `json:"url"`
				Description string `json:"description"`
			} `json:"results"`
		} `json:"web"`
	}
	if err := c.getJSON(ctx, u, map[string]string{"X-Subscription-Token": c.BraveKey}, &body); err != nil {
		return nil, err
	}
	var out []Result
	for _, r := range body.Web.Results {
		out = append(out, Result{stripTags(r.Title), r.URL, trimSnippet(stripTags(r.Description))})
	}
	return out, nil
}

func (c *Client) searchTavily(ctx context.Context, q string) ([]Result, error) {
	payload, _ := json.Marshal(map[string]any{
		"query": q, "max_results": c.MaxResults, "search_depth": "basic",
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://api.tavily.com/search", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.TavilyKey)
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var body struct {
		Results []struct {
			Title   string `json:"title"`
			URL     string `json:"url"`
			Content string `json:"content"`
		} `json:"results"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body); err != nil {
		return nil, err
	}
	var out []Result
	for _, r := range body.Results {
		out = append(out, Result{r.Title, r.URL, trimSnippet(r.Content)})
	}
	return out, nil
}

func stripTags(s string) string {
	for {
		i := strings.Index(s, "<")
		j := strings.Index(s, ">")
		if i < 0 || j < i {
			break
		}
		s = s[:i] + " " + s[j+1:]
	}
	return strings.Join(strings.Fields(s), " ")
}

func trimSnippet(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 300 {
		s = s[:300] + "…"
	}
	return s
}

// --- Reading: lectura-web-universal engine --------------------------

// Fetch reads one public link with the universal reader
// (github.com/iglm/lectura-web-universal): metadata first
// (OpenGraph/Twitter Cards/JSON-LD/oEmbed/RSS, FxEmbed for X), then
// readable text. Anti-SSRF, canonicalization, size/time caps and
// login-wall honesty live in that library, shared with the CLI.
// No cookies, no JavaScript, no login: a wall stays a wall.
func (c *Client) Fetch(ctx context.Context, rawurl string) (Page, error) {
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 12 * time.Second
	}
	maxBytes := c.MaxBytes
	if maxBytes <= 0 {
		maxBytes = 2 << 20
	}
	r, err := lector.Leer(ctx, rawurl, lector.Opciones{
		Timeout:          timeout,
		MaxBytes:         maxBytes,
		PermitirPrivados: c.AllowPrivate,
	})
	if err != nil {
		return Page{}, err
	}
	text := r.Texto
	maxChars := c.MaxChars
	if maxChars <= 0 {
		maxChars = 6000
	}
	if len([]rune(text)) > maxChars {
		text = string([]rune(text)[:maxChars]) + "\n…[recortado por presupuesto]"
	}
	if strings.TrimSpace(text) == "" && strings.TrimSpace(r.Titulo) == "" {
		return Page{}, fmt.Errorf("sin texto legible (¿página con JavaScript o muro de login? Chase no usa cookies ni evade muros)")
	}
	final := r.FinalURL
	if final == "" {
		final = r.URL
	}
	return Page{
		URL: final, Title: r.Titulo, Text: text, Via: r.Via,
		Author: r.Autor, Description: r.Descripcion, Site: r.Sitio,
		Published: r.Publicado, Warning: r.Aviso, Feeds: r.Feeds,
		OEmbed: r.OEmbed,
	}, nil
}
