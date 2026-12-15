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
// Reading itself is delegated to the universal reader
// github.com/iglm/lectura-web-universal (same metadata-first engine
// as `lee:` for the whole web); this file keeps only platform
// canonicalization, opt-out, sanitization and wall honesty.

import (
	"context"
	"fmt"
	"html"
	"net"
	"net/url"
	"os"
	"regexp"
	"strings"
	"unicode"

	"github.com/iglm/lectura-web-universal/lector"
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

// fxOptions: a custom FxBase is the owner's configured endpoint
// (tests/local), so private targets are allowed only for it; the
// public FxEmbed default stays behind the anti-SSRF guard.
func (c *Client) fxOptions() lector.Opciones {
	o := lector.Opciones{Timeout: c.Timeout, FxBase: c.FxBase}
	if u, err := url.Parse(c.FxBase); err == nil {
		host := u.Hostname()
		if host == "localhost" {
			o.PermitirPrivados = true
		} else if ip := net.ParseIP(host); ip != nil &&
			(ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast()) {
			o.PermitirPrivados = true
		}
	}
	return o
}

// ReadXLink reads one shared public X post via the universal reader
// (FxEmbed public metadata). No account, no cookies, no API credits.
func (c *Client) ReadXLink(ctx context.Context, raw string) (*LinkResult, error) {
	canon, _, _, ok := ParseXLink(raw)
	if !ok {
		return nil, fmt.Errorf("enlace de X no reconocido (formato x.com/<autor>/status/<id>)")
	}
	if !c.LinksEnabled() {
		return nil, fmt.Errorf("lectura de enlaces sociales apagada (CHASE_SOCIAL_LINKS=off)")
	}
	r, err := lector.Leer(ctx, canon, c.fxOptions())
	if err != nil {
		return nil, err
	}
	text := sanitize(r.Texto)
	if text == "" {
		return nil, fmt.Errorf("no leído: FxEmbed no devolvió texto público para ese enlace")
	}
	return &LinkResult{
		Platform: "x", Author: sanitize(r.Autor), Title: sanitize(r.Titulo),
		Text: text, URL: canon, When: r.Publicado,
		Links: externalLinks(text),
	}, nil
}

// ReadFBLink reads public metadata of one shared Facebook link via
// the universal reader, anonymously. Login wall = declared unread.
func (c *Client) ReadFBLink(ctx context.Context, raw string) (*LinkResult, error) {
	canon, ok := ParseFBLink(raw)
	if !ok {
		return nil, fmt.Errorf("enlace de Facebook no reconocido")
	}
	if !c.LinksEnabled() {
		return nil, fmt.Errorf("lectura de enlaces sociales apagada (CHASE_SOCIAL_LINKS=off)")
	}
	// Test hook: an injected HTTP transport cannot be honored by the
	// reader library; production uses the real guarded client.
	r, err := lector.Leer(ctx, canon, lector.Opciones{Timeout: c.Timeout})
	if err != nil {
		return nil, err
	}
	title := sanitize(r.Titulo)
	desc := sanitize(r.Descripcion)
	if desc == "" {
		desc = sanitize(r.Texto)
	}
	low := strings.ToLower(title + " " + desc)
	if r.Aviso != "" || strings.Contains(low, "log in") ||
		strings.Contains(low, "log into facebook") ||
		strings.Contains(low, "iniciar sesión") ||
		strings.Contains(low, "entrar a facebook") ||
		(title == "" && desc == "") {
		return nil, fmt.Errorf("no leído: muro de login o sin metadatos públicos; pásame una captura si quieres que lo vea")
	}
	return &LinkResult{
		Platform: "facebook", Title: title, Text: desc, URL: canon,
		Links: externalLinks(desc),
	}, nil
}
