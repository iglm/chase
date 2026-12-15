// Package web is Chase's token-light internet: search and fetch in
// pure Go (standard library only), no browser, no Python, no cookies.
//
// Design, cheapest first:
//   - Search through a configured provider chain: self-hosted SearXNG
//     (no key, owner's server), Brave Search API, or Tavily. Results
//     are title+URL+snippet only, capped, so a search costs 0 model
//     tokens and almost no context.
//   - Fetch a public page directly and extract readable text with a
//     small built-in extractor (scripts/nav/footer stripped), capped
//     in bytes and characters. No JavaScript, no login, no cookies:
//     pages that need a session are out of scope by design.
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
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Result is one search hit: just enough to cite, nothing more.
type Result struct {
	Title   string
	URL     string
	Snippet string
}

// Page is one fetched page reduced to readable text.
type Page struct {
	URL   string
	Title string
	Text  string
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
	AllowPrivate bool // owner opt-in: fetch LAN/localhost targets
	HTTP         *http.Client
	Resolver     *net.Resolver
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
			return "fetch public pages (search: no provider yet — chase setup)"
		}
		return "search via " + strings.Join(p, "→") + " + fetch public pages"
	}
	if len(p) == 0 {
		return "lee páginas públicas (búsqueda: sin proveedor aún — chase setup)"
	}
	return "busca vía " + strings.Join(p, "→") + " + lee páginas públicas"
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: c.Timeout}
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

func trimSnippet(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 300 {
		s = s[:300] + "…"
	}
	return s
}

// --- Fetch with SSRF guard -------------------------------------------

// validateURL enforces scheme/host rules and resolves the host,
// rejecting non-public IPs unless the owner opted in. It returns the
// validated IPs so the dialer connects to exactly those (no DNS
// rebinding between check and connect).
func (c *Client) validateURL(ctx context.Context, raw string) (*url.URL, []net.IP, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, nil, fmt.Errorf("URL inválida")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, nil, fmt.Errorf("solo http/https (recibido %q)", u.Scheme)
	}
	if u.User != nil {
		return nil, nil, fmt.Errorf("URL con credenciales no permitida")
	}
	host := u.Hostname()
	if host == "" {
		return nil, nil, fmt.Errorf("URL sin host")
	}
	resolver := c.Resolver
	if resolver == nil {
		resolver = net.DefaultResolver
	}
	var ips []net.IP
	if ip := net.ParseIP(host); ip != nil {
		ips = []net.IP{ip}
	} else {
		addrs, err := resolver.LookupIPAddr(ctx, host)
		if err != nil {
			return nil, nil, fmt.Errorf("no resuelve %s", host)
		}
		for _, a := range addrs {
			ips = append(ips, a.IP)
		}
	}
	if len(ips) == 0 {
		return nil, nil, fmt.Errorf("sin IPs para %s", host)
	}
	if !c.AllowPrivate {
		for _, ip := range ips {
			if !isPublicIP(ip) {
				return nil, nil, fmt.Errorf("destino no público rechazado (%s → %s); CHASE_WEB_ALLOW_PRIVATE=1 solo si es tu red", host, ip)
			}
		}
	}
	return u, ips, nil
}

func isPublicIP(ip net.IP) bool {
	return ip.IsGlobalUnicast() && !ip.IsPrivate()
}

// guardedClient builds an HTTP client whose dialer only connects to
// IPs validated for the exact host being dialed (redirects included).
func (c *Client) guardedClient(ctx context.Context) *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		ForceAttemptHTTP2:     true,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: c.Timeout,
		DialContext: func(dctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			// Revalidate at dial time: this is the check that counts.
			probe := &url.URL{Scheme: "https", Host: addr}
			_, ips, err := c.validateURL(dctx, probe.String())
			if err != nil {
				return nil, err
			}
			var lastErr error
			for _, ip := range ips {
				conn, err := dialer.DialContext(dctx, network, net.JoinHostPort(ip.String(), port))
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			_ = host
			return nil, lastErr
		},
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	}
	return &http.Client{
		Timeout:   c.Timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("demasiadas redirecciones")
			}
			_, _, err := c.validateURL(req.Context(), req.URL.String())
			return err
		},
	}
}

// Fetch downloads one public page and returns readable text, capped.
// No cookies, no JavaScript, no login: a wall stays a wall.
func (c *Client) Fetch(ctx context.Context, rawurl string) (Page, error) {
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	u, _, err := c.validateURL(ctx, rawurl)
	if err != nil {
		return Page{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return Page{}, err
	}
	req.Header.Set("User-Agent", "Chase/0.5 (+https://github.com/iglm/chase)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,text/plain,application/json;q=0.8")
	resp, err := c.guardedClient(ctx).Do(req)
	if err != nil {
		return Page{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return Page{}, fmt.Errorf("HTTP %d en %s", resp.StatusCode, u.Host)
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if ct != "" && !strings.Contains(ct, "text/") && !strings.Contains(ct, "json") &&
		!strings.Contains(ct, "xml") && !strings.Contains(ct, "xhtml") {
		return Page{}, fmt.Errorf("tipo no legible: %s", ct)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, c.MaxBytes+1))
	if err != nil {
		return Page{}, err
	}
	if int64(len(body)) > c.MaxBytes {
		body = body[:c.MaxBytes]
	}
	title, text := ExtractText(string(body))
	if len([]rune(text)) > c.MaxChars {
		text = string([]rune(text)[:c.MaxChars]) + "\n…[recortado por presupuesto]"
	}
	if strings.TrimSpace(text) == "" {
		return Page{}, fmt.Errorf("sin texto legible (¿página con JavaScript o muro de login? Chase no usa cookies ni evade muros)")
	}
	final := u.String()
	if resp.Request != nil && resp.Request.URL != nil {
		final = resp.Request.URL.String()
	}
	return Page{URL: final, Title: title, Text: text}, nil
}

// --- Readable-text extraction (small, dependency-free) ---------------

var (
	reTitle   = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	reDrop    = regexp.MustCompile(`(?is)<(script|style|noscript|svg|nav|footer|header|aside|form|iframe|button|select|textarea)[\s>].*?</(script|style|noscript|svg|nav|footer|header|aside|form|iframe|button|select|textarea)>`)
	reComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	reBreak   = regexp.MustCompile(`(?i)</(p|div|li|h[1-6]|tr|article|section|blockquote)>|<br\s*/?>`)
	reTag     = regexp.MustCompile(`(?s)<[^>]+>`)
	reSpaces  = regexp.MustCompile(`[ \t\f\v]+`)
	reBlank   = regexp.MustCompile(`\n{3,}`)
)

func stripTags(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(reTag.ReplaceAllString(s, " "))), " ")
}

// ExtractText reduces HTML to title + readable text. It is not a full
// Readability port; it is deliberately small, deterministic and free.
func ExtractText(doc string) (title, text string) {
	if m := reTitle.FindStringSubmatch(doc); m != nil {
		title = stripTags(m[1])
	}
	s := reComment.ReplaceAllString(doc, " ")
	s = reDrop.ReplaceAllString(s, "\n")
	s = reBreak.ReplaceAllString(s, "\n")
	s = reTag.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	var lines []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(reSpaces.ReplaceAllString(line, " "))
		// Drop navigation crumbs and one-word lines: they are noise
		// that would only burn context downstream.
		if len([]rune(line)) < 25 && !strings.Contains(line, ".") {
			continue
		}
		lines = append(lines, line)
	}
	text = reBlank.ReplaceAllString(strings.Join(lines, "\n"), "\n\n")
	return title, strings.TrimSpace(text)
}
