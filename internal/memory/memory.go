// Package memory implements the cerebro model: memory lives in plain
// Markdown files (an index under 10 KB, topic files, daily notes, a
// handoff and a letter), never in the prompt. Retrieval returns only
// the few snippets that match the question, capped by a byte budget.
// The whole history is never sent to the model.
//
// Ranking is hybrid, integrating Lucas Mateo Tabares Franco's own
// turbovec-companion design (see internal/semsearch/turbovec.go):
// BM25 (exact words, entity names) fused by reciprocal-rank fusion
// with a local concept-hashing ranking served from a 4-bit packed
// TurboIndex (oversample x4 + exact rerank), 0 tokens, nothing
// leaves the machine. Neither side replaces the other — that is
// the companion's measured result (RRF P@10 0.5043 vs 0.38/0.36
// alone). A question about "abonado" now finds the paragraph that
// only says "fertilizacion", which BM25 alone missed. Secret-
// looking paragraphs are never embedded AND never returned by
// Search: a snippet is exactly what leaves the machine toward the
// model, so BM25 must not smuggle what the embedder refused. A
// semantic-only hit must clear a cosine floor, so an unrelated
// question still gets no memory instead of contamination. Search
// also re-checks the cerebro on disk (mtime/size manifest, 0
// tokens) and reloads what changed, so a long-lived Chase never
// serves the index from boot forever.
package memory

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/iglm/chase/internal/ramguard"
	"github.com/iglm/chase/internal/semsearch"
)

// MaxFileBytes caps each end of one .md file Load reads. A file
// larger than twice this contributes its head AND its tail (the
// recent facts usually live at the end) and is declared in
// Store.TruncatedFiles — never silently cut.
const MaxFileBytes = 256 << 10

// Procedencia de un fragmento (frente 4): el cerebro del dueño es
// la memoria de primera mano; un hecho externo marcado como tal
// (web importada, reenvío, tercero sin confirmar) queda en
// cuarentena: no entra en Search ni en el índice semántico, y
// solo se nombra —sin citarlo como hecho— cuando no hay nada de
// primera mano. La marca es explícita para no castigar una cita
// legítima («fuente: Cenicafé, 2024») dentro de una nota del dueño.
const (
	ProvCerebro = "cerebro"
	ProvExterna = "externo-cuarentena"
	ProvNota    = "nota-del-dueno"
	ProvSkill   = "skill-del-dueno"
)

// Doc is one memory file split into paragraphs.
type Doc struct {
	Path string
	Text string
	// Date is the daily-note date or the file mtime (YYYY-MM-DD),
	// so a snippet can carry its age to the model.
	Date string
	// Provenance is ProvCerebro or ProvExterna (quarantine).
	Provenance string
	secret     bool
}

// Snippet is a ranked paragraph with its source.
type Snippet struct {
	Path  string
	Text  string
	Score float64
	// Date is when the source was written (daily name or mtime);
	// empty when unknown. Callers should show it next to the text
	// so contradictions resolve toward the newest, not the loudest.
	Date string
	// Provenance labels where the fact came from (Prov* consts);
	// empty from older callers means cerebro. It travels into the
	// prompt next to the path so the model never presents an
	// external, unconfirmed fact as the owner's own memory.
	Provenance string
}

// Citation is the one label every surface shows next to a
// snippet: path plus provenance, so no channel cites a fact
// without saying where it came from.
func (s Snippet) Citation() string {
	prov := s.Provenance
	if prov == "" {
		prov = ProvCerebro
	}
	return "[" + s.Path + " · procedencia: " + prov + "]"
}

// SemanticDim is the hashing dimension for cerebro paragraphs:
// 384 like the companion catalog index, 192 packed bytes/paragraph
// at 4-bit instead of 1536 as float32.
const SemanticDim = 384

// SemanticFloor is the cosine a semantic-only hit (no BM25 match)
// must clear to enter memory context.
const SemanticFloor = 0.25

// snapshot es la foto inmutable del cerebro: una vez publicada
// nunca se muta. Los lectores la toman con atomic.Pointer y
// buscan sin candado; el refresco construye otra foto completa
// y la cambia de una sola vez, conservando la anterior si falla.
type snapshot struct {
	docs []Doc
	df   map[string]int
	// lens/tf/avgLen se calculan una vez al cargar la foto: la
	// búsqueda ya no retokeniza todo el cerebro en cada pregunta.
	lens        []int
	tf          []map[string]int
	avgLen      float64
	manifest    Manifest
	loadedAt    time.Time
	truncated   []string
	turbo       *semsearch.TurboIndex
	semRejected int
	quarantined int
}

// Store indexes a cerebro directory.
type Store struct {
	dir string
	now func() time.Time
	// snap es la foto vigente. refreshMu serializa solo a quien
	// refresca; jamás bloquea a los lectores de la foto anterior.
	snap       atomic.Pointer[snapshot]
	refreshMu  sync.Mutex
	refreshErr atomic.Pointer[errorBox]
	// lastReload/reloads gobiernan el debounce de recargas (0.38):
	// una ráfaga de escrituras en el cerebro no paga una recarga
	// completa por búsqueda; la primera recarga siempre pasa.
	lastReload atomic.Int64 // unix nano de la última recarga completa
	reloads    atomic.Int64
}

type errorBox struct{ err error }

func (s *Store) current() *snapshot {
	if s == nil {
		return nil
	}
	if snap := s.snap.Load(); snap != nil {
		return snap
	}
	return &snapshot{df: map[string]int{}}
}

func (s *Store) setRefreshErr(err error) {
	if err == nil {
		s.refreshErr.Store(nil)
		return
	}
	s.refreshErr.Store(&errorBox{err: err})
}

func (s *Store) clock() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

// dailyDate parses the date of a daily note from its file name
// (YYYY-MM-DD.md, optionally followed by -suffix). The name is the
// source of truth: file mtimes lie after copies and syncs.
func dailyDate(rel string) (time.Time, bool) {
	name := strings.TrimSuffix(filepath.Base(rel), ".md")
	if len(name) > 10 {
		if name[10] != '-' && name[10] != '_' {
			return time.Time{}, false
		}
		name = name[:10]
	}
	t, err := time.Parse("2006-01-02", name)
	return t, err == nil
}

// weightFor ranks by kind and freshness on top of BM25: the index
// (MEMORY.md/INDEX.md) and curated topic files outrank daily notes,
// and dailies decay with age, so an old diary entry never beats the
// consolidated memory on equal textual relevance. Weights stay
// within ~2.5x so a strongly matching old note can still surface.
func weightFor(rel string, now time.Time) float64 {
	base := strings.ToLower(filepath.Base(rel))
	switch base {
	case "memory.md", "index.md":
		return 1.5
	case "letter_to_future.md":
		return 1.3
	}
	if strings.HasPrefix(base, "handoff") {
		return 1.3
	}
	for _, seg := range strings.Split(filepath.ToSlash(rel), "/") {
		if seg == "topics" || seg == "temas" {
			return 1.35
		}
	}
	if date, ok := dailyDate(rel); ok {
		age := now.Sub(date).Hours() / 24
		if age < 0 {
			return 1.0 // future-dated diary: no freshness bonus
		}
		switch {
		case age <= 7:
			return 1.15
		case age <= 30:
			return 1.0
		case age <= 90:
			return 0.85
		case age <= 365:
			return 0.7
		default:
			return 0.6
		}
	}
	return 1.0
}

var accentFold = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")

func tokenize(s string) []string {
	return strings.FieldsFunc(accentFold.Replace(strings.ToLower(s)), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

// stopwords carry no topic: a question made only of these ("hola,
// ¿cómo estás?") must return no memory at all instead of dragging
// irrelevant snippets into the prompt — that contamination was a
// real bad-experience bug.
var stopwords = map[string]bool{
	"a": true, "al": true, "algo": true, "como": true, "con": true,
	"cual": true, "cuales": true, "cuando": true, "de": true, "del": true,
	"donde": true, "el": true, "en": true, "eres": true, "es": true,
	"esta": true, "estas": true, "esto": true, "gracias": true,
	"hola": true, "la": true, "las": true, "lo": true, "los": true,
	"me": true, "mi": true, "para": true, "por": true, "que": true,
	"quien": true, "se": true, "si": true, "sin": true, "su": true,
	"te": true, "tu": true, "un": true, "una": true, "y": true,
	"ya": true, "yo": true, "quiero": true, "dime": true,
	"recuerda": true, "necesito": true, "busca": true, "sabes": true,
	"am": true, "an": true, "and": true, "are": true, "do": true,
	"for": true, "hello": true, "hi": true, "how": true, "i": true,
	"in": true, "is": true, "it": true, "my": true,
	"of": true, "on": true, "the": true, "to": true, "what": true,
	"when": true, "where": true, "which": true, "who": true,
	"with": true, "you": true, "your": true,
}

// queryTerms dedupes and drops stopwords/short tokens.
// shortMeaningful keeps tiny terms that carry the question:
// negation and agro symbols must not vanish from the query.
var shortMeaningful = map[string]bool{"no": true, "ph": true, "fe": true, "zn": true, "mn": true, "cu": true, "ca": true, "mg": true}

func queryTerms(query string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range tokenize(query) {
		if (len(t) < 3 && !shortMeaningful[t]) || stopwords[t] || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}

// proseSecretRe catches secrets dictated in plain words, which the
// token-shape detector in semsearch misses: "la clave del wifi es
// campo2026", "contraseña: Abc12345", "pin es 4821". The value must
// look like a credential (a digit, or long with a symbol) so "la
// clave del éxito es trabajar" stays ordinary memory.
var proseSecretRe = regexp.MustCompile(`(?i)\b(clave|contraseña|contrasena|password|passwd|pin|token|secreto|api[_ -]?key)\b[^\n]{0,40}?\b(?:es|:|=)\s*([^\s,;]+)`)

var jwtRe = regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{5,}\b`)

// LooksSecretText is the gate for anything that may leave the
// machine (model prompt, backup): token shapes (semsearch), JWTs
// and prose-dictated credentials. Exported so library/backup apply
// the same rule instead of a weaker copy.
func LooksSecretText(text string) bool {
	// Compuerta barata antes de los regex: un secreto trae dígito,
	// eyJ de JWT o palabra de clave; sin eso no hay nada que cazar.
	low := strings.ToLower(text)
	puerta := strings.Contains(text, "eyJ")
	if !puerta {
		for _, stem := range []string{"clave", "contrase", "password", "passwd", "pin", "token", "secreto", "api", "bearer", "sk-", "ghp_", "github_pat_", "akia", "aiza", "xox", "-----begin", "://"} {
			if strings.Contains(low, stem) {
				puerta = true
				break
			}
		}
	}
	if !puerta {
		return false
	}
	if semsearch.LooksSecret(text) || jwtRe.MatchString(text) {
		return true
	}
	for _, m := range proseSecretRe.FindAllStringSubmatch(text, -1) {
		v := strings.Trim(m[2], `"'()[]{}<>`)
		if len(v) < 4 {
			continue
		}
		hasDigit, hasSymbol := false, false
		for _, r := range v {
			if unicode.IsDigit(r) {
				hasDigit = true
			}
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
				hasSymbol = true
			}
		}
		if hasDigit || (len(v) >= 8 && hasSymbol) {
			return true
		}
	}
	return false
}

// RedactSecrets replaces credential-shaped values with a marker,
// for copies that must keep the surrounding text (backup).
func RedactSecrets(text string) string {
	out := jwtRe.ReplaceAllString(text, "[redactado]")
	out = proseSecretRe.ReplaceAllStringFunc(out, func(m string) string {
		sub := proseSecretRe.FindStringSubmatch(m)
		if len(sub) == 3 && LooksSecretText(m) {
			return strings.Replace(m, sub[2], "[redactado]", 1)
		}
		return m
	})
	return out
}

// splitParagraphs normalizes CRLF/CR (Windows editors) before
// splitting, keeps short facts ("Mi perro es Chase."), carries the
// current heading into its paragraphs, and chunks oversized
// blocks by lines so one giant paragraph cannot fall out of the
// byte budget whole.
func splitParagraphs(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	var out []string
	heading := ""
	for _, block := range strings.Split(text, "\n\n") {
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}
		if strings.HasPrefix(block, "#") {
			lines := strings.Split(block, "\n")
			heading = strings.TrimSpace(strings.TrimLeft(lines[0], "# "))
			if len(lines) == 1 {
				continue
			}
			block = strings.TrimSpace(strings.Join(lines[1:], "\n"))
		}
		if heading != "" && !strings.Contains(block, heading) {
			block = heading + ": " + block
		}
		for len(block) > 4000 {
			cut := strings.LastIndex(block[:4000], "\n")
			if cut < 1000 {
				cut = strings.LastIndex(block[:4000], " ")
			}
			if cut < 1000 {
				cut = 4000
			}
			out = append(out, strings.TrimSpace(block[:cut]))
			block = strings.TrimSpace(block[cut:])
		}
		if len(block) >= 8 {
			out = append(out, block)
		}
	}
	return out
}

func skipDirName(name string) bool {
	low := strings.ToLower(name)
	return strings.HasPrefix(low, ".") || low == "respaldo" || low == "respaldos" ||
		low == "backup" || low == "backups" || low == "node_modules" ||
		low == "skills" || low == "automejora" // pack instalado y registro: no son memoria del dueño
}

var externalMarkRe = regexp.MustCompile(`(?i)(\[\s*(externo|cuarentena|sin confirmar)\s*\]|` +
	`\b(procedencia|origen)\s*:\s*(externo|web|reenv[ií]o|importado|tercero|sin confirmar)|` +
	`\bcuarentena\s*:|datos-no-confiables|mensaje reenviado|me reenviaron|` +
	`contenido externo sin confirmar|hecho externo sin confirmar)`)

// provenanceOf clasifica un párrafo: cuarentena si vive en una
// carpeta de importados/cuarentena o lleva marca externa
// explícita; en cualquier otro caso es cerebro del dueño. Una
// URL o una cita bibliográfica sola NO manda a cuarentena: el
// dueño cita fuentes en sus notas todo el tiempo.
func provenanceOf(rel, para string) string {
	for _, seg := range strings.Split(filepath.ToSlash(rel), "/") {
		switch strings.ToLower(seg) {
		case "cuarentena", "externo", "externos", "importado", "importados", "web-importada":
			return ProvExterna
		}
	}
	// Compuerta barata: sin ninguna raíz marcadora ni se corre el
	// regex (era el cuello de botella al cargar el cerebro).
	low := strings.ToLower(para)
	for _, stem := range []string{"externo", "cuarentena", "sin confirmar", "procedencia", "origen", "reenv", "importado", "tercero", "no-confiables", "me reenviaron"} {
		if strings.Contains(low, stem) {
			if externalMarkRe.MatchString(para) {
				return ProvExterna
			}
			break
		}
	}
	return ProvCerebro
}

// Load walks dir for .md files. Index files (MEMORY.md, INDEX.md) are
// loaded too: they are small by design and point to the detail.
// Hidden/backup directories and symlinks are never indexed.
func Load(dir string) (*Store, error) {
	return LoadContext(context.Background(), dir)
}

// LoadContext es Load con contexto real (P1): cancelar corta el
// inventario y la cuadrilla de lectura en vez de seguir leyendo
// el cerebro entero tras el apagado/plazo. Devuelve el Store
// (posiblemente parcial) y ctx.Err().
func LoadContext(ctx context.Context, dir string) (*Store, error) {
	s := &Store{dir: dir}
	snap := &snapshot{df: map[string]int{}, loadedAt: time.Now()}
	// Primero el inventario (barato, en orden), después la
	// cuadrilla lee y tokeniza en paralelo con límite según el
	// equipo. El ensamble respeta el orden del inventario: el
	// índice queda idéntico al de la fila, solo llega antes.
	type nota struct {
		path, rel, date string
		size            int64
		modNano         int64
	}
	var notas []nota
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != dir && skipDirName(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 || !strings.HasSuffix(strings.ToLower(path), ".md") {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		date := ""
		var size, modNano int64
		if info, ierr := d.Info(); ierr == nil {
			size, modNano = info.Size(), info.ModTime().UnixNano()
			date = info.ModTime().Format("2006-01-02")
		}
		if dt, ok := dailyDate(rel); ok {
			date = dt.Format("2006-01-02")
		}
		notas = append(notas, nota{path: path, rel: rel, date: date, size: size, modNano: modNano})
		return nil
	})
	if err != nil {
		return s, err
	}
	type resultado struct {
		docs        []Doc
		df          map[string]int
		lens        []int
		tf          []map[string]int
		quarantined int
		truncated   string
		stamp       FileStamp
		stampOK     bool
	}
	resultados := make([]resultado, len(notas))
	workers := runtime.NumCPU()
	if workers > 8 {
		workers = 8
	}
	if workers < 1 {
		workers = 1
	}
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if ctx.Err() != nil {
					continue // drena sin leer: el llamador ya canceló
				}
				n := notas[i]
				r := resultado{df: map[string]int{}}
				b, truncated, rerr := readCapped(n.path)
				if rerr != nil {
					resultados[i] = r // ilegible: se salta, nunca tumba al agente
					continue
				}
				if truncated {
					r.truncated = filepath.ToSlash(n.rel)
				}
				// Huella en la misma pasada (auditoría de
				// goroutines 2026-12-19): antes Load volvía a
				// caminar y leer cada nota en fila con
				// ScanIncremental solo para el manifiesto. La
				// cuadrilla ya tiene los bytes: huella en memoria
				// y solo la nota truncada se hashea completa.
				r.stamp = FileStamp{Rel: filepath.ToSlash(n.rel), Size: n.size, ModUnixNano: n.modNano}
				if truncated {
					if h, herr := hashFile(n.path); herr == nil {
						r.stamp.SHA256, r.stampOK = h, true
					}
				} else {
					sum := sha256.Sum256(b)
					r.stamp.SHA256, r.stampOK = hex.EncodeToString(sum[:]), true
				}
				for _, para := range splitParagraphs(string(b)) {
					prov := provenanceOf(n.rel, para)
					if prov == ProvExterna {
						r.quarantined++
					}
					r.docs = append(r.docs, Doc{Path: n.rel, Text: para, Date: n.date,
						Provenance: prov, secret: LooksSecretText(para)})
					toks := tokenize(para)
					r.lens = append(r.lens, len(toks))
					tf := map[string]int{}
					for _, t := range toks {
						if tf[t] == 0 {
							r.df[t]++
						}
						tf[t]++
					}
					r.tf = append(r.tf, tf)
				}
				resultados[i] = r
			}
		}()
	}
	for i := range notas {
		select {
		case jobs <- i:
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return s, ctx.Err()
		}
	}
	close(jobs)
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return s, err
	}
	for _, r := range resultados {
		if r.truncated != "" {
			snap.truncated = append(snap.truncated, r.truncated)
		}
		snap.quarantined += r.quarantined
		snap.docs = append(snap.docs, r.docs...)
		snap.lens = append(snap.lens, r.lens...)
		snap.tf = append(snap.tf, r.tf...)
		for t, n := range r.df {
			snap.df[t] += n
		}
	}
	sort.Strings(snap.truncated)
	if len(snap.lens) > 0 {
		total := 0
		for _, n := range snap.lens {
			total += n
		}
		snap.avgLen = float64(total) / float64(len(snap.lens))
	}
	// Manifiesto ensamblado en orden desde la misma pasada, sin
	// segunda lectura de disco. Si alguna nota no se pudo leer o
	// hashear, el manifiesto queda vacío como antes (la
	// actualización lo reconstruye con ScanIncremental).
	man := emptyManifest()
	manOK := true
	for _, r := range resultados {
		if !r.stampOK {
			manOK = false
			break
		}
		man.Files[r.stamp.Rel] = r.stamp
	}
	if manOK {
		snap.manifest = man
	}
	buildTurbo(snap)
	s.snap.Store(snap)
	return s, nil
}

// maybeRefresh reloads the cerebro when files changed on disk.
// Solo un refrescador trabaja a la vez; los demás lectores siguen
// con la foto anterior sin esperar. Una falla conserva esa foto
// y se declara vía RefreshError, nunca silencio eterno.
func (s *Store) maybeRefresh() {
	if s == nil || s.dir == "" {
		return
	}
	if !s.refreshMu.TryLock() {
		return
	}
	defer s.refreshMu.Unlock()
	cur := s.current()
	man, changed, removed, err := ScanIncremental(s.dir, cur.manifest)
	if err != nil {
		s.setRefreshErr(err)
		return
	}
	if len(changed) == 0 && len(removed) == 0 {
		if len(cur.manifest.Files) == 0 && len(man.Files) > 0 {
			next := *cur
			next.manifest = man
			s.snap.Store(&next)
		}
		s.setRefreshErr(nil)
		return
	}
	// Debounce (0.38): si ya hubo una recarga completa hace menos
	// del intervalo, esta búsqueda sigue con la foto vigente y la
	// siguiente tras el intervalo recoge toda la ráfaga de una
	// vez. La primera recarga nunca se difiere: un cambio recién
	// hecho por el dueño se ve en la primera búsqueda.
	if last := s.lastReload.Load(); last != 0 {
		if s.clock().UnixNano()-last < int64(refreshDebounce()) {
			return
		}
	}
	fresh, err := Load(s.dir)
	if err != nil {
		s.setRefreshErr(err)
		return
	}
	next := fresh.current()
	// El manifiesto del escaneo manda: puede traer sellos de
	// archivos que Load saltó por ilegibles.
	next.manifest = man
	// Intercambio atómico de la foto inmutable: los lectores en
	// curso terminan con la vieja, los nuevos ven la nueva entera.
	s.snap.Store(next)
	s.lastReload.Store(s.clock().UnixNano())
	s.reloads.Add(1)
	s.setRefreshErr(nil)
	// La foto vieja ya no tiene dueño nuevo: devolver su heap al
	// sistema en segundo plano si el pico lo justifica, sin
	// frenar la búsqueda que disparó el refresco.
	go ramguard.ReleaseIfHeapIdleAbove(ramguard.IdleThreshold)
}

// refreshDebounce es el intervalo mínimo entre recargas completas
// del cerebro (CHASE_CEREBRO_REFRESH_DEBOUNCE_MS, defecto 1500;
// 0 lo apaga).
func refreshDebounce() time.Duration {
	if v := os.Getenv("CHASE_CEREBRO_REFRESH_DEBOUNCE_MS"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n >= 0 {
			return time.Duration(n) * time.Millisecond
		}
	}
	return 1500 * time.Millisecond
}

// Dir is the cerebro directory this store indexes ("" if none).
func (s *Store) Dir() string {
	if s == nil {
		return ""
	}
	return s.dir
}

// LoadedAt is when the index was last (re)built from disk.
func (s *Store) LoadedAt() time.Time {
	if s == nil {
		return time.Time{}
	}
	return s.current().loadedAt
}

// TruncatedFiles names cerebro files read head+tail only because
// they exceed the per-file cap; empty means nothing was cut.
func (s *Store) TruncatedFiles() []string {
	if s == nil {
		return nil
	}
	return append([]string(nil), s.current().truncated...)
}

// RefreshError is the last disk-refresh failure, if any; the index
// keeps serving its previous contents while it is set.
func (s *Store) RefreshError() error {
	if s == nil {
		return nil
	}
	if box := s.refreshErr.Load(); box != nil {
		return box.err
	}
	return nil
}

// buildTurbo embeds paragraphs with the local concept hashing and
// packs them into the TurboIndex. Failure degrades to BM25-only,
// never to a broken agent.
func buildTurbo(snap *snapshot) {
	if len(snap.docs) == 0 {
		return
	}
	emb := semsearch.Hashing{Dimension: SemanticDim}
	var ids []string
	var texts []string
	for i, d := range snap.docs {
		if d.secret {
			snap.semRejected++
			continue
		}
		if d.Provenance == ProvExterna {
			continue // cuarentena: tampoco se embebe (frente 4)
		}
		ids = append(ids, fmt.Sprint(i))
		texts = append(texts, d.Text)
	}
	if len(ids) == 0 {
		return
	}
	vecs, err := emb.Embed(texts)
	if err != nil {
		return
	}
	idx, err := semsearch.NewTurboIndex(SemanticDim, 4)
	if err != nil || idx.Add(ids, vecs) != nil {
		return
	}
	snap.turbo = idx
}

// readCapped reads a whole file up to 2*MaxFileBytes; beyond that
// it returns head+tail and truncated=true so the caller declares
// the cut instead of the tail vanishing in silence.
func readCapped(path string) ([]byte, bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, false, err
	}
	if info.Size() <= 2*MaxFileBytes {
		b, err := io.ReadAll(io.LimitReader(f, 2*MaxFileBytes))
		return b, false, err
	}
	head := make([]byte, MaxFileBytes)
	if _, err := io.ReadFull(f, head); err != nil {
		return nil, false, err
	}
	if _, err := f.Seek(-MaxFileBytes, io.SeekEnd); err != nil {
		return nil, false, err
	}
	tail := make([]byte, MaxFileBytes)
	if _, err := io.ReadFull(f, tail); err != nil {
		return nil, false, err
	}
	return append(append(head, []byte("\n\n")...), tail...), true, nil
}

// Search returns the best first-hand snippets for query within
// maxBytes total. Quarantined external facts never enter here:
// what Search returns is what may be cited as the owner's memory.
// Hybrid turbovec-companion ranking: BM25 (k1=1.2, b=0.75) and the
// packed TurboIndex semantic ranking, fused by weighted RRF
// (1 / 1.2, as in the library), then multiplied by the
// kind/freshness weight of each file (weightFor).
func (s *Store) Search(query string, maxBytes int) []Snippet {
	return s.searchMode(query, maxBytes, false)
}

// SearchQuarantine busca SOLO en la cuarentena externa, para poder
// declarar «solo tengo un dato externo sin confirmar» sin citarlo
// como hecho. Nunca alimenta el prompt como memoria del dueño.
func (s *Store) SearchQuarantine(query string, maxBytes int) []Snippet {
	return s.searchMode(query, maxBytes, true)
}

// QuarantinedParagraphs counts external facts held in quarantine.
func (s *Store) QuarantinedParagraphs() int {
	if s == nil {
		return 0
	}
	return s.current().quarantined
}

func (s *Store) searchMode(query string, maxBytes int, quarantineOnly bool) []Snippet {
	if s == nil {
		return nil // nil store must never panic an open question
	}
	s.maybeRefresh() // cerebro edited on disk shows up, 0 tokens
	snap := s.current()
	terms := queryTerms(query)
	if len(terms) == 0 || len(snap.docs) == 0 {
		return nil
	}
	avgLen := snap.avgLen
	if avgLen == 0 {
		avgLen = 1
	}

	bm := map[int]float64{}
	matched := map[int]int{}
	for i, d := range snap.docs {
		if d.secret {
			continue // never toward the model, BM25 included
		}
		if (d.Provenance == ProvExterna) != quarantineOnly {
			continue // cuarentena y primera mano nunca se mezclan
		}
		var tf map[string]int
		if i < len(snap.tf) {
			tf = snap.tf[i]
		}
		score := 0.0
		for _, term := range terms {
			f := float64(tf[term])
			if f == 0 {
				continue
			}
			idf := math.Log(1 + (float64(len(snap.docs))-float64(snap.df[term])+0.5)/(float64(snap.df[term])+0.5))
			matched[i]++
			score += idf * f * 2.2 / (f + 1.2*(0.25+0.75*float64(snap.lens[i])/avgLen))
		}
		if score > 0 {
			bm[i] = score
		}
	}

	// Semantic side: concept hashing through the packed index.
	// Only hits clearing SemanticFloor may enter on semantics
	// alone; BM25 hits keep their place regardless.
	sem := map[int]float64{}
	if snap.turbo != nil && !quarantineOnly {
		emb := semsearch.Hashing{Dimension: SemanticDim}
		if q, err := emb.Embed([]string{query}); err == nil && len(q) == 1 {
			pool := 50
			if pool > len(snap.docs) {
				pool = len(snap.docs)
			}
			if hits, err := snap.turbo.Search(q[0], pool, nil); err == nil {
				for _, h := range hits {
					var i int
					if _, err := fmt.Sscan(h.ID, &i); err == nil && h.Score >= SemanticFloor {
						sem[i] = h.Score
					}
				}
			}
		}
	}
	if len(bm) == 0 && len(sem) == 0 {
		return nil
	}

	rankIDs := func(scores map[int]float64) []string {
		idx := make([]int, 0, len(scores))
		for i := range scores {
			idx = append(idx, i)
		}
		sort.Slice(idx, func(a, b int) bool {
			if scores[idx[a]] != scores[idx[b]] {
				return scores[idx[a]] > scores[idx[b]]
			}
			return idx[a] < idx[b]
		})
		if len(idx) > 50 {
			idx = idx[:50]
		}
		out := make([]string, len(idx))
		for j, i := range idx {
			out[j] = fmt.Sprint(i)
		}
		return out
	}
	bmRank, semRank := rankIDs(bm), rankIDs(sem)
	fused, err := semsearch.RRFFuse([][]string{bmRank, semRank}, []float64{1, 1.2}, 60)
	if err != nil {
		return nil
	}
	// Real RRF score per doc (same formula RRFFuse applied), so
	// the relevance gate below sees actual distance between hits
	// instead of the near-flat 1/(61+rank) it used to recompute.
	fusedScore := map[int]float64{}
	for rank, id := range bmRank {
		var i int
		if _, err := fmt.Sscan(id, &i); err == nil {
			fusedScore[i] += 1.0 / float64(61+rank)
		}
	}
	for rank, id := range semRank {
		var i int
		if _, err := fmt.Sscan(id, &i); err == nil {
			fusedScore[i] += 1.2 / float64(61+rank)
		}
	}
	type cand struct {
		sn  Snippet
		rrf float64
		bm  float64
	}
	var cands []cand
	for _, id := range fused {
		var i int
		if _, err := fmt.Sscan(id, &i); err != nil || snap.docs[i].secret ||
			(snap.docs[i].Provenance == ProvExterna) != quarantineOnly {
			continue
		}
		d := snap.docs[i]
		cands = append(cands, cand{
			sn: Snippet{Path: d.Path, Text: d.Text, Date: d.Date, Provenance: d.Provenance,
				Score: fusedScore[i] * weightFor(d.Path, s.clock()) * 100},
			rrf: fusedScore[i], bm: bm[i],
		})
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].sn.Score != cands[j].sn.Score {
			return cands[i].sn.Score > cands[j].sn.Score
		}
		return cands[i].sn.Path < cands[j].sn.Path // deterministic ties
	})
	// Relevance gate: weak matches are contamination, not context.
	// Judged on the unweighted RRF (kind/freshness weights must not
	// rescue filler) plus BM25 strength: a hit far below the best
	// on both is cut, so a punctual question stops dragging five
	// filler paragraphs into the prompt. The best hit always stays.
	if len(cands) > 1 {
		topRRF, topBM := 0.0, 0.0
		for _, c := range cands {
			if c.rrf > topRRF {
				topRRF = c.rrf
			}
			if c.bm > topBM {
				topBM = c.bm
			}
		}
		kept := cands[:1]
		for _, c := range cands[1:] {
			if c.rrf >= topRRF*0.55 || (topBM > 0 && c.bm >= topBM*0.35) {
				kept = append(kept, c)
			}
		}
		cands = kept
	}
	out := make([]Snippet, 0, len(cands))
	for _, c := range cands {
		out = append(out, c.sn)
	}

	// Cap by bytes: relevance first, budget always.
	var capped []Snippet
	used := 0
	for _, sn := range out {
		if used+len(sn.Text) > maxBytes {
			// Recortar el ganador al presupuesto en vez de
			// saltarlo entero: un párrafo enorme no debe
			// desaparecer por no caber completo.
			if rem := maxBytes - used; rem >= 200 {
				sn.Text = truncateRunes(sn.Text, rem-3) + "…"
				capped = append(capped, sn)
			}
			break
		}
		used += len(sn.Text)
		capped = append(capped, sn)
		if len(capped) >= 6 {
			break
		}
	}
	return capped
}

func truncateRunes(text string, maxBytes int) string {
	if len(text) <= maxBytes {
		return text
	}
	cut := maxBytes
	for cut > 0 && !unicode.Is(unicode.Latin, rune(text[cut])) && text[cut]&0xC0 == 0x80 {
		cut-- // never split a UTF-8 sequence
	}
	return strings.TrimSpace(text[:cut])
}

// Stats reports index size for the status command.
func (s *Store) Stats() (paragraphs int, terms int) {
	if s == nil {
		return 0, 0
	}
	snap := s.current()
	return len(snap.docs), len(snap.df)
}

// HybridStats reports the turbovec-companion index behind Search:
// paragraphs packed at 4-bit, secret-looking ones kept out, and
// packed vs float32 bytes — the size win, as a number for status.
func (s *Store) HybridStats() (indexed, rejectedSecret, packedBytes, float32Bytes int) {
	if s == nil {
		return 0, 0, 0, 0
	}
	snap := s.current()
	if snap.turbo == nil {
		// Rejected secrets are still counted: they are excluded
		// from embedding and from Search alike.
		return 0, snap.semRejected, 0, 0
	}
	return snap.turbo.Len(), snap.semRejected, snap.turbo.Bytes(), snap.turbo.Float32Bytes()
}
