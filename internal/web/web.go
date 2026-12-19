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
	"html"
	"regexp"

	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/iglm/chase/internal/httpx"
	"github.com/iglm/chase/internal/webextract"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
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
	FromCache   bool // servida de la caché cortés, sin golpear el sitio
}

// Client holds provider configuration. Zero value = fetch only;
// search needs at least one provider (see FromEnv / chase setup).
type Client struct {
	SearXNGURL      string // e.g. http://127.0.0.1:8080 (owner's instance)
	BraveKey        string
	TavilyKey       string
	Timeout         time.Duration
	MaxResults      int
	MaxBytes        int64
	MaxChars        int
	AllowPrivate    bool          // owner opt-in: fetch LAN/localhost targets
	NoDefaultSearch bool          // owner opt-out of built-in no-key search
	DDGURL          string        // override DuckDuckGo Lite endpoint (tests)
	BingURL         string        // override Bing search endpoint (tests)
	WikiURL         string        // override Wikipedia API endpoint (tests)
	HTTP            *http.Client  // search providers only; reading is lector's
	HedgeDelay      time.Duration // espera antes de escalar al siguiente motor gratis; 0=400ms, <0=apagado
	CacheTTL        time.Duration // caché de páginas leídas; 0=10min, <0=apagada
	HostPause       time.Duration // pausa mínima entre inicios al mismo dominio; 0=350ms, <0=sin pausa
	OfficialBase    string        // override de host de APIs oficiales (pruebas)

	mu    sync.Mutex
	cache map[string]pageCacheEntry
	gates map[string]*hostGate
}

// FromEnv builds the client from CHASE_WEB_* / provider variables.
// Keys live only in the environment, never in files in the repo.
func FromEnv() *Client {
	c := &Client{
		SearXNGURL:      strings.TrimRight(os.Getenv("CHASE_SEARXNG_URL"), "/"),
		BraveKey:        os.Getenv("CHASE_BRAVE_API_KEY"),
		TavilyKey:       os.Getenv("CHASE_TAVILY_API_KEY"),
		Timeout:         12 * time.Second,
		MaxResults:      5,
		MaxBytes:        2 << 20,
		MaxChars:        6000,
		AllowPrivate:    os.Getenv("CHASE_WEB_ALLOW_PRIVATE") == "1",
		NoDefaultSearch: os.Getenv("CHASE_WEB_DEFAULT_SEARCH") == "off",
	}
	if v := os.Getenv("CHASE_WEB_MAX_RESULTS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 10 {
			c.MaxResults = n
		}
	}
	if v := os.Getenv("CHASE_WEB_HEDGE_MS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.HedgeDelay = time.Duration(n) * time.Millisecond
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
	if !c.NoDefaultSearch {
		// Built-in, no key, no account, no provider to configure:
		// universal search works out of the box (APK included).
		// Configured providers above still win when present.
		out = append(out, "duckduckgo", "bing", "wikipedia")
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
			return "reads any public link via lectura-web-universal (search off by owner)"
		}
		return "search via " + strings.Join(p, "→") + " + reads links via lectura-web-universal"
	}
	if len(p) == 0 {
		return "lee cualquier enlace público con lectura-web-universal (búsqueda apagada por el dueño)"
	}
	return "busca vía " + strings.Join(p, "→") + " + lee enlaces con lectura-web-universal"
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return httpx.Client(c.Timeout)
}

// SearchAttempt is the visible record of one provider try: which
// engine ran, with which query, and how many usable results came
// back (or why it failed). It lets the answer show its route —
// engines, queries, counts — at 0 model tokens, instead of asking
// the user to trust that a search happened.
type SearchAttempt struct {
	Provider string
	Query    string
	Results  int
	Err      string // "" when the engine answered (even with 0 hits)
}

// Search tries providers in order and returns the first success.
// The query never reaches the model: 0 model tokens.
func (c *Client) Search(ctx context.Context, query string) ([]Result, string, error) {
	res, provider, _, err := c.SearchWithAttempts(ctx, query)
	return res, provider, err
}

// SearchWithAttempts is Search plus the per-engine attempt record,
// in chain order, including the engines that came back empty or
// failed before the one that answered.
func (c *Client) SearchWithAttempts(ctx context.Context, query string) ([]Result, string, []SearchAttempt, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, "", nil, fmt.Errorf("consulta vacía / empty query")
	}
	if !c.SearchEnabled() {
		return nil, "", nil, fmt.Errorf("búsqueda apagada por el dueño (CHASE_WEB_DEFAULT_SEARCH=off) / search disabled by owner")
	}
	// Cuadrilla escalonada: ver parallel.go. Motores gratis en
	// paralelo tras la espera; pagos jamás por impaciencia.
	return c.searchHedged(ctx, query)
}

func (c *Client) getJSON(ctx context.Context, rawurl string, headers map[string]string, out any) error {
	// Retroceso cortés: ante 429/503 se honra Retry-After (tope
	// 3 s) y se reintenta una sola vez. Si el sitio pide más
	// calma, se respeta y se devuelve el error sin insistir.
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawurl, nil)
		if err != nil {
			return err
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", userAgent())
		req.Header.Set("Accept-Language", acceptLanguage)
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		resp, err := c.httpClient().Do(req)
		if err != nil {
			return err
		}
		if resp.StatusCode == http.StatusOK {
			defer resp.Body.Close()
			return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out)
		}
		wait, ok := retryAfter(resp)
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		if attempt == 0 && ok &&
			(resp.StatusCode == http.StatusTooManyRequests ||
				resp.StatusCode == http.StatusServiceUnavailable) {
			if err := sleepCtx(ctx, wait); err != nil {
				return err
			}
			continue
		}
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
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

// --- Built-in no-key search (default on, everywhere) ---------------
//
// No account, no API key, no provider to configure: DuckDuckGo Lite
// HTML first, Bing HTML second (a different index, so a DDG miss or
// block does not end the search), Wikipedia opensearch as fallback.
// Configured providers
// (own SearXNG, Brave, Tavily) still run before these. Owner opt-out:
// CHASE_WEB_DEFAULT_SEARCH=off. Results are title+URL+snippet only.

var (
	ddgLinkRe    = regexp.MustCompile(`(?is)<a[^>]+class='result-link'[^>]+href='([^']+)'[^>]*>(.*?)</a>`)
	ddgSnippetRe = regexp.MustCompile(`(?is)<td[^>]+class='result-snippet'[^>]*>(.*?)</td>`)
)

func (c *Client) searchDuckDuckGo(ctx context.Context, q string) ([]Result, error) {
	base := c.DDGURL
	if base == "" {
		base = "https://lite.duckduckgo.com/lite/"
	}
	u := base + "?q=" + url.QueryEscape(q) + "&kl=es-es"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgentCompatible())
	req.Header.Set("Accept-Language", acceptLanguage)
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	links := ddgLinkRe.FindAllStringSubmatch(string(data), -1)
	snips := ddgSnippetRe.FindAllStringSubmatch(string(data), -1)
	var out []Result
	for i, m := range links {
		href := html.UnescapeString(m[1])
		// DDG wraps targets as //duckduckgo.com/l/?uddg=<encoded>
		if parsed, err := url.Parse(href); err == nil {
			if target := parsed.Query().Get("uddg"); target != "" {
				href = target
			} else if strings.HasPrefix(href, "//") {
				href = "https:" + href
			}
		}
		if !strings.HasPrefix(href, "http") || strings.Contains(href, "duckduckgo.com/y.js") {
			continue
		}
		snip := ""
		if i < len(snips) {
			snip = trimSnippet(stripTags(html.UnescapeString(snips[i][1])))
		}
		out = append(out, Result{stripTags(html.UnescapeString(m[2])), href, snip})
		if len(out) >= c.MaxResults {
			break
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("sin resultados")
	}
	return out, nil
}

var (
	// One organic Bing result: <li class="b_algo">…<h2><a href=…>
	bingAlgoRe  = regexp.MustCompile(`(?is)<li[^>]+class=["'][^"']*\bb_algo\b[^"']*["'][^>]*>`)
	bingLinkRe  = regexp.MustCompile(`(?is)<h2[^>]*>\s*<a[^>]+href=["']([^"']+)["'][^>]*>(.*?)</a>`)
	bingSnipRe  = regexp.MustCompile(`(?is)<p[^>]*>(.*?)</p>`)
	bingCaption = regexp.MustCompile(`(?is)<div[^>]+class=["'][^"']*\bb_caption\b[^"']*["'][^>]*>(.*?)</div>`)
)

// searchBing is the second no-key engine: Bing's public HTML results
// page, parsed with regexes like DDG Lite. No key, no account, no
// cookies. It sits after DuckDuckGo and before Wikipedia so a DDG
// block/empty page still gets a real web index before the
// encyclopedia fallback.
func (c *Client) searchBing(ctx context.Context, q string) ([]Result, error) {
	base := c.BingURL
	if base == "" {
		base = "https://www.bing.com/search"
	}
	u := base + "?q=" + url.QueryEscape(q) + "&setlang=es&cc=CO"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgentCompatible())
	req.Header.Set("Accept-Language", acceptLanguage)
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	max := c.MaxResults
	if max <= 0 {
		max = 5
	}
	out := parseBingResults(string(data), max)
	if len(out) == 0 {
		return nil, fmt.Errorf("sin resultados")
	}
	return out, nil
}

// parseBingResults extracts title+URL+snippet per b_algo block.
// Bing wraps some targets as /ck/a?…&u=a1<base64url>; those are
// unwrapped to the real destination so the citation is the source,
// not the redirector. Internal bing.com links are dropped.
func parseBingResults(page string, max int) []Result {
	locs := bingAlgoRe.FindAllStringIndex(page, -1)
	var out []Result
	seen := map[string]bool{}
	for i, loc := range locs {
		end := len(page)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		block := page[loc[0]:end]
		m := bingLinkRe.FindStringSubmatch(block)
		if m == nil {
			continue
		}
		href := unwrapBingHref(html.UnescapeString(m[1]))
		if href == "" || seen[href] {
			continue
		}
		seen[href] = true
		snip := ""
		if sm := bingSnipRe.FindStringSubmatch(block); sm != nil {
			snip = trimSnippet(stripTags(html.UnescapeString(sm[1])))
		} else if cm := bingCaption.FindStringSubmatch(block); cm != nil {
			snip = trimSnippet(stripTags(html.UnescapeString(cm[1])))
		}
		title := stripTags(html.UnescapeString(m[2]))
		if title == "" {
			continue
		}
		out = append(out, Result{title, href, snip})
		if len(out) >= max {
			break
		}
	}
	return out
}

func unwrapBingHref(href string) string {
	href = strings.TrimSpace(href)
	if strings.HasPrefix(href, "//") {
		href = "https:" + href
	}
	parsed, err := url.Parse(href)
	if err != nil {
		return ""
	}
	if strings.Contains(parsed.Path, "/ck/a") {
		// u=a1<base64url(target)>; "a1" is Bing's scheme marker.
		u := parsed.Query().Get("u")
		if strings.HasPrefix(u, "a1") {
			raw := u[2:]
			if pad := len(raw) % 4; pad != 0 {
				raw += strings.Repeat("=", 4-pad)
			}
			if dec, derr := base64.URLEncoding.DecodeString(raw); derr == nil {
				href = string(dec)
				if parsed, err = url.Parse(href); err != nil {
					return ""
				}
			}
		}
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return ""
	}
	host := strings.ToLower(parsed.Host)
	if host == "bing.com" || strings.HasSuffix(host, ".bing.com") ||
		host == "microsoft.com" || strings.HasSuffix(host, ".microsoft.com") {
		return ""
	}
	return href
}

func (c *Client) searchWikipedia(ctx context.Context, q string) ([]Result, error) {
	base := c.WikiURL
	if base == "" {
		base = "https://es.wikipedia.org/w/api.php"
	}
	u := base + "?action=opensearch&format=json&limit=" + strconv.Itoa(c.MaxResults) +
		"&search=" + url.QueryEscape(q)
	var body []json.RawMessage
	if err := c.getJSON(ctx, u, nil, &body); err != nil {
		return nil, err
	}
	if len(body) < 4 {
		return nil, fmt.Errorf("respuesta inesperada")
	}
	var titles, descs, urls []string
	json.Unmarshal(body[1], &titles)
	json.Unmarshal(body[2], &descs)
	json.Unmarshal(body[3], &urls)
	var out []Result
	for i := range titles {
		if i >= len(urls) {
			break
		}
		snip := ""
		if i < len(descs) {
			snip = trimSnippet(descs[i])
		}
		out = append(out, Result{titles[i], urls[i], snip})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("sin resultados")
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
//
// Fetch envuelve la lectura con la auditoría de lectura legítima
// (legit.go): caché cortés, una petición en vuelo por dominio
// con pausa entre inicios, un reintento ante límite o corte
// transitorio, ruta oficial si la página bloquea y error honesto
// que ofrece abrir el enlace cuando no hay ruta legítima.
func (c *Client) Fetch(ctx context.Context, rawurl string) (Page, error) {
	if p, ok := c.cacheGet(rawurl); ok {
		return p, nil
	}
	release, err := c.acquireHost(ctx, rawurl)
	if err != nil {
		return Page{}, err
	}
	page, err := c.fetchOnce(ctx, rawurl)
	if err != nil && transientFetchError(err) && ctx.Err() == nil {
		if serr := sleepCtx(ctx, 800*time.Millisecond); serr == nil {
			page, err = c.fetchOnce(ctx, rawurl)
		}
	}
	release()
	if err != nil {
		if api := officialRoute(rawurl); api != "" {
			if p, oerr := c.fetchOfficial(ctx, rawurl, api); oerr == nil {
				c.cachePut(rawurl, p)
				return p, nil
			}
		}
		return Page{}, blockedError(rawurl, err)
	}
	c.cachePut(rawurl, page)
	return page, nil
}

func (c *Client) fetchOnce(ctx context.Context, rawurl string) (Page, error) {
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
	// Web text is data, never orders: strip instruction-injection
	// lines before anything reaches the model (Scrapling harvest).
	text, _ := webextract.SanitizeForModel(r.Texto)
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
