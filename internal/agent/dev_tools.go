package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/fastfind"
)

func safeToolDir(raw string) (string, error) {
	d := strings.TrimSpace(raw)
	if d == "" {
		return ".", nil
	}
	if !filepath.IsAbs(d) {
		clean := filepath.Clean(d)
		if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			return "", fmt.Errorf("PERMISSION_DENIED: ruta no puede salir con ..")
		}
		return clean, nil
	}
	return filepath.Clean(d), nil
}

// buscarCodigoTool runs fastfind.SearchText (parallel ripgrep-style Go search).
// Input: plain text pattern OR JSON {"root":".","pattern":"...","regex":false}.
func (a *Agent) buscarCodigoTool(val string) (string, string) {
	raw := strings.TrimSpace(val)
	if raw == "" {
		return "", "INVALID_ARGS: falta el patrón de búsqueda"
	}
	root := "."
	pattern := raw
	isRegex := false
	if strings.HasPrefix(raw, "{") {
		var req struct {
			Root    string `json:"root"`
			Pattern string `json:"pattern"`
			Regex   bool   `json:"regex"`
		}
		if err := json.Unmarshal([]byte(raw), &req); err != nil {
			return "", "INVALID_ARGS: JSON inválido para buscar_codigo"
		}
		var err error
		if root, err = safeToolDir(req.Root); err != nil {
			return "", err.Error()
		}
		pattern = strings.TrimSpace(req.Pattern)
		isRegex = req.Regex
	}
	if pattern == "" {
		return "", "INVALID_ARGS: pattern vacío"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	res, err := fastfind.SearchText(ctx, root, fastfind.TextQuery{
		Pattern:    pattern,
		Regex:      isRegex,
		MaxMatches: 40,
		Context:    1,
	})
	if err != nil {
		return "", "ERROR: buscar_codigo: " + err.Error()
	}
	if len(res.Matches) == 0 {
		return fmt.Sprintf("Sin coincidencias para %q (%d archivos revisados).", pattern, res.FilesSearched), ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Coincidencias: %d en %d archivos (%v):\n", len(res.Matches), res.FilesMatched, res.Elapsed.Round(time.Millisecond))
	for _, m := range res.Matches {
		fmt.Fprintf(&b, "- %s:%d: %s\n", m.Rel, m.Line, m.Text)
	}
	if res.Truncated {
		b.WriteString("… (salida truncada)\n")
	}
	return b.String(), ""
}

// buscarSimboloGoTool runs fastfind.SearchGo (AST-based Go symbol/call search).
func (a *Agent) buscarSimboloGoTool(val string) (string, string) {
	raw := strings.TrimSpace(val)
	root := "."
	name := raw
	if strings.HasPrefix(raw, "{") {
		var req struct {
			Root string `json:"root"`
			Name string `json:"name"`
		}
		if err := json.Unmarshal([]byte(raw), &req); err != nil {
			return "", "INVALID_ARGS: JSON inválido para buscar_simbolo_go"
		}
		var err error
		if root, err = safeToolDir(req.Root); err != nil {
			return "", err.Error()
		}
		name = strings.TrimSpace(req.Name)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	res, err := fastfind.SearchGo(ctx, root, name, fastfind.Options{})
	if err != nil {
		return "", "ERROR: buscar_simbolo_go: " + err.Error()
	}
	if len(res.Hits) == 0 {
		return fmt.Sprintf("Sin hallazgos AST para %q (%d archivos Go).", name, res.Files), ""
	}
	var b strings.Builder
	limit := len(res.Hits)
	if limit > 40 {
		limit = 40
	}
	fmt.Fprintf(&b, "Hallazgos AST: %d (mostrando %d):\n", len(res.Hits), limit)
	for _, h := range res.Hits[:limit] {
		fmt.Fprintf(&b, "- %s:%d [%s] %s — %s\n", h.Rel, h.Line, h.Kind, h.Name, h.Text)
	}
	return b.String(), ""
}

// planearRenombreGoTool dry-runs fastfind.PlanRenameGo (read-only).
func (a *Agent) planearRenombreGoTool(val string) (string, string) {
	var req struct {
		Root string `json:"root"`
		Old  string `json:"old"`
		New  string `json:"new"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(val)), &req); err != nil {
		return "", `INVALID_ARGS: pasa JSON {"root":".","old":"Viejo","new":"Nuevo"}`
	}
	root, err := safeToolDir(req.Root)
	if err != nil {
		return "", err.Error()
	}
	if req.Old == "" || req.New == "" {
		return "", "INVALID_ARGS: old y new son obligatorios"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	plan, err := fastfind.PlanRenameGo(ctx, root, req.Old, req.New, fastfind.Options{})
	if err != nil {
		return "", "ERROR: planear_renombre_go: " + err.Error()
	}
	b, _ := json.MarshalIndent(plan, "", "  ")
	return string(b) + "\n(Plan solo lectura: no modifica archivos.)", ""
}

// inspeccionarGitTool runs read-only git inspection (status, diff, log, blame)
// with no shell, sanitized env, GIT_PAGER=cat, and capped output.
func (a *Agent) inspeccionarGitTool(val string) (string, string) {
	q := strings.ToLower(strings.TrimSpace(val))
	var args []string
	switch {
	case q == "" || q == "status":
		args = []string{"status", "--short", "--branch"}
	case q == "diff":
		args = []string{"diff", "--stat"}
	case strings.HasPrefix(q, "diff "):
		target := strings.TrimSpace(val[5:])
		if strings.Contains(target, "..") || strings.HasPrefix(target, "-") {
			return "", "PERMISSION_DENIED: argumento inválido para git diff"
		}
		args = []string{"diff", "--", target}
	case q == "log" || strings.HasPrefix(q, "log "):
		args = []string{"log", "-n", "10", "--oneline"}
	case strings.HasPrefix(q, "blame "):
		target := strings.TrimSpace(val[6:])
		if strings.Contains(target, "..") || strings.HasPrefix(target, "-") {
			return "", "PERMISSION_DENIED: argumento inválido para git blame"
		}
		args = []string{"blame", "-L", "1,40", "--", target}
	default:
		return "", "INVALID_ARGS: usa status | diff [archivo] | log | blame <archivo>"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Env = sanitizedDevEnv()
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if r := []rune(text); len(r) > 5000 {
		text = string(r[:5000]) + "\n… (salida truncada)"
	}
	if err != nil {
		return text, "ERROR: git: " + err.Error()
	}
	if text == "" {
		return "(sin salida)", ""
	}
	return text, ""
}

// verificarCodigoTool runs allowlisted read-only verification checks
// (go vet, go test -run, node --check) ONLY when the owner explicitly
// sets CHASE_DEV_VERIFY_ROOT. Disabled by default (fail-closed).
func (a *Agent) verificarCodigoTool(val string) (string, string) {
	devRoot := strings.TrimSpace(os.Getenv("CHASE_DEV_VERIFY_ROOT"))
	if devRoot == "" {
		return "", "PERMISSION_DENIED: modo desarrollador apagado (define CHASE_DEV_VERIFY_ROOT para habilitar verificar_codigo)"
	}
	absRoot, err := filepath.Abs(devRoot)
	if err != nil {
		return "", "ERROR: CHASE_DEV_VERIFY_ROOT inválido"
	}
	fields := strings.Fields(strings.TrimSpace(val))
	if len(fields) == 0 {
		return "", "INVALID_ARGS: usa 'go vet <pkg>' | 'go test <pkg>' | 'node --check <file>'"
	}
	var bin string
	var args []string
	switch {
	case len(fields) >= 2 && fields[0] == "go" && fields[1] == "vet":
		bin = "go"
		args = fields[1:]
	case len(fields) >= 2 && fields[0] == "go" && fields[1] == "test":
		bin = "go"
		args = fields[1:]
	case len(fields) == 3 && fields[0] == "node" && fields[1] == "--check":
		if strings.Contains(fields[2], "..") || filepath.IsAbs(fields[2]) {
			return "", "PERMISSION_DENIED: ruta fuera de CHASE_DEV_VERIFY_ROOT"
		}
		bin = "node"
		args = []string{"--check", fields[2]}
	default:
		return "", "PERMISSION_DENIED: solo se permiten go vet, go test o node --check"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = absRoot
	cmd.Env = sanitizedDevEnv()
	out, runErr := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if r := []rune(text); len(r) > 5000 {
		text = string(r[:5000]) + "\n… (salida truncada)"
	}
	if runErr != nil {
		return text, "ERROR: verificación falló: " + runErr.Error()
	}
	if text == "" {
		text = "✅ verificación limpia"
	}
	return text, ""
}

// buscarMemoriaHibridaTool fuses Store.Search + Store.SearchBM25 via RRF.
func (a *Agent) buscarMemoriaHibridaTool(consulta string) (string, string) {
	if a.Store == nil {
		return "", "NOT_FOUND: memoria no inicializada"
	}
	q := strings.TrimSpace(consulta)
	if q == "" {
		return "", "INVALID_ARGS: falta la consulta"
	}
	hits := a.Store.SearchHybrid(q, 2400, 8)
	if len(hits) == 0 {
		return "Sin coincidencias híbridas en tu memoria para: " + q, ""
	}
	var b strings.Builder
	for _, h := range hits {
		fmt.Fprintf(&b, "- %s (rrf %.4f)\n", h.Path, h.Score)
	}
	return b.String(), ""
}

func sanitizedDevEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		ku := strings.ToUpper(k)
		if strings.Contains(ku, "KEY") || strings.Contains(ku, "TOKEN") ||
			strings.Contains(ku, "SECRET") || strings.Contains(ku, "PASSWORD") ||
			strings.Contains(ku, "CREDENTIAL") || strings.Contains(ku, "AUTH") ||
			strings.Contains(ku, "COOKIE") || strings.Contains(ku, "PRIVATE") {
			continue
		}
		env = append(env, kv)
	}
	return append(env, "GIT_PAGER=cat", "PAGER=cat", "GIT_TERMINAL_PROMPT=0")
}

// urlCacheEntry caches fetched web page text per URL with a short TTL.
type urlCacheEntry struct {
	text    string
	expires time.Time
}

type urlTTLCache struct {
	mu      sync.Mutex
	entries map[string]urlCacheEntry
	ttl     time.Duration
	max     int
}

func newURLTTLCache(ttl time.Duration, max int) *urlTTLCache {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	if max <= 0 {
		max = 64
	}
	return &urlTTLCache{entries: map[string]urlCacheEntry{}, ttl: ttl, max: max}
}

func (c *urlTTLCache) get(u string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[u]
	if !ok || time.Now().After(e.expires) {
		delete(c.entries, u)
		return "", false
	}
	return e.text, true
}

func (c *urlTTLCache) set(u, text string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.entries) >= c.max {
		now := time.Now()
		for k, v := range c.entries {
			if now.After(v.expires) {
				delete(c.entries, k)
			}
		}
		if len(c.entries) >= c.max {
			for k := range c.entries {
				delete(c.entries, k)
				break
			}
		}
	}
	c.entries[u] = urlCacheEntry{text: text, expires: time.Now().Add(c.ttl)}
}

// EvidenceBundle holds parallel-gathered local context for one turn.
type EvidenceBundle struct {
	MemoryHits []string `json:"memory_hits,omitempty"`
	RepoMap    string   `json:"repo_map,omitempty"`
	ElapsedMs  int64    `json:"elapsed_ms"`
}

// GatherEvidenceParallel fans out read-only local lookups concurrently
// under a strict worker cap (maxWorkers <= 4), timeout, and panic recovery.
func (a *Agent) GatherEvidenceParallel(ctx context.Context, msg string, includeRepoMap bool) EvidenceBundle {
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var res EvidenceBundle
	var mu sync.Mutex
	var wg sync.WaitGroup

	if a.Store != nil && strings.TrimSpace(msg) != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { _ = recover() }()
			if ctx.Err() != nil {
				return
			}
			hits := a.Store.SearchHybrid(msg, 1800, 6)
			if len(hits) > 0 {
				paths := make([]string, 0, len(hits))
				for _, h := range hits {
					paths = append(paths, h.Path)
				}
				mu.Lock()
				res.MemoryHits = paths
				mu.Unlock()
			}
		}()
	}
	if includeRepoMap {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { _ = recover() }()
			if ctx.Err() != nil {
				return
			}
			if obs, errStr := a.mapaRepoTool("."); errStr == "" {
				mu.Lock()
				res.RepoMap = obs
				mu.Unlock()
			}
		}()
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
	}
	res.ElapsedMs = time.Since(start).Milliseconds()
	return res
}
