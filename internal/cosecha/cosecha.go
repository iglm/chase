// Package cosecha implementa mecanismos cosechados de Awesome-AI-Agents
// con implementación propia: edición exacta, mapa del repo a 0 tokens,
// plan de investigación con citas, DAG con contratos, ChangeRequest con
// diff, sobres A2A firmados, detector de bucles y scorecard por versión.
package cosecha

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// ExactEdit reemplaza old por new solo si old aparece exactamente una vez.
func ExactEdit(content, old, new string) (string, error) {
	if old == "" {
		return "", errors.New("texto a reemplazar vacío")
	}
	switch strings.Count(content, old) {
	case 0:
		return "", errors.New("texto no encontrado: edición exacta rechazada")
	case 1:
		return strings.Replace(content, old, new, 1), nil
	default:
		return "", fmt.Errorf("texto aparece %d veces: edición exacta rechazada", strings.Count(content, old))
	}
}

// RepoSymbol es un símbolo Go del mapa local.
type RepoSymbol struct{ File, Kind, Name string }

// RepoMap recorre .go con go/parser a 0 tokens y lista símbolos.
func RepoMap(root string, limit int) ([]RepoSymbol, error) {
	if limit <= 0 {
		limit = 500
	}
	var out []RepoSymbol
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || len(out) >= limit {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, perr := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if perr != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		for _, decl := range f.Decls {
			switch x := decl.(type) {
			case *ast.FuncDecl:
				kind := "func"
				if x.Recv != nil {
					kind = "method"
				}
				out = append(out, RepoSymbol{rel, kind, x.Name.Name})
			case *ast.GenDecl:
				for _, sp := range x.Specs {
					if ts, ok := sp.(*ast.TypeSpec); ok {
						out = append(out, RepoSymbol{rel, "type", ts.Name.Name})
					}
				}
			}
			if len(out) >= limit {
				break
			}
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		return out[i].Name < out[j].Name
	})
	return out, err
}

// ResearchPlan arma plan antes de buscar, citas por afirmación.
func ResearchPlan(topic string) []string {
	topic = strings.TrimSpace(topic)
	return []string{
		"Definir pregunta y alcance: " + topic,
		"Buscar fuentes primarias y oficiales primero",
		"Contrastar al menos dos fuentes independientes",
		"Citar cada afirmación con enlace y fecha",
		"Declarar huecos sin rellenar con invención",
	}
}

// TaskContract es contrato tipado Commander.
type TaskContract struct {
	ID, Input, Output string
	Tools             []string
	BudgetTokens      int
	DeadlineSeconds   int
	DependsOn         []string
}

// ValidateDAG valida contratos, dependencias y aciclicidad.
func ValidateDAG(tasks []TaskContract, maxWorkers int) error {
	if maxWorkers < 1 || maxWorkers > 8 {
		return errors.New("límite global de workers debe ser 1..8")
	}
	ids := map[string]bool{}
	for _, t := range tasks {
		if t.ID == "" || t.Input == "" || t.Output == "" || t.BudgetTokens <= 0 || t.DeadlineSeconds <= 0 {
			return fmt.Errorf("contrato incompleto en tarea %q: sin contrato no se despacha", t.ID)
		}
		if ids[t.ID] {
			return fmt.Errorf("tarea duplicada %q", t.ID)
		}
		ids[t.ID] = true
	}
	for _, t := range tasks {
		for _, d := range t.DependsOn {
			if !ids[d] {
				return fmt.Errorf("dependencia desconocida %q en %q", d, t.ID)
			}
		}
	}
	// DFS ciclo
	state := map[string]int{}
	byID := map[string]TaskContract{}
	for _, t := range tasks {
		byID[t.ID] = t
	}
	var visit func(string) error
	visit = func(id string) error {
		if state[id] == 1 {
			return errors.New("ciclo en DAG")
		}
		if state[id] == 2 {
			return nil
		}
		state[id] = 1
		for _, d := range byID[id].DependsOn {
			if err := visit(d); err != nil {
				return err
			}
		}
		state[id] = 2
		return nil
	}
	for id := range ids {
		if err := visit(id); err != nil {
			return err
		}
	}
	return nil
}

// ChangeRequest escritura como propuesta con diff y hash.
type ChangeRequest struct {
	Path, Before, After, Diff, Hash string
}

func NewChangeRequest(path, before, after string) ChangeRequest {
	h := sha256.Sum256([]byte(path + "\x00" + before + "\x00" + after))
	return ChangeRequest{Path: path, Before: before, After: after,
		Diff: fmt.Sprintf("--- %s\n+++ %s\n-%s\n+%s", path, path, before, after),
		Hash: hex.EncodeToString(h[:])}
}

// Envelope sobre A2A firmado Ed25519.
type Envelope struct {
	Principal, Channel, Nonce, Payload string
	Signature                          []byte
}

func SignEnvelope(priv ed25519.PrivateKey, principal, channel, nonce, payload string) Envelope {
	msg := principal + "\x00" + channel + "\x00" + nonce + "\x00" + payload
	return Envelope{principal, channel, nonce, payload, ed25519.Sign(priv, []byte(msg))}
}
func VerifyEnvelope(pub ed25519.PublicKey, e Envelope) bool {
	msg := e.Principal + "\x00" + e.Channel + "\x00" + e.Nonce + "\x00" + e.Payload
	return ed25519.Verify(pub, []byte(msg), e.Signature)
}

// LoopDetector detecta repetición exacta y ciclos A-B-A-B.
type LoopDetector struct {
	mu    sync.Mutex
	steps []string
	Max   int
}

func (l *LoopDetector) Add(step string) (bool, string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	max := l.Max
	if max <= 0 {
		max = 12
	}
	l.steps = append(l.steps, step)
	if len(l.steps) > max {
		return true, "tope de pasos alcanzado"
	}
	n := len(l.steps)
	if n >= 4 && l.steps[n-1] == l.steps[n-3] && l.steps[n-2] == l.steps[n-4] && l.steps[n-1] != l.steps[n-2] {
		return true, "ciclo A-B-A-B detectado"
	}
	if n >= 3 && l.steps[n-1] == l.steps[n-2] && l.steps[n-2] == l.steps[n-3] {
		return true, "misma llamada repetida tres veces"
	}
	return false, ""
}

// Scorecard evaluación por versión.
type Scorecard struct {
	Version string
	Pass    map[string]int
	Total   map[string]int
}

func (s Scorecard) Rate() float64 {
	p, t := 0, 0
	for k, v := range s.Total {
		t += v
		p += s.Pass[k]
	}
	if t == 0 {
		return 0
	}
	return float64(p) / float64(t)
}

// RegressionGate empeorar más que umbral no pasa.
func RegressionGate(base, now Scorecard, threshold float64) bool {
	return now.Rate()+threshold >= base.Rate()
}
