// Package automejora: bucle Hermes con frenos. Observar → proponer →
// probar en caja → aprobar según riesgo → aplicar reversible → medir.
// Nunca se reescribe en silencio ni afloja seguridad.
package automejora

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Signal señal de aprendizaje detectada por reglas a 0 tokens.
type Signal struct {
	ToolCalls     int
	Recovered     bool
	UserCorrected bool
	NonTrivial    bool
}

func ShouldLearn(s Signal) bool {
	return s.ToolCalls > 5 || s.Recovered || s.UserCorrected || s.NonTrivial
}

var secretRe = regexp.MustCompile(`(?i)(api[_-]?key|token|password|contraseña|secret)\s*[:=]\s*\S+`)

// Redact quita secretos del registro antes de aprender.
func Redact(s string) string { return secretRe.ReplaceAllString(s, "$1=[redactado]") }

// Proposal skill propuesta con caso originario y prueba.
type Proposal struct {
	Name, Case, Test, Body, Hash string
	Created                      time.Time
	Approved, Quarantined        bool
}

func NewProposal(name, originCase, test, body string) Proposal {
	h := sha256.Sum256([]byte(name + originCase + test + body))
	return Proposal{Name: name, Case: Redact(originCase), Test: test, Body: body,
		Hash: hex.EncodeToString(h[:]), Created: time.Now()}
}

// Gate puerta de regresión: sin prueba que pase, cuarentena declarada.
func (p *Proposal) Gate(passed bool) bool {
	if !passed || p.Test == "" || p.Case == "" {
		p.Quarantined = true
		return false
	}
	p.Quarantined = false
	return true
}

// Forbidden nunca auto-aplicar.
func Forbidden(action string) bool {
	low := strings.ToLower(action)
	for _, k := range []string{"aflojar seguridad", "secretos", "borrar memoria", "borrar ledger", "subir presupuesto", "instalar sin firma", "modificar verificador", "enviar prueba a"} {
		if strings.Contains(low, k) {
			return true
		}
	}
	return false
}

// SkillMarkdown SKILL.md agentskills.io legible y borrable por dueño.
func (p Proposal) SkillMarkdown() string {
	return fmt.Sprintf("---\nname: %s\ndescription: auto-mejora con prueba, caso originario y hash %s\n---\n\n# %s\n\nCaso originario: %s\n\nPrueba: %s\n\n%s\n", p.Name, p.Hash, p.Name, p.Case, p.Test, p.Body)
}

// CuratorState curador semanal: obsoleta 14d, archivada 30d.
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

// MemoryCaps memoria acotada Hermes.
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
