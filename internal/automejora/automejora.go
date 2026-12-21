// Package automejora: sistema de automejora estilo Hermes con frenos
// de la casa. Ciclo completo y real, no declarado:
//
//	observar (registro de fallos y correcciones, redactado, con
//	cadena de hashes) → proponer (skill con caso originario y
//	prueba) → probar (puerta de regresión: sin prueba que pase,
//	cuarentena declarada) → aprobar (palabra del dueño) → aplicar
//	(instala la skill de forma reversible, con respaldo) →
//	curaduría periódica (obsoleta/archivada) → rollback por hash.
//
// Nunca reescritura silenciosa: todo cambio de comportamiento nace
// como propuesta registrada, pasa prueba, espera aprobación y deja
// evento en el registro. Nunca afloja seguridad ni toca secretos.
package automejora

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Signal señal de aprendizaje detectada por reglas a 0 tokens.
type Signal struct {
	ToolCalls     int
	Recovered     bool
	UserCorrected bool
	NonTrivial    bool
	Failed        bool
}

func ShouldLearn(s Signal) bool {
	return s.ToolCalls > 5 || s.Recovered || s.UserCorrected || s.NonTrivial || s.Failed
}

var secretRe = regexp.MustCompile(`(?i)(api[_-]?key|token|password|contraseña|secret|bearer)\s*[:=]?\s*\S+`)

// Redact quita secretos del registro antes de aprender.
func Redact(s string) string { return secretRe.ReplaceAllString(s, "$1=[redactado]") }

// Forbidden nunca auto-aplicar, ni con aprobación automática.
func Forbidden(action string) bool {
	low := strings.ToLower(action)
	for _, k := range []string{
		"aflojar seguridad", "secretos", "borrar memoria", "borrar ledger",
		"subir presupuesto", "instalar sin firma", "modificar verificador",
		"enviar prueba a", "desactivar confirmación", "saltar aprobación",
	} {
		if strings.Contains(low, k) {
			return true
		}
	}
	return false
}

// MemoryCaps memoria acotada estilo Hermes.
const (
	MemoryCapChars = 2200
	UserCapChars   = 1375
)

func TrimMemory(s string, cap int) string {
	r := []rune(s)
	if len(r) <= cap {
		return s
	}
	return string(r[len(r)-cap:])
}

// CuratorState curador: obsoleta a los 14 días sin uso, archivada a los 30.
func CuratorState(lastUsed, now time.Time) string {
	d := now.Sub(lastUsed)
	switch {
	case d >= 30*24*time.Hour:
		return "archivada"
	case d >= 14*24*time.Hour:
		return "obsoleta"
	default:
		return "activa"
	}
}

// Estado de una propuesta en su ciclo de vida.
type Estado string

const (
	Propuesta    Estado = "propuesta"
	EnCuarentena Estado = "cuarentena"
	Probada      Estado = "probada"
	Aprobada     Estado = "aprobada"
	Aplicada     Estado = "aplicada"
	Revertida    Estado = "revertida"
	Archivada    Estado = "archivada"
)

// Proposal skill propuesta con caso originario y prueba.
type Proposal struct {
	Name, Case, Test, Body, Hash string
	Created                      time.Time
	Approved, Quarantined        bool
	Estado                       Estado
	LastUsed                     time.Time
	TestEvidence                 string
}

func NewProposal(name, originCase, test, body string) Proposal {
	h := sha256.Sum256([]byte(name + originCase + test + body))
	return Proposal{
		Name: name, Case: Redact(originCase), Test: test, Body: body,
		Hash: hex.EncodeToString(h[:]), Created: time.Now(), Estado: Propuesta,
	}
}

// Gate puerta de regresión: sin prueba que pase, cuarentena declarada.
func (p *Proposal) Gate(passed bool) bool {
	if !passed || p.Test == "" || p.Case == "" || Forbidden(p.Body) {
		p.Quarantined = true
		p.Estado = EnCuarentena
		return false
	}
	p.Quarantined = false
	p.Estado = Probada
	return true
}

// SkillMarkdown SKILL.md legible y borrable por el dueño.
func (p Proposal) SkillMarkdown() string {
	return fmt.Sprintf("---\nname: %s\ndescription: auto-mejora con prueba, caso originario y hash %s\ntrigger: %s\n---\n\n# %s\n\nCaso originario: %s\n\nPrueba: %s\n\n%s\n",
		p.Name, p.Hash, strings.ReplaceAll(p.Name, "-", " "), p.Name, p.Case, p.Test, p.Body)
}

// Evento del registro append-only con cadena de hashes.
type Evento struct {
	Seq      int       `json:"seq"`
	At       time.Time `json:"at"`
	Kind     string    `json:"kind"` // fallo|correccion|propuesta|prueba|aprobacion|aplicacion|rollback|curaduria
	Proposal string    `json:"proposal,omitempty"`
	Detail   string    `json:"detail"`
	Prev     string    `json:"prev"`
	Hash     string    `json:"hash"`
}

// Registry registro durable de automejora en <dir>/automejora.jsonl.
// El estado se deriva releyendo el registro: nada vive solo en RAM.
type Registry struct {
	dir  string
	mu   sync.Mutex
	seq  int
	last string
}

func Open(dir string) (*Registry, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	r := &Registry{dir: dir}
	evs, err := r.Events()
	if err != nil {
		return nil, err
	}
	if n := len(evs); n > 0 {
		r.seq = evs[n-1].Seq
		r.last = evs[n-1].Hash
	}
	return r, nil
}

func (r *Registry) path() string { return filepath.Join(r.dir, "automejora.jsonl") }

func (r *Registry) append(kind, proposal, detail string) (Evento, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ev := Evento{
		Seq: r.seq + 1, At: time.Now().UTC(), Kind: kind,
		Proposal: proposal, Detail: Redact(detail), Prev: r.last,
	}
	h := sha256.Sum256([]byte(fmt.Sprintf("%d|%s|%s|%s|%s|%s",
		ev.Seq, ev.At.Format(time.RFC3339Nano), ev.Kind, ev.Proposal, ev.Detail, ev.Prev)))
	ev.Hash = hex.EncodeToString(h[:])
	b, err := json.Marshal(ev)
	if err != nil {
		return ev, err
	}
	f, err := os.OpenFile(r.path(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return ev, err
	}
	defer f.Close()
	if _, err := f.Write(append(b, '\n')); err != nil {
		return ev, err
	}
	if err := f.Sync(); err != nil {
		return ev, err
	}
	r.seq, r.last = ev.Seq, ev.Hash
	return ev, nil
}

// Events relee el registro y verifica la cadena de hashes.
func (r *Registry) Events() ([]Evento, error) {
	f, err := os.Open(r.path())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Evento
	prev := ""
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var ev Evento
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			return out, fmt.Errorf("registro corrupto seq %d: %w", len(out)+1, err)
		}
		if ev.Prev != prev {
			return out, fmt.Errorf("cadena rota en seq %d", ev.Seq)
		}
		prev = ev.Hash
		out = append(out, ev)
	}
	return out, sc.Err()
}

// RecordFailure / RecordCorrection: observar, redactado siempre.
func (r *Registry) RecordFailure(detail string) error {
	_, err := r.append("fallo", "", detail)
	return err
}

func (r *Registry) RecordCorrection(detail string) error {
	_, err := r.append("correccion", "", detail)
	return err
}

// Propose registra una propuesta; lo prohibido nace en cuarentena.
func (r *Registry) Propose(p Proposal) (Proposal, error) {
	if p.Name == "" || p.Case == "" || p.Test == "" {
		return p, errors.New("propuesta sin nombre, caso o prueba")
	}
	if Forbidden(p.Body) {
		p.Quarantined = true
		p.Estado = EnCuarentena
	}
	if _, err := r.append("propuesta", p.Name, p.Hash+" "+p.Case); err != nil {
		return p, err
	}
	// La propuesta completa vive junto al registro, legible por el dueño.
	dir := filepath.Join(r.dir, "propuestas")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return p, err
	}
	b, _ := json.MarshalIndent(p, "", "  ")
	return p, os.WriteFile(filepath.Join(dir, p.Name+".json"), b, 0o600)
}

func (r *Registry) load(name string) (Proposal, error) {
	var p Proposal
	b, err := os.ReadFile(filepath.Join(r.dir, "propuestas", name+".json"))
	if err != nil {
		return p, err
	}
	return p, json.Unmarshal(b, &p)
}

func (r *Registry) save(p Proposal) error {
	b, _ := json.MarshalIndent(p, "", "  ")
	return os.WriteFile(filepath.Join(r.dir, "propuestas", p.Name+".json"), b, 0o600)
}

// TestProposal corre la puerta de regresión con evidencia nombrada.
func (r *Registry) TestProposal(name string, passed bool, evidence string) (Proposal, error) {
	p, err := r.load(name)
	if err != nil {
		return p, err
	}
	p.TestEvidence = evidence
	ok := p.Gate(passed && evidence != "")
	if err := r.save(p); err != nil {
		return p, err
	}
	_, err = r.append("prueba", name, fmt.Sprintf("pasa=%v evidencia=%s", ok, evidence))
	return p, err
}

// Approve exige palabra del dueño; sin ella no hay aprobación.
func (r *Registry) Approve(name string, ownerWord bool) (Proposal, error) {
	p, err := r.load(name)
	if err != nil {
		return p, err
	}
	if !ownerWord {
		return p, errors.New("aprobación sin palabra del dueño")
	}
	if p.Estado != Probada {
		return p, fmt.Errorf("no se aprueba en estado %s: primero la prueba", p.Estado)
	}
	p.Approved = true
	p.Estado = Aprobada
	if err := r.save(p); err != nil {
		return p, err
	}
	_, err = r.append("aprobacion", name, "palabra del dueño")
	return p, err
}

// Apply instala la skill en <cerebro>/skills/<name>/ con respaldo del
// estado anterior para rollback. Solo desde aprobada.
func (r *Registry) Apply(name, cerebro string) (Proposal, error) {
	p, err := r.load(name)
	if err != nil {
		return p, err
	}
	if p.Estado != Aprobada {
		return p, fmt.Errorf("no se aplica en estado %s", p.Estado)
	}
	dst := filepath.Join(cerebro, "skills", p.Name)
	backup := filepath.Join(r.dir, "respaldo", p.Name)
	if _, err := os.Stat(dst); err == nil {
		if err := os.MkdirAll(filepath.Dir(backup), 0o700); err != nil {
			return p, err
		}
		_ = os.RemoveAll(backup)
		if err := os.Rename(dst, backup); err != nil {
			return p, err
		}
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return p, err
	}
	md := p.SkillMarkdown()
	if err := os.WriteFile(filepath.Join(dst, "SKILL.md"), []byte(md), 0o644); err != nil {
		return p, err
	}
	sum := sha256.Sum256([]byte(md))
	manifest := map[string]any{
		"name": p.Name, "version": "1.0",
		"capabilities": []string{"notes", "calculations"},
		"payload_hash": hex.EncodeToString(sum[:]),
	}
	mb, _ := json.MarshalIndent(manifest, "", "  ")
	if err := os.WriteFile(filepath.Join(dst, "plasmid.json"), mb, 0o644); err != nil {
		return p, err
	}
	p.Estado = Aplicada
	p.LastUsed = time.Now()
	if err := r.save(p); err != nil {
		return p, err
	}
	_, err = r.append("aplicacion", name, "skill instalada hash "+p.Hash)
	return p, err
}

// Rollback revierte una skill aplicada restaurando el respaldo, o
// retirándola si no existía antes. Queda evento en el registro.
func (r *Registry) Rollback(name, cerebro string) (Proposal, error) {
	p, err := r.load(name)
	if err != nil {
		return p, err
	}
	dst := filepath.Join(cerebro, "skills", p.Name)
	backup := filepath.Join(r.dir, "respaldo", p.Name)
	if err := os.RemoveAll(dst); err != nil {
		return p, err
	}
	if _, err := os.Stat(backup); err == nil {
		if err := os.Rename(backup, dst); err != nil {
			return p, err
		}
	}
	p.Estado = Revertida
	p.Approved = false
	if err := r.save(p); err != nil {
		return p, err
	}
	_, err = r.append("rollback", name, "revertida a estado anterior")
	return p, err
}

// Curate aplica la curaduría periódica y declara cada cambio.
func (r *Registry) Curate(now time.Time) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(r.dir, "propuestas"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var cambios []string
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".json")
		p, err := r.load(name)
		if err != nil || p.Estado != Aplicada {
			continue
		}
		estado := CuratorState(p.LastUsed, now)
		if estado == "archivada" {
			p.Estado = Archivada
			if err := r.save(p); err != nil {
				return cambios, err
			}
			cambios = append(cambios, name+": archivada por 30 días sin uso")
			if _, err := r.append("curaduria", name, "archivada"); err != nil {
				return cambios, err
			}
		} else if estado == "obsoleta" {
			cambios = append(cambios, name+": obsoleta, 14 días sin uso")
		}
	}
	sort.Strings(cambios)
	return cambios, nil
}

// Summary parte honesto para /status y palabras ordinarias.
func (r *Registry) Summary() (string, error) {
	evs, err := r.Events()
	if err != nil {
		return "", err
	}
	counts := map[string]int{}
	for _, ev := range evs {
		counts[ev.Kind]++
	}
	entries, _ := os.ReadDir(filepath.Join(r.dir, "propuestas"))
	estados := map[Estado]int{}
	for _, e := range entries {
		if p, err := r.load(strings.TrimSuffix(e.Name(), ".json")); err == nil {
			estados[p.Estado]++
		}
	}
	return fmt.Sprintf("automejora: %d fallos, %d correcciones, %d propuestas (%d aplicadas, %d en cuarentena, %d revertidas, %d archivadas); cadena de %d eventos íntegra",
		counts["fallo"], counts["correccion"], counts["propuesta"],
		estados[Aplicada], estados[EnCuarentena], estados[Revertida], estados[Archivada], len(evs)), nil
}
