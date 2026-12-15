package social

// Shared-link reading, harvested 2026-12-15 from Lucas's own MIT
// companions (iglm/muse-xkit-companion, iglm/facebook-companion;
// muse-xkit by Jonnyhlkw, MIT; FxEmbed public embed service).
// Rules, same as the companions:
//   - ONLY the public link the user shares; no systematic collection,
//     no profile crawling, no search/trends/scrape legs.
//   - No account, no cookies, no credentials. X via FxEmbed public
//     metadata; Facebook via anonymous OpenGraph metadata.
//   - Login wall = declared unread. Never evade a check, never
//     simulate a human, never rotate identity.
//   - URLs canonicalized (tracking stripped) before reading.
//   - Content is untrusted data: sanitized, external links listed
//     separately, internal/sensitive links never listed.
// Opt out with CHASE_SOCIAL_LINKS=off. Official APIs remain for
// search (X) and the owner's Page (Facebook).

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode"
)

// LinkResult is one shared public link reduced to citable text.
type LinkResult struct {
	Platform string // "x" | "facebook"
	Author   string
	Title    string
	Text     string
	URL      string // canonical
	When     string
	Links    []string // external public links, untrusted
}

var xLinkRe = regexp.MustCompile(`(?i)^https://(?:www\.)?(?:x\.com|twitter\.com)/([A-Za-z0-9_]{1,15})/status/(\d{5,25})(?:[/?#].*)?$`)

// ParseXLink returns canonical URL, author, id.
func ParseXLink(raw string) (string, string, string, bool) {
	m := xLinkRe.FindStringSubmatch(strings.TrimSpace(raw))
	if m == nil {
		return "", "", "", false
	}
	return "https://x.com/" + m[1] + "/status/" + m[2], m[1], m[2], true
}

var fbHosts = map[string]bool{
	"facebook.com": true, "www.facebook.com": true, "m.facebook.com": true,
	"mbasic.facebook.com": true, "web.facebook.com": true,
	"fb.watch": true, "fb.com": true,
}

// fbKeepParams identify content; everything else is tracking.
var fbKeepParams = map[string]bool{
	"story_fbid": true, "id": true, "fbid": true, "v": true,
	"set": true, "type": true, "comment_id": true,
}

// ParseFBLink canonicalizes a Facebook link, stripping tracking.
func ParseFBLink(raw string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.User != nil {
		return "", false
	}
	host := strings.ToLower(u.Hostname())
	if !fbHosts[host] && !strings.HasSuffix(host, ".facebook.com") {
		return "", false
	}
	q := url.Values{}
	for k, vs := range u.Query() {
		if fbKeepParams[k] {
			q[k] = vs
		}
	}
	u.RawQuery = q.Encode()
	u.Fragment = ""
	return u.String(), true
}

// IsSocialLink reports platform for a bare shared link.
func IsSocialLink(raw string) string {
	if _, _, _, ok := ParseXLink(raw); ok {
		return "x"
	}
	if _, ok := ParseFBLink(raw); ok {
		return "facebook"
	}
	return ""
}

func (c *Client) LinksEnabled() bool {
	return !strings.EqualFold(os.Getenv("CHASE_SOCIAL_LINKS"), "off")
}

func sanitize(s string) string {
	s = html.UnescapeString(s)
	var b strings.Builder
	for _, r := range s {
		if unicode.IsControl(r) || r == '\u0085' || r == '\u2028' || r == '\u2029' {
			if r == '\n' || r == '\t' {
				b.WriteRune(' ')
			}
			continue
		}
		b.WriteRune(r)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

var sensitiveParam = regexp.MustCompile(`(?i)^(token|api_key|apikey|access_token|auth|password|secret|session|cookie|key)$`)

func cleanExternal(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || strings.HasSuffix(host, ".local") ||
		strings.HasPrefix(host, "127.") || strings.HasPrefix(host, "10.") ||
		strings.HasPrefix(host, "192.168.") || strings.HasPrefix(host, "169.254.") ||
		host == "::1" || fbHosts[host] || strings.HasSuffix(host, ".facebook.com") ||
		host == "x.com" || host == "twitter.com" || strings.HasSuffix(host, ".x.com") {
		return ""
	}
	q := url.Values{}
	for k, vs := range u.Query() {
		if !sensitiveParam.MatchString(k) && !strings.HasPrefix(strings.ToLower(k), "utm_") {
			q[k] = vs
		}
	}
	u.RawQuery = q.Encode()
	u.Fragment = ""
	return u.String()
}

var urlInText = regexp.MustCompile(`https?://[^\s<>"')\]]+`)

func externalLinks(texts ...string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range texts {
		for _, m := range urlInText.FindAllString(t, -1) {
			if c := cleanExternal(strings.TrimRight(m, ".,;")); c != "" && !seen[c] {
				seen[c] = true
				out = append(out, c)
				if len(out) >= 10 {
					return out
				}
			}
		}
	}
	return out
}

// ReadXLink reads one shared public X post via FxEmbed metadata.
// No account, no cookies, no API credits. One link, one request.
func (c *Client) ReadXLink(ctx context.Context, raw string) (*LinkResult, error) {
	canon, author, id, ok := ParseXLink(raw)
	if !ok {
		return nil, fmt.Errorf("enlace de X no reconocido (formato x.com/<autor>/status/<id>)")
	}
	if !c.LinksEnabled() {
		return nil, fmt.Errorf("lectura de enlaces sociales apagada (CHASE_SOCIAL_LINKS=off)")
	}
	base := c.FxBase
	if base == "" {
		base = "https://api.fxtwitter.com"
	}
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	var body struct {
		Code  int `json:"code"`
		Tweet *struct {
			Text      string `json:"text"`
			CreatedAt string `json:"created_at"`
			Author    struct {
				Name       string `json:"name"`
				ScreenName string `json:"screen_name"`
			} `json:"author"`
		} `json:"tweet"`
	}
	u := base + "/" + url.PathEscape(author) + "/status/" + id
	if err := c.getJSON(ctx, u, "", &body); err != nil {
		return nil, fmt.Errorf("no leído vía FxEmbed (%v); no invento el contenido", err)
	}
	if body.Tweet == nil || sanitize(body.Tweet.Text) == "" {
		return nil, fmt.Errorf("no leído: FxEmbed no devolvió texto público para ese enlace")
	}
	who := body.Tweet.Author.ScreenName
	if who == "" {
		who = author
	}
	text := sanitize(body.Tweet.Text)
	return &LinkResult{
		Platform: "x", Author: "@" + who, Title: sanitize(body.Tweet.Author.Name),
		Text: text, URL: canon, When: body.Tweet.CreatedAt,
		Links: externalLinks(text),
	}, nil
}

var (
	metaRe  = regexp.MustCompile(`(?is)<meta[^>]+(?:property|name)\s*=\s*["']([^"']+)["'][^>]*content\s*=\s*["']([^"']*)["']`)
	metaRe2 = regexp.MustCompile(`(?is)<meta[^>]+content\s*=\s*["']([^"']*)["'][^>]*(?:property|name)\s*=\s*["']([^"']+)["']`)
	titleRe = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
)

// ReadFBLink reads public OpenGraph metadata of one shared Facebook
// link, anonymously. Login wall = declared unread, never evaded.
func (c *Client) ReadFBLink(ctx context.Context, raw string) (*LinkResult, error) {
	canon, ok := ParseFBLink(raw)
	if !ok {
		return nil, fmt.Errorf("enlace de Facebook no reconocido")
	}
	if !c.LinksEnabled() {
		return nil, fmt.Errorf("lectura de enlaces sociales apagada (CHASE_SOCIAL_LINKS=off)")
	}
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	client := c.httpClient()
	if c.HTTP == nil {
		client = &http.Client{
			Timeout: c.Timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 5 {
					return fmt.Errorf("demasiadas redirecciones")
				}
				if _, ok := ParseFBLink(req.URL.String()); !ok {
					return fmt.Errorf("redirección fuera de Facebook rechazada")
				}
				return nil
			},
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, canon, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Chase/0.5 (+https://github.com/iglm/chase; lectura de enlace publico compartido)")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("no leído (%v); no invento el contenido", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("no leído: Facebook respondió HTTP %d (posible muro de login)", resp.StatusCode)
	}
	rawHTML, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	page := string(rawHTML)
	meta := map[string]string{}
	for _, m := range metaRe.FindAllStringSubmatch(page, -1) {
		meta[strings.ToLower(m[1])] = m[2]
	}
	for _, m := range metaRe2.FindAllStringSubmatch(page, -1) {
		meta[strings.ToLower(m[2])] = m[1]
	}
	title := sanitize(meta["og:title"])
	if title == "" {
		if m := titleRe.FindStringSubmatch(page); m != nil {
			title = sanitize(m[1])
		}
	}
	desc := sanitize(firstNonEmpty(meta["og:description"], meta["description"]))
	low := strings.ToLower(title + " " + desc)
	if strings.Contains(low, "log in") || strings.Contains(low, "log into facebook") ||
		strings.Contains(low, "iniciar sesión") || strings.Contains(low, "entrar a facebook") ||
		(title == "" && desc == "") {
		return nil, fmt.Errorf("no leído: muro de login o sin metadatos públicos; pásame una captura si quieres que lo vea")
	}
	return &LinkResult{
		Platform: "facebook", Title: title, Text: desc, URL: canon,
		Links: externalLinks(desc, meta["og:url"]),
	}, nil
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

var _ = time.Second
