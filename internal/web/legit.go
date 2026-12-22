package web

// Lectura web legítima (auditoría aprobada por Lucas,
// 2026-12-19, tras descartar el disfraz antibot de un tuit):
// Chase lee la web de forma coherente, cortés y por rutas
// oficiales, y cuando un sitio dice que no, lo dice en claro.
//
// Lo que este archivo agrega, todo honesto:
//   - Presentación coherente: un solo User-Agent con la versión
//     real de Chase y un solo Accept-Language es-CO en todas las
//     peticiones permitidas (antes convivían 0.5 y 0.6).
//   - Caché acotada con vencimiento: la misma página no se golpea
//     dos veces en pocos minutos; ahorra red, tiempo y tokens de
//     síntesis repetida.
//   - Cortesía por dominio también en lecturas sueltas: máximo
//     una petición en vuelo por host y una pausa mínima entre
//     inicios contra el mismo sitio (FetchMany ya lo hacía).
//   - Retroceso con espera ante límites: 429/503 se reintentan
//     una sola vez honrando Retry-After con tope; un fallo de red
//     transitorio (EOF, TLS) se reintenta una vez. Nunca en bucle.
//   - Rutas oficiales cuando la página bloquea: API pública de
//     Wikipedia, GitHub, Zenodo o Crossref según el enlace.
//   - Error honesto si no hay ruta legítima: se declara el
//     bloqueo y se ofrece abrir el enlace al usuario. Jamás se
//     rota identidad ni huella, jamás se evade una verificación.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/buildinfo"
)

// userAgent es la presentación única y honesta de Chase.
func userAgent() string {
	return "Chase/" + buildinfo.Version + " (+https://github.com/iglm/chase)"
}

// userAgentCompatible es la variante para buscadores HTML que
// exigen el prefijo Mozilla para servir la página pública; sigue
// declarando Chase y su versión, sin disfraz de navegador ajeno.
func userAgentCompatible() string {
	return "Mozilla/5.0 (compatible; " + userAgent() + ")"
}

const acceptLanguage = "es-CO,es;q=0.9,en;q=0.8"

// --- Caché acotada ------------------------------------------------

type pageCacheEntry struct {
	page Page
	exp  time.Time
}

func (c *Client) cacheTTL() time.Duration {
	if c.CacheTTL < 0 {
		return 0
	}
	if c.CacheTTL == 0 {
		return 10 * time.Minute
	}
	return c.CacheTTL
}

// cacheKey canonicaliza lo mínimo para no golpear dos veces la
// misma página por un parámetro de rastreo o un fragmento.
func cacheKey(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return raw
	}
	u.Fragment = ""
	q := u.Query()
	for k := range q {
		lk := strings.ToLower(k)
		if strings.HasPrefix(lk, "utm_") || lk == "fbclid" || lk == "gclid" {
			q.Del(k)
		}
	}
	u.RawQuery = q.Encode()
	return u.String()
}

func (c *Client) cacheGet(raw string) (Page, bool) {
	if c.cacheTTL() == 0 {
		return Page{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.cache[cacheKey(raw)]
	if !ok || time.Now().After(e.exp) {
		return Page{}, false
	}
	p := e.page
	p.FromCache = true
	return p, true
}

func (c *Client) cachePut(raw string, p Page) {
	ttl := c.cacheTTL()
	if ttl == 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cache == nil {
		c.cache = map[string]pageCacheEntry{}
	}
	// Tope duro: la caché nace con límite y vencimiento, nunca
	// acumula sin fin en un celular humilde.
	if len(c.cache) >= 64 {
		now := time.Now()
		for k, e := range c.cache {
			if now.After(e.exp) {
				delete(c.cache, k)
			}
		}
		if len(c.cache) >= 64 {
			for k := range c.cache { // sale una cualquiera
				delete(c.cache, k)
				break
			}
		}
	}
	p.FromCache = false
	c.cache[cacheKey(raw)] = pageCacheEntry{page: p, exp: time.Now().Add(ttl)}
}

// --- Cortesía por dominio -----------------------------------------

type hostGate struct {
	sem  chan struct{}
	last time.Time
	refs int // en vuelo + esperando; 0 = podable
}

// acquireHost espera el turno del dominio: una petición en vuelo
// por host y pausa mínima entre inicios. Devuelve la función de
// liberación. Respeta la cancelación del contexto.
func (c *Client) acquireHost(ctx context.Context, raw string) (func(), error) {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return func() {}, nil
	}
	host := strings.ToLower(u.Host)
	c.mu.Lock()
	if c.gates == nil {
		c.gates = map[string]*hostGate{}
	}
	// Poda (P1): las compuertas por host crecían sin cota en un
	// residente que lee sitios variados. Al pasar de 256 se
	// borran las libres cuya pausa ya venció.
	if len(c.gates) > 256 {
		now := time.Now()
		for h, og := range c.gates {
			if og.refs == 0 && now.After(og.last.Add(c.hostPause())) {
				delete(c.gates, h)
			}
		}
	}
	g, ok := c.gates[host]
	if !ok {
		g = &hostGate{sem: make(chan struct{}, 1)}
		c.gates[host] = g
	}
	g.refs++
	c.mu.Unlock()
	releaseRef := func() {
		c.mu.Lock()
		g.refs--
		c.mu.Unlock()
	}

	select {
	case g.sem <- struct{}{}:
	case <-ctx.Done():
		releaseRef()
		return nil, ctx.Err()
	}
	// Pausa cortés entre inicios contra el mismo sitio.
	c.mu.Lock()
	wait := time.Until(g.last.Add(c.hostPause()))
	g.last = time.Now().Add(maxDuration(wait, 0))
	c.mu.Unlock()
	if wait > 0 {
		t := time.NewTimer(wait)
		select {
		case <-t.C:
		case <-ctx.Done():
			t.Stop()
			<-g.sem
			releaseRef()
			return nil, ctx.Err()
		}
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			<-g.sem
			releaseRef()
		})
	}, nil
}

func (c *Client) hostPause() time.Duration {
	if c.HostPause < 0 {
		return 0
	}
	if c.HostPause == 0 {
		return 350 * time.Millisecond
	}
	return c.HostPause
}

func maxDuration(a, b time.Duration) time.Duration {
	if a > b {
		return a
	}
	return b
}

// --- Retroceso ante límites ---------------------------------------

// transientFetchError dice si vale UN reintento cortés: límite
// del sitio (429/503) o corte de red transitorio. Un 403/404 no
// se reintenta: el sitio ya dijo que no o que no existe.
func transientFetchError(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	for _, mark := range []string{
		"HTTP 429", "HTTP 502", "HTTP 503", "HTTP 504",
		"unexpected EOF", "TLS handshake timeout",
		"connection reset", "server closed idle connection",
	} {
		if strings.Contains(s, mark) {
			return true
		}
	}
	return false
}

func blockedError(raw string, err error) error {
	s := err.Error()
	if strings.Contains(s, "HTTP 401") || strings.Contains(s, "HTTP 403") ||
		strings.Contains(s, "HTTP 429") {
		return fmt.Errorf("el sitio bloqueó la lectura automática (%s) y no lo fuerzo con disfraz ni evadiendo su verificación; ábrelo tú aquí: %s", s, raw)
	}
	return err
}

// retryAfter lee Retry-After en segundos con tope de 3 s: si el
// sitio pide más calma que eso, se respeta no reintentando ya.
func retryAfter(resp *http.Response) (time.Duration, bool) {
	v := strings.TrimSpace(resp.Header.Get("Retry-After"))
	if v == "" {
		return 800 * time.Millisecond, true
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0, false
	}
	if n > 3 {
		return 0, false
	}
	return time.Duration(n) * time.Second, true
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// --- Rutas oficiales ----------------------------------------------

// officialRoute devuelve la API pública oficial equivalente a un
// enlace conocido, o "" si no hay ruta oficial mapeada. Solo
// hosts fijos y públicos; nada de adivinar rutas de terceros.
func officialRoute(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	switch {
	case strings.HasSuffix(host, ".wikipedia.org") && len(parts) >= 2 && parts[0] == "wiki":
		title := strings.Join(parts[1:], "/")
		return "https://" + host + "/api/rest_v1/page/summary/" + title
	case host == "github.com" && len(parts) == 2:
		return "https://api.github.com/repos/" + parts[0] + "/" + parts[1]
	case host == "zenodo.org" && len(parts) == 2 && (parts[0] == "records" || parts[0] == "record"):
		return "https://zenodo.org/api/records/" + parts[1]
	case host == "doi.org" && len(parts) >= 2:
		return "https://api.crossref.org/works/" + strings.Join(parts, "/")
	}
	return ""
}

// fetchOfficial lee la ruta oficial y la reduce a Page citable.
func (c *Client) fetchOfficial(ctx context.Context, raw, api string) (Page, error) {
	if c.OfficialBase != "" { // pruebas: mismo camino, otro host
		if u, err := url.Parse(api); err == nil {
			api = strings.TrimRight(c.OfficialBase, "/") + u.Path
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, api, nil)
	if err != nil {
		return Page{}, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent())
	req.Header.Set("Accept-Language", acceptLanguage)
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return Page{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return Page{}, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var body map[string]any
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body); err != nil {
		return Page{}, err
	}
	get := func(keys ...string) string {
		for _, k := range keys {
			if v, ok := body[k].(string); ok && strings.TrimSpace(v) != "" {
				return strings.TrimSpace(v)
			}
		}
		return ""
	}
	title := get("title", "full_name", "name")
	desc := get("description", "extract")
	text := get("extract", "description")
	if meta, ok := body["metadata"].(map[string]any); ok { // Zenodo
		if t, ok := meta["title"].(string); ok && title == "" {
			title = t
		}
		if d, ok := meta["description"].(string); ok && desc == "" {
			desc = stripTags(d)
			text = desc
		}
	}
	if msg, ok := body["message"].(map[string]any); ok { // Crossref
		if ts, ok := msg["title"].([]any); ok && len(ts) > 0 && title == "" {
			title, _ = ts[0].(string)
		}
		if a, ok := msg["abstract"].(string); ok && text == "" {
			text = stripTags(a)
			desc = text
		}
	}
	if title == "" && text == "" {
		return Page{}, fmt.Errorf("la ruta oficial no devolvió contenido citable")
	}
	maxChars := c.MaxChars
	if maxChars <= 0 {
		maxChars = 6000
	}
	if len([]rune(text)) > maxChars {
		text = string([]rune(text)[:maxChars]) + "\n…[recortado por presupuesto]"
	}
	return Page{
		URL: raw, Title: title, Text: text, Via: "api-oficial",
		Description: desc,
		Warning:     "leído por la API pública oficial del sitio, no forzando su página",
	}, nil
}
