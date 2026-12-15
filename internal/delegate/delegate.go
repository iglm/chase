// Package delegate lets Chase hand BIG tasks to the shared
// GemBridge workspace instead of burning model tokens on them:
// Chase writes an assignment file, Gemini (or another worker with
// access to the shared space) claims it under a lease, executes,
// and delivers a result file; Chase then verifies mechanically.
// Producer != verifier, and nobody's context carries the big task.
//
// Shared-space protocol (plain files, no invented MCP tools):
//
//	<dir>/<id>.md              assignment written by Chase (immutable)
//	<dir>/<id>.lease.json      claim: worker, claimed_at, expires_at,
//	                           heartbeat_at — created atomically
//	                           (O_EXCL / hard link), renewed by heartbeat
//	<dir>/<id>.resultado.md    delivery written by the worker
//	<dir>/<id>.verificacion.md Chase's mechanical verification verdict
//
// States: pendiente -> reclamada (lease vigente) -> entregada ->
// verificada | rechazada. An expired lease returns the task to
// pendiente so another worker can claim it; a live lease is never
// stolen. The worker never edits the assignment; Chase never edits
// the result.
package delegate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
)

// Store is the shared assignments directory (CHASE_SHARED_DIR).
// Empty Dir = delegation disabled; Chase stays fully local.
type Store struct {
	Dir string
	Now func() time.Time
}

// FromEnv builds the store from CHASE_SHARED_DIR.
func FromEnv() *Store {
	return &Store{Dir: strings.TrimSpace(os.Getenv("CHASE_SHARED_DIR")), Now: time.Now}
}

// Enabled reports whether the owner configured a shared space.
func (s *Store) Enabled() bool { return s != nil && s.Dir != "" }

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Lease is the claim record a worker writes atomically.
type Lease struct {
	Worker      string    `json:"worker"`
	ClaimedAt   time.Time `json:"claimed_at"`
	HeartbeatAt time.Time `json:"heartbeat_at"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// Task is one assignment and its derived state.
type Task struct {
	ID        string
	Title     string
	CreatedAt time.Time
	State     string // pendiente | reclamada | entregada | verificada | rechazada
	Lease     *Lease
	HasResult bool
}

func slug(s string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case unicode.IsLetter(r) || unicode.IsNumber(r):
			b.WriteRune(r)
			lastDash = false
		case !lastDash && b.Len() > 0:
			b.WriteByte('-')
			lastDash = true
		}
		if b.Len() >= 40 {
			break
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		out = "tarea"
	}
	return out
}

// Create writes a new assignment atomically (O_EXCL, never
// overwrites) and returns it in pendiente state. 0 model tokens.
func (s *Store) Create(description string) (Task, error) {
	if !s.Enabled() {
		return Task{}, fmt.Errorf("espacio compartido no configurado (CHASE_SHARED_DIR)")
	}
	description = strings.TrimSpace(description)
	if len(description) < 10 {
		return Task{}, fmt.Errorf("describe la tarea grande con un poco más de detalle")
	}
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return Task{}, err
	}
	now := s.now().UTC()
	title := description
	if i := strings.IndexAny(title, ".\n"); i > 0 {
		title = title[:i]
	}
	if len(title) > 90 {
		title = title[:90]
	}
	for n := 1; ; n++ {
		id := fmt.Sprintf("ENC-%s-%s", now.Format("20060102-150405"), slug(title))
		if n > 1 {
			id = fmt.Sprintf("%s-%d", id, n)
		}
		path := filepath.Join(s.Dir, id+".md")
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return Task{}, err
		}
		body := fmt.Sprintf(`---
id: %s
titulo: %s
creado: %s
solicitante: chase
tamano: L
estado_inicial: pendiente
contrato: chase-gembridge-v1
rutas_permitidas: encargos/, informes/
---

# Encargo %s — %s

## Tarea

%s

## Cómo reclamarlo (Gemini / trabajador del espacio conjunto)

1. Reclama con lease atómico: crea %s.lease.json sin sobrescribir
   (O_EXCL o enlace duro) con {"worker":"gemini","claimed_at":"<RFC3339>",
   "heartbeat_at":"<RFC3339>","expires_at":"<RFC3339, +30 min>"}.
   Si el archivo ya existe con lease vigente, la tarea es de otro: no la toques.
2. Renueva heartbeat_at/expires_at cada 10 minutos mientras trabajes.
   Lease vencido = tarea libre otra vez.
3. Ejecuta solo dentro de las rutas permitidas (encargos/, informes/
   del workspace conjunto). Sin shell arbitrario por encargo, sin
   secretos en la entrega y sin editar este encargo.
4. Entrega %s.resultado.md con este formato exacto:
   ## Qué se hizo / ## Evidencia / ## Qué falta y riesgos.
   En Evidencia, una línea por archivo tocado:
   - sha256: <64 hex>  <ruta-relativa-al-workspace>
   o, si no tocaste archivos: archivos_tocados: ninguno
   Sin evidencia no hay verificación.
5. Chase verifica mecánicamente (resultado, encabezado de evidencia,
   hashes contra disco, secretos, temporales, lease) a 0 tokens y
   escribe %s.verificacion.md. Productor ≠ verificador;
   la palabra final es del dueño.
`, id, title, now.Format(time.RFC3339), id, title, description, id, id, id)
		if _, err := f.WriteString(body); err != nil {
			f.Close()
			return Task{}, err
		}
		if err := f.Close(); err != nil {
			return Task{}, err
		}
		return Task{ID: id, Title: title, CreatedAt: now, State: "pendiente"}, nil
	}
}

func (s *Store) readLease(id string) *Lease {
	data, err := os.ReadFile(filepath.Join(s.Dir, id+".lease.json"))
	if err != nil {
		return nil
	}
	var l Lease
	if json.Unmarshal(data, &l) != nil {
		return nil
	}
	return &l
}

func (s *Store) stateOf(id string) Task {
	t := Task{ID: id, State: "pendiente"}
	if data, err := os.ReadFile(filepath.Join(s.Dir, id+".md")); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "titulo: ") {
				t.Title = strings.TrimPrefix(line, "titulo: ")
			}
			if strings.HasPrefix(line, "creado: ") {
				t.CreatedAt, _ = time.Parse(time.RFC3339, strings.TrimPrefix(line, "creado: "))
			}
		}
	}
	t.Lease = s.readLease(id)
	if _, err := os.Stat(filepath.Join(s.Dir, id+".resultado.md")); err == nil {
		t.HasResult = true
		t.State = "entregada"
	}
	if data, err := os.ReadFile(filepath.Join(s.Dir, id+".verificacion.md")); err == nil {
		if strings.Contains(string(data), "veredicto: verificada") {
			t.State = "verificada"
		} else {
			t.State = "rechazada"
		}
		return t
	}
	if t.State == "pendiente" && t.Lease != nil && s.now().UTC().Before(t.Lease.ExpiresAt) {
		t.State = "reclamada"
	}
	return t
}

// List returns all assignments, newest first.
func (s *Store) List() ([]Task, error) {
	if !s.Enabled() {
		return nil, fmt.Errorf("espacio compartido no configurado (CHASE_SHARED_DIR)")
	}
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var tasks []Task
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, "ENC-") && strings.HasSuffix(name, ".md") &&
			!strings.HasSuffix(name, ".resultado.md") && !strings.HasSuffix(name, ".verificacion.md") {
			tasks = append(tasks, s.stateOf(strings.TrimSuffix(name, ".md")))
		}
	}
	sort.Slice(tasks, func(i, j int) bool { return tasks[i].ID > tasks[j].ID })
	return tasks, nil
}

// validID accepts only IDs Create can mint (ENC-<fecha>-<slug>[-n]):
// an ID arriving from chat must never become a path traversal into
// or out of the shared directory (../, separators, dots).
func validID(id string) bool {
	if !strings.HasPrefix(id, "ENC-") || len(id) > 120 {
		return false
	}
	for _, r := range id {
		if !(unicode.IsLetter(r) || unicode.IsNumber(r) || r == '-') {
			return false
		}
	}
	return true
}

// Get returns one task by exact ID.
func (s *Store) Get(id string) (Task, error) {
	id = strings.TrimSpace(id)
	if !validID(id) {
		return Task{}, fmt.Errorf("ID de encargo inválido %q", id)
	}
	if !s.Enabled() {
		return Task{}, fmt.Errorf("espacio compartido no configurado (CHASE_SHARED_DIR)")
	}
	if _, err := os.Stat(filepath.Join(s.Dir, id+".md")); err != nil {
		return Task{}, fmt.Errorf("no existe el encargo %s", id)
	}
	return s.stateOf(id), nil
}

// Verify mechanically checks a delivery: result present and
// substantial, evidence section present, lease holder recorded.
// It writes the verdict file; it never edits the result. A failed
// check is rechazada with the exact missing piece, so the worker
// can fix and redeliver (delete the verificacion file to re-verify
// after redelivery, or Chase overwrites it on the next Verify).
func (s *Store) Verify(id string) (Task, string, error) {
	t, err := s.Get(id)
	if err != nil {
		return t, "", err
	}
	var problems []string
	data, err := os.ReadFile(filepath.Join(s.Dir, id+".resultado.md"))
	if err != nil {
		problems = append(problems, "falta "+id+".resultado.md (todavía no hay entrega)")
	} else {
		if len(data) < 200 {
			problems = append(problems, fmt.Sprintf("resultado demasiado corto (%d bytes, mínimo 200)", len(data)))
		}
		if len(data) > 512<<10 {
			problems = append(problems, fmt.Sprintf("resultado demasiado grande (%d bytes, máximo %d)", len(data), 512<<10))
		}
		problems = append(problems, contractProblems(s.Dir, id, string(data))...)
	}
	worker := "sin lease registrado"
	if t.Lease != nil && t.Lease.Worker != "" {
		worker = t.Lease.Worker
	} else if t.HasResult {
		problems = append(problems, "entrega sin lease: no consta quién la reclamó")
	}
	verdict := "verificada"
	if len(problems) > 0 {
		verdict = "rechazada"
	}
	body := fmt.Sprintf("---\nid: %s\nveredicto: %s\nverificado: %s\nverificador: chase (mecánico)\ntrabajador: %s\n---\n\n# Verificación %s\n\n",
		id, verdict, s.now().UTC().Format(time.RFC3339), worker, id)
	if len(problems) == 0 {
		body += "Entrega presente, sustancial, con evidencia y hashes verificados contra disco (o sin archivos tocados declarados). Productor ≠ verificador; palabra final del dueño.\n"
	} else {
		body += "Problemas:\n"
		for _, p := range problems {
			body += "- " + p + "\n"
		}
		body += "\nCorrige y reentrega; Chase vuelve a verificar.\n"
	}
	// Atomic verdict (unique temp + rename, 0644: the shared space
	// is read by the worker too): a concurrent reader never sees a
	// half-written verdict and flips state on a torn file.
	if err := writeSharedAtomic(filepath.Join(s.Dir, id+".verificacion.md"), []byte(body)); err != nil {
		return t, "", err
	}
	t.State = verdict
	return t, body, nil
}


var (
	evidenceHeading = regexp.MustCompile(`(?im)^#{1,6}\s*(evidencia|evidence)\b`)
	noFilesDeclared = regexp.MustCompile(`(?im)^\s*archivos_tocados:\s*ninguno\s*$`)
	hashLine        = regexp.MustCompile("(?im)^\\s*[-*]?\\s*sha256:\\s*([0-9a-fA-F]{64})\\s+(\\S.*?)\\s*$")
	secretPatterns  = []struct {
		name string
		re   *regexp.Regexp
	}{
		{"clave privada", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},
		{"token GitHub", regexp.MustCompile(`\b(ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}\b|github_pat_[A-Za-z0-9_]{20,}`)},
		{"clave API", regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}\b|\bAKIA[0-9A-Z]{16}\b`)},
		{"bearer token", regexp.MustCompile(`(?i)\bbearer\s+[A-Za-z0-9._-]{24,}`)},
		{"secreto asignado", regexp.MustCompile("(?i)\\b(password|passwd|api[_-]?key|secret|token)\\s*[:=]\\s*[^\\s`]{8,}")},
	}
)

// contractProblems is the mechanical half of contrato
// chase-gembridge-v1 (docs/contrato-chase-gembridge.md): evidence
// heading, SHA-256 lines verified against disk inside the shared
// workspace (parent of the encargos dir), no secrets (type only,
// never the value), no leftover temp files for this assignment.
func contractProblems(dir, id, result string) []string {
	var problems []string
	if !evidenceHeading.MatchString(result) {
		problems = append(problems, "el resultado no trae encabezado de evidencia (## Evidencia)")
	}
	for _, sp := range secretPatterns {
		if sp.re.MatchString(result) {
			problems = append(problems, "la entrega contiene un posible secreto ("+sp.name+"); retíralo y reentrega")
		}
	}
	matches := hashLine.FindAllStringSubmatch(result, -1)
	if len(matches) == 0 && !noFilesDeclared.MatchString(result) {
		problems = append(problems, "evidencia sin hashes: agrega líneas '- sha256: <64 hex>  <ruta-relativa>' por archivo tocado o 'archivos_tocados: ninguno'")
	}
	workspace := filepath.Dir(dir)
	wsReal, wsErr := filepath.EvalSymlinks(workspace)
	if wsErr != nil {
		wsReal = workspace
	}
	for _, m := range matches {
		want, rel := strings.ToLower(m[1]), strings.TrimSpace(m[2])
		if filepath.IsAbs(rel) {
			problems = append(problems, "ruta de evidencia absoluta no permitida: "+rel)
			continue
		}
		target := filepath.Join(workspace, filepath.Clean(rel))
		real, err := filepath.EvalSymlinks(target)
		if err != nil {
			problems = append(problems, "archivo de evidencia no existe en el workspace: "+rel)
			continue
		}
		if real != wsReal && !strings.HasPrefix(real, wsReal+string(filepath.Separator)) {
			problems = append(problems, "ruta de evidencia fuera del workspace conjunto: "+rel)
			continue
		}
		f, err := os.Open(real)
		if err != nil {
			problems = append(problems, "no se pudo leer el archivo de evidencia: "+rel)
			continue
		}
		h := sha256.New()
		_, copyErr := io.Copy(h, io.LimitReader(f, 64<<20+1))
		f.Close()
		if copyErr != nil || hex.EncodeToString(h.Sum(nil)) != want {
			problems = append(problems, "sha256 no coincide con el archivo en disco: "+rel)
		}
	}
	if entries, err := os.ReadDir(dir); err == nil {
		for _, e := range entries {
			name := e.Name()
			if strings.HasSuffix(name, ".tmp") && (strings.HasPrefix(name, id) || strings.HasPrefix(name, ".encargo-")) {
				problems = append(problems, "quedó un temporal sin limpiar: "+name)
			}
		}
	}
	return problems
}

// Describe renders one task for chat, lease expiry included.
func (s *Store) Describe(t Task) string {
	out := fmt.Sprintf("• %s — %s\n  estado: %s", t.ID, t.Title, t.State)
	if t.Lease != nil {
		left := time.Until(t.Lease.ExpiresAt).Round(time.Minute)
		if s.Now != nil {
			left = t.Lease.ExpiresAt.Sub(s.now()).Round(time.Minute)
		}
		out += fmt.Sprintf(" · lease de %s (vence en %s)", t.Lease.Worker, left)
	}
	return out
}

func writeSharedAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".verificacion-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
