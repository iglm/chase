package desktop

// Live panel + notes explorer + chat export for Chase Desktop.
// Everything here is local and deterministic (0 tokens): status is
// read from the agent's own state, notes are listed/read only
// inside the cerebro folder the user authorized, and export is a
// plain Markdown rendering of a stored thread. Secrets never leave:
// the model section reports provider/model names and whether a key
// is configured, never the key or a credentialed URL.

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/iglm/chase/internal/buildinfo"
	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/missionqueue"
	"github.com/iglm/chase/internal/tools"
)

type statusInfo struct {
	Version       string `json:"version"`
	Platform      string `json:"platform"`
	UptimeSeconds int64  `json:"uptime_seconds"`
	Cerebro       string `json:"cerebro"` // folder name only, never the full path
	Notes         int    `json:"notes"`
	Paragraphs    int    `json:"paragraphs"`
	Terms         int    `json:"terms"`
	Skills        int    `json:"skills"`
	Chats         int    `json:"chats"`
	ParallelChats int    `json:"parallel_chats"`
	Channels      int    `json:"channels"`
	Turns         int    `json:"turns"`
	TokensToday   int    `json:"tokens_today"`
	DailyLimit    int    `json:"daily_limit"`
	// Budget, precomputed server-side so every client paints the
	// same numbers: remaining is clamped at 0, pct at 100, and
	// state is sin_limite|ok|aviso|agotado (aviso from 80%).
	TokensRemaining  int    `json:"tokens_remaining"`
	BudgetUsedPct    int    `json:"budget_used_pct"`
	BudgetState      string `json:"budget_state"`
	ToolsNamed       int    `json:"tools_named"`
	Files            int    `json:"files"`
	MemoryQuarantine int    `json:"memory_quarantine"`
	FilitaPendientes int    `json:"filita_pendientes"`
	FilitaEnProgreso int    `json:"filita_en_progreso"`
	FilitaPausadas   int    `json:"filita_pausadas"`
	FilitaBloqueadas int    `json:"filita_bloqueadas"`
	UpdatedAt        string `json:"updated_at"`
	Provider         string `json:"provider"`
	ModelDaily       string `json:"model_daily"`
	ModelStrong      string `json:"model_strong"`
	ModelReady       bool   `json:"model_ready"`
	// Poda 2026-12-22: la página sabe si ya hay proveedor y si la
	// bienvenida ya se vio en el servidor (nunca localStorage).
	ProveedorConfigurado bool   `json:"proveedor_configurado"`
	PrimerExitoVisto     bool   `json:"primer_exito_visto"`
	LastUsed             string `json:"last_used,omitempty"`
}

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodGet) {
		return
	}
	a := s.Agent
	st := statusInfo{
		Version: buildinfo.Version, Platform: runtime.GOOS + "/" + runtime.GOARCH,
		Skills: len(a.Skills), DailyLimit: a.Limits.MaxPerDay,
	}
	if !s.started.IsZero() {
		st.UptimeSeconds = int64(time.Since(s.started).Seconds())
	}
	st.UpdatedAt = time.Now().Format(time.RFC3339)
	st.ToolsNamed = tools.ToolCounts().Named
	if a.Cerebro != "" {
		st.Cerebro = filepath.Base(filepath.Clean(a.Cerebro))
		st.Notes = len(listNotes(a.Cerebro, ""))
		_, st.Files, _, _ = listArchivos(a.Cerebro, "", "")
	}
	if a.Store != nil {
		st.MemoryQuarantine = a.Store.QuarantinedParagraphs()
	}
	if counts, err := s.filitaCola().Counts(); err == nil {
		st.FilitaPendientes = counts[missionqueue.Pendiente]
		st.FilitaEnProgreso = counts[missionqueue.EnProgreso]
		st.FilitaPausadas = counts[missionqueue.Pausada]
		st.FilitaBloqueadas = counts[missionqueue.Bloqueada]
	}
	if a.Store != nil {
		st.Paragraphs, st.Terms = a.Store.Stats()
	}
	if a.Ledger != nil {
		if n, err := a.Ledger.TodayTotal(); err == nil {
			st.TokensToday = n
		}
	}
	st.TokensRemaining, st.BudgetUsedPct, st.BudgetState =
		budgetSnapshot(st.TokensToday, st.DailyLimit)
	s.modeloMu.Lock()
	if a.Client != nil {
		snap := a.Client.Snapshot() // dueño único del cliente compartido
		st.Provider = snap.Provider
		st.ModelDaily = snap.Cheap
		st.ModelStrong = snap.Strong
		st.ModelReady = snap.HasKey || isLocalProvider(snap.Provider)
		st.LastUsed = a.Client.LastSnapshot().Used
	}
	s.modeloMu.Unlock()
	st.ProveedorConfigurado = st.ModelReady
	st.PrimerExitoVisto = s.primerExitoVisto()
	for _, sess := range s.sessions().List() {
		st.Chats++
		st.Turns += len(sess.Turns)
		switch chatKind(sess) {
		case "paralelo":
			st.ParallelChats++
		case "canal":
			st.Channels++
		}
	}
	writeJSON(w, st)
}

// budgetSnapshot derives the daily-budget indicator from raw
// counters. A non-positive limit means "no cap configured", never
// "exhausted": the UI must not paint an alarm that is not real.
func budgetSnapshot(used, limit int) (remaining, pct int, state string) {
	if limit <= 0 {
		return 0, 0, "sin_limite"
	}
	if used < 0 {
		used = 0
	}
	remaining = limit - used
	if remaining < 0 {
		remaining = 0
	}
	pct = used * 100 / limit
	if pct > 100 {
		pct = 100
	}
	switch {
	case used >= limit:
		state = "agotado"
	case pct >= 80:
		state = "aviso"
	default:
		state = "ok"
	}
	return remaining, pct, state
}

// isLocalProvider: local model servers need no API key to be ready.
func isLocalProvider(p string) bool {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "ollama", "lmstudio", "llamacpp", "localai", "vllm", "jan", "gpt4all", "freellm", "freelm":
		return true
	}
	return false
}

// ---------- notes explorer (cerebro only) ----------

type noteInfo struct {
	Path    string    `json:"path"` // relative to cerebro, slash-separated
	Title   string    `json:"title"`
	Size    int64     `json:"size"`
	Updated time.Time `json:"updated"`
}

var noteExts = map[string]bool{".md": true, ".markdown": true, ".txt": true}

// listNotes walks the cerebro folder for readable notes. Hidden
// folders and symlinks are skipped, so the explorer can never walk
// out of the folder the user authorized. Query matches title/path,
// accent-insensitively, at 0 tokens.
func listNotes(root, q string) []noteInfo {
	if root == "" {
		return nil
	}
	q = fold(strings.TrimSpace(q))
	var out []noteInfo
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if path != root && (strings.HasPrefix(name, ".") || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 || strings.HasPrefix(name, ".") ||
			nombreSecreto(name) || !noteExts[strings.ToLower(filepath.Ext(name))] {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil || strings.HasPrefix(rel, "..") {
			return nil
		}
		rel = filepath.ToSlash(rel)
		info, err := d.Info()
		if err != nil {
			return nil
		}
		title := noteTitle(path, name)
		if q != "" && !strings.Contains(fold(title+" "+rel), q) {
			return nil
		}
		out = append(out, noteInfo{Path: rel, Title: title, Size: info.Size(), Updated: info.ModTime()})
		if len(out) >= 500 {
			return filepath.SkipAll
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Updated.After(out[j].Updated) })
	return out
}

func noteTitle(path, name string) string {
	f, err := os.Open(path)
	if err != nil {
		return strings.TrimSuffix(name, filepath.Ext(name))
	}
	defer f.Close()
	buf := make([]byte, 2048)
	n, _ := f.Read(buf)
	for _, line := range strings.Split(string(buf[:n]), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			return strings.TrimSpace(line[2:])
		}
		if line != "" {
			break
		}
	}
	return strings.TrimSuffix(name, filepath.Ext(name))
}

func (s *Server) notes(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodGet) {
		return
	}
	list := listNotes(s.Agent.Cerebro, r.URL.Query().Get("q"))
	if list == nil {
		list = []noteInfo{}
	}
	writeJSON(w, map[string]any{"notes": list, "cerebro": filepath.Base(filepath.Clean(s.Agent.Cerebro))})
}

// readNote serves one note by relative path, with the same
// confinement as the centro de archivos: real path inside the
// cerebro (symlinked dirs included), no hidden or credential
// names, no secret-looking content, bounded read.
func (s *Server) readNote(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodGet) {
		return
	}
	if !noteExts[strings.ToLower(filepath.Ext(r.URL.Query().Get("path")))] {
		http.Error(w, "nota no válida", http.StatusBadRequest)
		return
	}
	absPath, rel, ok := s.resolveCerebroFile(w, r.URL.Query().Get("path"))
	if !ok {
		return
	}
	data, truncated, err := leerAcotado(absPath, 256*1024)
	if err != nil {
		http.Error(w, "no pude leer la nota", http.StatusInternalServerError)
		return
	}
	if memory.LooksSecretText(string(data)) {
		http.Error(w, "esa nota parece contener un secreto: no la muestro en el desktop", http.StatusForbidden)
		return
	}
	writeJSON(w, map[string]any{
		"path": rel, "title": noteTitle(absPath, filepath.Base(absPath)),
		"content": string(data), "truncated": truncated,
	})
}

// ---------- chat export ----------

// exportChat downloads a thread as Markdown: the user's own data,
// rendered locally, no model involved.
func (s *Server) exportChat(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodGet) {
		return
	}
	id := r.URL.Query().Get("id")
	if id == "" {
		id = MainChatID
	}
	sess := s.sessions().Get(id)
	if sess == nil {
		http.Error(w, "chat no encontrado", http.StatusNotFound)
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\nExportado desde Chase Desktop %s · %s\n",
		chatTitle(sess), buildinfo.Version, time.Now().Format("2006-01-02 15:04"))
	if sess.Summary != "" {
		fmt.Fprintf(&b, "\n## Resumen de lo anterior\n\n%s\n", sess.Summary)
	}
	for _, t := range sess.Turns {
		fmt.Fprintf(&b, "\n## 🧑 Tú · %s\n\n%s\n\n## 🐶 Chase", t.At.Format("2006-01-02 15:04"), t.User)
		if t.Route != "" {
			fmt.Fprintf(&b, " · ruta %s", t.Route)
		}
		fmt.Fprintf(&b, "\n\n%s\n", t.Assistant)
	}
	name := "chase-" + strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == ':' || r == ' ' {
			return '-'
		}
		return r
	}, chatTitle(sess)) + ".md"
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(name))
	fmt.Fprint(w, b.String())
}
