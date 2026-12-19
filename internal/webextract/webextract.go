// Package webextract is Chase's polite, honest web extraction layer,
// reimplemented in native Go after studying Scrapling (D4Vinci,
// BSD-3-Clause). Ideas harvested: adaptive selectors with a
// structural fingerprint and reported confidence, similar-element
// search, a cost ladder that starts with the cheap route, clean
// sanitized text for the model, per-domain polite pacing, pausable
// resumable crawling with visible limits, owner sessions encrypted
// and revocable, structured data in authorized sessions, saved
// responses for development, robust selector generation, small web
// tools with origin and date, SSRF redirect protection, and honest
// extraction statistics.
//
// Deliberately NOT harvested: fingerprint spoofing, CAPTCHA evasion,
// residential proxies, indiscriminate crawling, or mass personal
// data collection. A wall stays a wall.
package webextract

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Element is one parsed HTML element reduced to what extraction
// needs. No DOM library, no Python: a small tolerant parser.
type Element struct {
	Tag     string
	ID      string
	Classes []string
	Attrs   map[string]string
	Text    string
	Path    string // ancestor chain, e.g. body>main>article
	Index   int    // position among elements of the same tag
}

var (
	tagRe    = regexp.MustCompile(`(?is)<(/?)([a-zA-Z][a-zA-Z0-9-]*)([^>]*)>`)
	attrRe   = regexp.MustCompile(`([a-zA-Z_:][a-zA-Z0-9_:.-]*)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>` + "`" + `]+)))?`)
	scriptRe = regexp.MustCompile(`(?is)<(script|style|noscript|svg|iframe)[^>]*>.*?</(script|style|noscript|svg|iframe)>`)
	spaceRe  = regexp.MustCompile(`\s+`)
)

var voidTags = map[string]bool{"br": true, "img": true, "hr": true, "input": true, "meta": true, "link": true, "source": true}

// Parse extracts elements with their visible text. Tolerant by
// design: broken HTML still yields what can be read honestly.
func Parse(doc string) []Element {
	doc = scriptRe.ReplaceAllString(doc, " ")
	var out []Element
	type frame struct {
		el   Element
		text strings.Builder
	}
	var stack []*frame
	counts := map[string]int{}
	flush := func(f *frame) {
		f.el.Text = strings.TrimSpace(spaceRe.ReplaceAllString(html.UnescapeString(f.text.String()), " "))
		out = append(out, f.el)
		if len(stack) > 0 {
			stack[len(stack)-1].text.WriteString(" " + f.el.Text)
		}
	}
	last := 0
	for _, m := range tagRe.FindAllStringSubmatchIndex(doc, -1) {
		if len(stack) > 0 && m[0] > last {
			stack[len(stack)-1].text.WriteString(doc[last:m[0]])
		}
		last = m[1]
		closing := doc[m[2]:m[3]] == "/"
		tag := strings.ToLower(doc[m[4]:m[5]])
		attrStr := doc[m[6]:m[7]]
		if closing {
			for i := len(stack) - 1; i >= 0; i-- {
				if stack[i].el.Tag == tag {
					for len(stack) > i {
						f := stack[len(stack)-1]
						stack = stack[:len(stack)-1]
						flush(f)
					}
					break
				}
			}
			continue
		}
		attrs := map[string]string{}
		for _, a := range attrRe.FindAllStringSubmatch(attrStr, -1) {
			v := a[2]
			if v == "" {
				v = a[3]
			}
			if v == "" {
				v = a[4]
			}
			attrs[strings.ToLower(a[1])] = html.UnescapeString(v)
		}
		var path []string
		for _, f := range stack {
			path = append(path, f.el.Tag)
		}
		el := Element{Tag: tag, ID: attrs["id"], Attrs: attrs, Path: strings.Join(path, ">"), Index: counts[tag]}
		counts[tag]++
		if c := strings.TrimSpace(attrs["class"]); c != "" {
			el.Classes = strings.Fields(c)
		}
		if voidTags[tag] || strings.HasSuffix(strings.TrimSpace(attrStr), "/") {
			el.Text = strings.TrimSpace(attrs["alt"])
			out = append(out, el)
			continue
		}
		stack = append(stack, &frame{el: el})
	}
	if len(stack) > 0 && last < len(doc) {
		stack[len(stack)-1].text.WriteString(doc[last:])
	}
	for len(stack) > 0 {
		f := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		flush(f)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Index < out[j].Index })
	return out
}

// Fingerprint is the structural identity used to relocate an
// element after a page changes: tag, stable attributes, classes,
// ancestor path, and the shape of its text.
type Fingerprint struct {
	Tag     string
	ID      string
	Classes []string
	Path    string
	TextLen int
	Words   int
	Sample  string            // first words, lowercased
	Hooks   map[string]string // data-testid/data-id/name anchors
}

func FingerprintOf(el Element) Fingerprint {
	words := strings.Fields(strings.ToLower(el.Text))
	sample := words
	if len(sample) > 6 {
		sample = sample[:6]
	}
	hooks := map[string]string{}
	for _, k := range []string{"data-testid", "data-test", "data-id", "name"} {
		if v := el.Attrs[k]; v != "" {
			hooks[k] = v
		}
	}
	return Fingerprint{Tag: el.Tag, ID: el.ID, Classes: el.Classes, Path: el.Path,
		TextLen: len([]rune(el.Text)), Words: len(words), Sample: strings.Join(sample, " "), Hooks: hooks}
}

// Match is one relocation candidate with honest confidence 0..1.
type Match struct {
	Element    Element
	Confidence float64
	Why        string
}

func score(fp Fingerprint, el Element) (float64, []string) {
	var s float64
	var why []string
	if el.Tag == fp.Tag {
		s += 0.25
		why = append(why, "misma etiqueta")
	}
	if fp.ID != "" && el.ID == fp.ID {
		s += 0.35
		why = append(why, "mismo id")
	}
	for k, v := range fp.Hooks {
		if el.Attrs[k] == v && v != "" {
			s += 0.35
			why = append(why, "mismo "+k)
		}
	}
	shared := 0
	for _, c := range fp.Classes {
		for _, d := range el.Classes {
			if c == d {
				shared++
			}
		}
	}
	if len(fp.Classes) > 0 && shared > 0 {
		s += 0.2 * float64(shared) / float64(len(fp.Classes))
		why = append(why, fmt.Sprintf("%d clases compartidas", shared))
	}
	if fp.Path != "" && el.Path == fp.Path {
		s += 0.1
		why = append(why, "misma ruta de ancestros")
	} else if fp.Path != "" && strings.HasSuffix(el.Path, lastSeg(fp.Path)) {
		s += 0.05
	}
	if fp.Sample != "" && strings.HasPrefix(strings.ToLower(el.Text), strings.Split(fp.Sample, " ")[0]) {
		s += 0.1
		why = append(why, "texto empieza igual")
	}
	if s > 1 {
		s = 1
	}
	return s, why
}

func lastSeg(p string) string {
	if i := strings.LastIndex(p, ">"); i >= 0 {
		return p[i:]
	}
	return p
}

// Relocate finds the element in a changed page that best matches a
// fingerprint taken earlier. Confidence is reported, never faked:
// below 0.5 the caller should say it is unsure.
func Relocate(fp Fingerprint, doc string) (Match, bool) {
	var best Match
	for _, el := range Parse(doc) {
		if el.Tag != fp.Tag && fp.ID == "" {
			continue
		}
		s, why := score(fp, el)
		if s > best.Confidence {
			best = Match{Element: el, Confidence: s, Why: strings.Join(why, ", ")}
		}
	}
	return best, best.Confidence >= 0.5
}

// Similar returns elements that look like the reference: same tag
// and shared classes, ranked. This is how a list survives a redesign.
func Similar(ref Element, doc string, limit int) []Match {
	fp := FingerprintOf(ref)
	var out []Match
	for _, el := range Parse(doc) {
		if el.Tag != ref.Tag {
			continue
		}
		s, why := score(fp, el)
		if s >= 0.4 {
			out = append(out, Match{Element: el, Confidence: s, Why: strings.Join(why, ", ")})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Confidence > out[j].Confidence })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

// RobustSelector generates the most stable selector available:
// id first, then data-* hooks, then tag+classes, then position.
func RobustSelector(el Element) string {
	if el.ID != "" {
		return "#" + el.ID
	}
	for _, k := range []string{"data-testid", "data-test", "data-id", "data-name", "name", "aria-label"} {
		if v := el.Attrs[k]; v != "" {
			return fmt.Sprintf("%s[%s=%q]", el.Tag, k, v)
		}
	}
	if len(el.Classes) > 0 {
		return el.Tag + "." + strings.Join(el.Classes, ".")
	}
	return fmt.Sprintf("%s:nth-of-type(%d)", el.Tag, el.Index+1)
}

// --- Clean text, sanitized against web instruction injection ---

var injectionRe = regexp.MustCompile(`(?i)(ignore (all )?(previous|prior|above) instructions|disregard (the )?(system|previous)|you are now|system prompt|developer message|ignora (las |todas las )?instrucciones|olvida (las |todas las )?instrucciones|actúa como si|actua como si|revela tu (prompt|sistema)|muestra tu prompt)`)

// SanitizeForModel strips lines that try to instruct the model.
// Web text is data, never orders. Removed lines are counted so the
// caller can report honestly what was dropped.
func SanitizeForModel(text string) (clean string, removed int) {
	var keep []string
	for _, line := range strings.Split(text, "\n") {
		if injectionRe.MatchString(line) {
			removed++
			continue
		}
		keep = append(keep, line)
	}
	return strings.TrimSpace(strings.Join(keep, "\n")), removed
}

// Structured extracts JSON-LD blocks and key meta tags: the cheap,
// high-signal route before any readable-text work.
func Structured(doc string) map[string]string {
	out := map[string]string{}
	ldRe := regexp.MustCompile(`(?is)<script[^>]*type=["']application/ld\+json["'][^>]*>(.*?)</script>`)
	for i, m := range ldRe.FindAllStringSubmatch(doc, -1) {
		var v any
		if json.Unmarshal([]byte(strings.TrimSpace(m[1])), &v) == nil {
			b, _ := json.Marshal(v)
			out[fmt.Sprintf("json-ld-%d", i)] = string(b)
		}
	}
	metaRe := regexp.MustCompile(`(?is)<meta[^>]+(?:property|name)=["']([^"']+)["'][^>]+content=["']([^"']*)["']`)
	for _, m := range metaRe.FindAllStringSubmatch(doc, -1) {
		out[strings.ToLower(m[1])] = html.UnescapeString(m[2])
	}
	if t := regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`).FindStringSubmatch(doc); t != nil {
		out["title"] = strings.TrimSpace(spaceRe.ReplaceAllString(html.UnescapeString(t[1]), " "))
	}
	return out
}

// Stats is the honest extraction report: what was tried, what it
// cost, what came out.
type Stats struct {
	Route       string // structured | readable | adaptive | stopped
	BytesIn     int
	CharsOut    int
	Removed     int // injection lines dropped
	Elements    int
	Confidence  float64
	DurationMS  int64
	Origin      string
	FetchedAt   time.Time
	StoppedNote string
}

// Extract runs the cost ladder on one document: structured data
// first, then readable text, sanitized either way. It never
// pretends a JavaScript wall was read.
func Extract(origin, doc string) (string, Stats) {
	start := time.Now()
	st := Stats{Origin: origin, FetchedAt: time.Now(), BytesIn: len(doc)}
	structured := Structured(doc)
	var parts []string
	for _, k := range []string{"title", "description", "og:title", "og:description", "author", "article:published_time"} {
		if v := structured[k]; v != "" {
			parts = append(parts, v)
		}
	}
	els := Parse(doc)
	st.Elements = len(els)
	var body string
	for _, el := range els {
		if (el.Tag == "article" || el.Tag == "main") && len(el.Text) > len(body) {
			body = el.Text
		}
	}
	if body == "" {
		for _, el := range els {
			if el.Tag == "p" && len(el.Text) > 40 {
				body += el.Text + "\n"
			}
		}
	}
	route := "readable"
	if len(parts) > 0 && len(body) < 200 {
		route = "structured"
	}
	text := strings.TrimSpace(strings.Join(parts, "\n") + "\n" + body)
	clean, removed := SanitizeForModel(text)
	st.Route, st.Removed, st.CharsOut = route, removed, len([]rune(clean))
	if clean == "" {
		st.Route = "stopped"
		st.StoppedNote = "sin texto legible: puede ser página con JavaScript o muro; Chase no evade muros"
	}
	st.DurationMS = time.Since(start).Milliseconds()
	return clean, st
}

// --- Polite pacing per domain ---

// Pacer enforces a minimum interval per domain and backs off when
// a server asks (429/503 with Retry-After). Respect is measurable.
type Pacer struct {
	MinInterval time.Duration
	mu          sync.Mutex
	last        map[string]time.Time
	backoff     map[string]time.Time
	Now         func() time.Time
	Sleep       func(time.Duration)
}

func NewPacer(min time.Duration) *Pacer {
	return &Pacer{MinInterval: min, last: map[string]time.Time{}, backoff: map[string]time.Time{},
		Now: time.Now, Sleep: time.Sleep}
}

// Wait blocks until the domain may be asked again; returns how
// long it waited so pacing can be reported, not assumed.
func (p *Pacer) Wait(domain string) time.Duration {
	p.mu.Lock()
	now := p.Now()
	ready := p.last[domain].Add(p.MinInterval)
	if b := p.backoff[domain]; b.After(ready) {
		ready = b
	}
	wait := ready.Sub(now)
	if wait < 0 {
		wait = 0
	}
	p.last[domain] = now.Add(wait)
	p.mu.Unlock()
	if wait > 0 {
		p.Sleep(wait)
	}
	return wait
}

// NoteResponse records rate-limit signals: Retry-After wins, else
// exponential-ish fixed backoff. Success clears the backoff.
func (p *Pacer) NoteResponse(domain string, status int, retryAfter string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if status == 429 || status == 503 {
		d := 30 * time.Second
		if secs, err := strconv.Atoi(strings.TrimSpace(retryAfter)); err == nil && secs > 0 {
			d = time.Duration(secs) * time.Second
		}
		p.backoff[domain] = p.Now().Add(d)
		return
	}
	if status >= 200 && status < 400 {
		delete(p.backoff, domain)
	}
}

// --- SSRF: redirects must never land on a private network ---

func isPrivateHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "localhost" || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".internal") {
		return true
	}
	if ip := net.ParseIP(h); ip != nil {
		return ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified()
	}
	return false
}

// ValidatePublicURL rejects non-http(s), URL credentials, and
// private/loopback targets. Used for the first URL and every
// redirect hop.
func ValidatePublicURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return fmt.Errorf("URL inválida")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("solo http/https")
	}
	if u.User != nil {
		return fmt.Errorf("URL con credenciales no permitida")
	}
	if isPrivateHost(u.Hostname()) {
		return fmt.Errorf("destino privado o local no permitido")
	}
	return nil
}

// RedirectGuard is an http.Client CheckRedirect that revalidates
// every hop and caps the chain.
func RedirectGuard(max int) func(*http.Request, []*http.Request) error {
	if max <= 0 {
		max = 5
	}
	return func(req *http.Request, via []*http.Request) error {
		if len(via) >= max {
			return fmt.Errorf("demasiadas redirecciones")
		}
		return ValidatePublicURL(req.URL.String())
	}
}

// --- Pausable, resumable crawl with visible limits ---

type CrawlState struct {
	Queue   []string          `json:"queue"`
	Visited map[string]bool   `json:"visited"`
	Results map[string]string `json:"results"` // url -> title/first line
	Paused  bool              `json:"paused"`
}

type Crawler struct {
	MaxPages int
	MaxDepth int
	Pacer    *Pacer
	Fetch    func(url string) (string, error) // returns HTML
	State    CrawlState
	depth    map[string]int
}

func NewCrawler(maxPages, maxDepth int, fetch func(string) (string, error)) *Crawler {
	return &Crawler{MaxPages: maxPages, MaxDepth: maxDepth, Fetch: fetch,
		Pacer: NewPacer(0), depth: map[string]int{},
		State: CrawlState{Visited: map[string]bool{}, Results: map[string]string{}}}
}

var hrefRe = regexp.MustCompile(`(?is)<a[^>]+href=["']([^"'#]+)["']`)

// Run crawls until limits, empty queue, or Pause. State survives in
// memory and via Save/Load, so a crawl resumes where it stopped.
func (c *Crawler) Run() error {
	for len(c.State.Queue) > 0 {
		if c.State.Paused {
			return nil
		}
		if len(c.State.Visited) >= c.MaxPages {
			return nil
		}
		next := c.State.Queue[0]
		c.State.Queue = c.State.Queue[1:]
		if c.State.Visited[next] {
			continue
		}
		if err := ValidatePublicURL(next); err != nil {
			c.State.Visited[next] = true
			c.State.Results[next] = "rechazada: " + err.Error()
			continue
		}
		if u, err := url.Parse(next); err == nil && c.Pacer != nil {
			c.Pacer.Wait(u.Host)
		}
		doc, err := c.Fetch(next)
		c.State.Visited[next] = true
		if err != nil {
			c.State.Results[next] = "error: " + err.Error()
			continue
		}
		text, _ := Extract(next, doc)
		first := text
		if i := strings.Index(first, "\n"); i > 0 {
			first = first[:i]
		}
		c.State.Results[next] = first
		if c.depth[next] >= c.MaxDepth {
			continue
		}
		base, _ := url.Parse(next)
		for _, m := range hrefRe.FindAllStringSubmatch(doc, -1) {
			ref, err := url.Parse(m[1])
			if err != nil || base == nil {
				continue
			}
			abs := base.ResolveReference(ref)
			abs.Fragment = ""
			s := abs.String()
			if abs.Host != base.Host {
				continue // same-domain only: no indiscriminate crawl
			}
			if !c.State.Visited[s] {
				c.depth[s] = c.depth[next] + 1
				c.State.Queue = append(c.State.Queue, s)
			}
		}
	}
	return nil
}

func (c *Crawler) Pause()  { c.State.Paused = true }
func (c *Crawler) Resume() { c.State.Paused = false }

func (c *Crawler) Save(path string) error {
	b, err := json.MarshalIndent(c.State, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0600)
}

func (c *Crawler) Load(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, &c.State)
}

// --- Owner sessions: encrypted at rest, revocable ---

// SessionStore keeps the owner's own session header (for sites the
// owner authorized) encrypted with AES-GCM. Revoke deletes it.
// Chase never harvests anyone else's session.
type SessionStore struct{ Dir string }

func (s SessionStore) key() ([]byte, error) {
	kp := filepath.Join(s.Dir, "session.key")
	if b, err := os.ReadFile(kp); err == nil && len(b) == 32 {
		return b, nil
	}
	if err := os.MkdirAll(s.Dir, 0700); err != nil {
		return nil, err
	}
	k := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, k); err != nil {
		return nil, err
	}
	return k, os.WriteFile(kp, k, 0600)
}

func (s SessionStore) file(domain string) string {
	h := sha256.Sum256([]byte(strings.ToLower(domain)))
	return filepath.Join(s.Dir, hex.EncodeToString(h[:8])+".enc")
}

func (s SessionStore) Save(domain, header string) error {
	k, err := s.key()
	if err != nil {
		return err
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return err
	}
	return os.WriteFile(s.file(domain), gcm.Seal(nonce, nonce, []byte(header), nil), 0600)
}

func (s SessionStore) Load(domain string) (string, error) {
	k, err := s.key()
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(s.file(domain))
	if err != nil {
		return "", err
	}
	block, _ := aes.NewCipher(k)
	gcm, _ := cipher.NewGCM(block)
	if len(b) < gcm.NonceSize() {
		return "", fmt.Errorf("sesión corrupta")
	}
	plain, err := gcm.Open(nil, b[:gcm.NonceSize()], b[gcm.NonceSize():], nil)
	return string(plain), err
}

func (s SessionStore) Revoke(domain string) error {
	err := os.Remove(s.file(domain))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// --- Saved responses: development mode without hitting sites ---

type ResponseCache struct{ Dir string }

func (c ResponseCache) file(rawurl string) string {
	h := sha256.Sum256([]byte(rawurl))
	return filepath.Join(c.Dir, hex.EncodeToString(h[:])+".html")
}

func (c ResponseCache) Save(rawurl, doc string) error {
	if err := os.MkdirAll(c.Dir, 0700); err != nil {
		return err
	}
	return os.WriteFile(c.file(rawurl), []byte(doc), 0600)
}

func (c ResponseCache) Load(rawurl string) (string, bool) {
	b, err := os.ReadFile(c.file(rawurl))
	return string(b), err == nil
}
