// Package daily answers the everyday "what's today like?" questions
// with zero model tokens and no API keys:
//
//   - Weather: Open-Meteo geocoding (city name) + forecast, both
//     keyless. Results are cached for 45 minutes in memory and, when
//     CacheDir is set, in a small JSON file per city.
//   - Headlines: RSS 2.0 / Atom feeds parsed with encoding/xml.
//     Default feeds are editable through the CHASE_RSS_FEEDS
//     environment variable (comma, semicolon or newline separated).
//     Items are deduplicated and sorted newest first.
//   - Dollar: Colombia's official TRM from the open datos.gov.co
//     dataset (no key; Socrata only rate-limits anonymous callers).
//     It is the official daily reference rate, not a live market
//     price, and the Spanish template says so plainly.
//
// Every renderer is a deterministic Spanish template that names its
// source and the hour of the data, so nothing here needs a model to
// phrase it. The HTTP client and the base URLs are fields on Client,
// which is what makes the whole package testable with httptest.
package daily

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultCacheTTL is how long weather, headlines and the TRM are
// reused before hitting the network again.
const DefaultCacheTTL = 45 * time.Minute

const (
	defaultGeocodingBaseURL = "https://geocoding-api.open-meteo.com"
	defaultForecastBaseURL  = "https://api.open-meteo.com"
	// Official TRM dataset on datos.gov.co (Socrata). Anonymous reads
	// are allowed; an app token only raises the rate limit.
	defaultTRMBaseURL = "https://www.datos.gov.co/resource/32sa-8pi3.json"
	defaultUserAgent  = "chase-daily/1.0"
	maxResponseBytes  = 1 << 20 // 1 MiB per upstream response, hard cap
)

// ErrCityNotFound is returned when Open-Meteo geocoding has no match
// for the requested city.
var ErrCityNotFound = errors.New("daily: ciudad no encontrada en Open-Meteo")

// Client fetches weather, headlines and the TRM. The zero value is
// usable (in-memory cache only, default endpoints, default feeds);
// NewClient additionally enables the on-disk cache. All fields are
// injectable for tests. A Client is safe for concurrent use.
type Client struct {
	// HTTPClient performs every request. Nil means a default client
	// with a 15 s timeout. Tests inject srv.Client() from httptest.
	HTTPClient *http.Client
	// GeocodingBaseURL and ForecastBaseURL override the Open-Meteo
	// endpoints (paths /v1/search and /v1/forecast are appended).
	GeocodingBaseURL string
	ForecastBaseURL  string
	// TRMBaseURL overrides the datos.gov.co TRM dataset endpoint.
	TRMBaseURL string
	// Feeds overrides the headline feeds. Empty means: CHASE_RSS_FEEDS
	// if set, otherwise DefaultFeeds.
	Feeds []string
	// CacheDir, when non-empty, enables the simple file cache
	// (one JSON file per city / rate). Empty means memory only.
	CacheDir string
	// CacheTTL overrides DefaultCacheTTL when positive.
	CacheTTL time.Duration
	// Now overrides the clock (tests). Nil means time.Now.
	Now func() time.Time
	// UserAgent overrides the User-Agent header when non-empty.
	UserAgent string

	mu            sync.Mutex
	weatherCache  map[string]cacheEntry[Weather]
	headlineCache map[string]cacheEntry[[]Headline]
	rateCache     *cacheEntry[Rate]
}

type cacheEntry[T any] struct {
	FetchedAt time.Time `json:"fetched_at"`
	Value     T         `json:"value"`
}

// NewClient returns a Client with the file cache enabled under the
// user's cache directory (os.UserCacheDir()/chase/daily) when that
// directory can be determined; otherwise it falls back to the
// in-memory cache only.
func NewClient() *Client {
	c := &Client{}
	if dir, err := os.UserCacheDir(); err == nil && dir != "" {
		c.CacheDir = filepath.Join(dir, "chase", "daily")
	}
	return c
}

func (c *Client) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func (c *Client) ttl() time.Duration {
	if c.CacheTTL > 0 {
		return c.CacheTTL
	}
	return DefaultCacheTTL
}

func (c *Client) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return &http.Client{Timeout: 15 * time.Second}
}

func (c *Client) base(override, def string) string {
	if strings.TrimSpace(override) != "" {
		return strings.TrimRight(strings.TrimSpace(override), "/")
	}
	return def
}

// get performs a bounded GET and returns the body. Non-2xx is an
// error that names the status; bodies are capped at maxResponseBytes.
func (c *Client) get(ctx context.Context, url, accept string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	ua := c.UserAgent
	if ua == "" {
		ua = defaultUserAgent
	}
	req.Header.Set("User-Agent", ua)
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("daily: %s respondió %s", hostOf(url), resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxResponseBytes {
		return nil, fmt.Errorf("daily: respuesta de %s supera el límite de %d bytes", hostOf(url), maxResponseBytes)
	}
	return body, nil
}

func hostOf(rawURL string) string {
	s := strings.TrimPrefix(strings.TrimPrefix(rawURL, "https://"), "http://")
	if i := strings.IndexByte(s, '/'); i >= 0 {
		s = s[:i]
	}
	return s
}

// --- simple file cache (best effort: a broken cache never fails a call) ---

func (c *Client) cacheFile(kind, key string) string {
	if c.CacheDir == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(kind + "\x00" + key))
	return filepath.Join(c.CacheDir, kind+"-"+hex.EncodeToString(sum[:8])+".json")
}

func readCacheFile[T any](path string) (cacheEntry[T], bool) {
	var entry cacheEntry[T]
	if path == "" {
		return entry, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return entry, false
	}
	if err := json.Unmarshal(data, &entry); err != nil {
		return entry, false
	}
	return entry, true
}

func writeCacheFile[T any](path string, entry cacheEntry[T]) {
	if path == "" {
		return
	}
	data, err := json.Marshal(entry)
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, path)
}

func (c *Client) fresh(fetchedAt time.Time) bool {
	return !fetchedAt.IsZero() && c.now().Sub(fetchedAt) < c.ttl()
}

// Brief composes the zero-token daily summary in Spanish: weather
// (skipped when city is empty), headlines and the dollar TRM. It
// never fails as a whole: a section that cannot be fetched says so
// in plain Spanish instead of sinking the rest.
func (c *Client) Brief(ctx context.Context, city string, headlineLimit int) string {
	var b strings.Builder
	b.WriteString("Resumen del día")
	b.WriteString(" (")
	b.WriteString(c.now().In(bogota()).Format("2006-01-02 15:04"))
	b.WriteString(" America/Bogota)\n")

	// Cuadrilla: clima, dólar y titulares son esperas de red
	// independientes; salen en paralelo y se componen en el
	// mismo orden de siempre. Una sección caída no tumba otra.
	var clima, dolar, titulares string
	var wg sync.WaitGroup
	if strings.TrimSpace(city) != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if w, err := c.Weather(ctx, city); err != nil {
				clima = fmt.Sprintf("\nClima: no pude consultarlo para %q (%v).\n", city, err)
			} else {
				clima = "\n" + FormatWeather(w) + "\n"
			}
		}()
	}
	wg.Add(2)
	go func() {
		defer wg.Done()
		if r, err := c.USDToCOP(ctx); err != nil {
			dolar = fmt.Sprintf("\nDólar: no pude consultar la TRM (%v).\n", err)
		} else {
			dolar = "\n" + FormatRate(r) + "\n"
		}
	}()
	go func() {
		defer wg.Done()
		res, err := c.FetchHeadlines(ctx, headlineLimit)
		if err != nil {
			titulares = fmt.Sprintf("\nTitulares: no pude leer ningún feed (%v).\n", err)
			return
		}
		t := "\n" + FormatHeadlines(res.Headlines)
		if len(res.Errors) > 0 {
			t += fmt.Sprintf("\n(%d feed(s) fallaron y se omitieron.)", len(res.Errors))
		}
		titulares = t + "\n"
	}()
	wg.Wait()
	b.WriteString(clima)
	b.WriteString(dolar)
	b.WriteString(titulares)
	return strings.TrimRight(b.String(), "\n")
}

// bogota returns America/Bogota, falling back to a fixed -05:00 zone
// on systems without tzdata (Colombia has no DST, so this is exact).
func bogota() *time.Location {
	if loc, err := time.LoadLocation("America/Bogota"); err == nil {
		return loc
	}
	return time.FixedZone("America/Bogota", -5*60*60)
}

// formatES renders a number the Colombian way: thousands with '.',
// decimals with ','. decimals < 0 means "trim trailing zeros, max 2".
func formatES(v float64, decimals int) string {
	if decimals < 0 {
		s := strconv.FormatFloat(v, 'f', 2, 64)
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
		if s == "-0" {
			s = "0"
		}
		return groupThousands(s)
	}
	return groupThousands(strconv.FormatFloat(v, 'f', decimals, 64))
}

func groupThousands(s string) string {
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	intPart, frac := s, ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		intPart, frac = s[:i], ","+s[i+1:]
	}
	var out []byte
	for i, d := range []byte(intPart) {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, d)
	}
	return sign + string(out) + frac
}
