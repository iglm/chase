// Package toolcontract define el contrato tipado de las herramientas
// locales de Chase: esquema con unidades, capacidades, permiso,
// idempotencia, dry-run, costo/latencia y procedencia. Solo stdlib.
package toolcontract

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Permission int

const (
	PermLibre     Permission = iota // lectura/calculo local sin efectos
	PermConfirmar                   // exige confirmacion explicita
	PermProhibido
)

type Field struct {
	Name     string
	Type     string // numero|texto|bool|archivo
	Unit     string // kg, ha, kg/ha, COP, % ...
	Required bool
}

type Contract struct {
	Name         string // kebab-case
	Aliases      []string
	Inputs       []Field
	Outputs      []Field
	Capabilities []string // leer, calcular, escribir, borrar, enviar, gastar, ejecutar
	Permission   Permission
	Idempotent   bool
	DryRun       bool
	CostTokens   int
	LatencyMS    int
	Provenance   string
}

var kebab = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func (c Contract) Validate() error {
	if !kebab.MatchString(c.Name) {
		return fmt.Errorf("nombre no kebab-case: %q", c.Name)
	}
	for _, cap := range c.Capabilities {
		if cap == "secreto" || cap == "secret.read" {
			return errors.New("capacidad secreto prohibida por diseno: los secretos nunca se leen")
		}
		if (cap == "escribir" || cap == "borrar" || cap == "enviar" || cap == "gastar" || cap == "ejecutar") && c.Permission == PermLibre {
			return fmt.Errorf("capacidad %s exige permiso de confirmacion", cap)
		}
	}
	for _, f := range append(append([]Field{}, c.Inputs...), c.Outputs...) {
		if f.Name == "" || f.Type == "" {
			return errors.New("campo sin nombre o tipo")
		}
		if f.Type == "numero" && f.Unit == "" {
			return fmt.Errorf("campo numerico %s sin unidad", f.Name)
		}
	}
	return nil
}

type Handler func(ctx context.Context, in map[string]any) (map[string]any, error)

type Tool struct {
	Contract Contract
	Run      Handler
}

type Options struct {
	Confirmed      bool
	DryRun         bool
	IdempotencyKey string
}

type Registry struct {
	mu    sync.Mutex
	tools map[string]Tool
	done  map[string]map[string]any
}

func NewRegistry() *Registry {
	return &Registry{tools: map[string]Tool{}, done: map[string]map[string]any{}}
}

func (r *Registry) Register(t Tool) error {
	if err := t.Contract.Validate(); err != nil {
		return err
	}
	if t.Run == nil {
		return errors.New("herramienta sin handler")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, n := range append([]string{t.Contract.Name}, t.Contract.Aliases...) {
		if _, ok := r.tools[n]; ok {
			return fmt.Errorf("solape de nombre/alias: %s", n)
		}
	}
	r.tools[t.Contract.Name] = t
	for _, a := range t.Contract.Aliases {
		r.tools[a] = t
	}
	return nil
}

func (r *Registry) Execute(ctx context.Context, name string, in map[string]any, opt Options) (map[string]any, error) {
	r.mu.Lock()
	t, ok := r.tools[name]
	r.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("herramienta desconocida: %s", name)
	}
	if t.Contract.Permission == PermProhibido {
		return nil, errors.New("herramienta prohibida")
	}
	if t.Contract.Permission == PermConfirmar && !opt.Confirmed && !opt.DryRun {
		return nil, errors.New("requiere confirmacion explicita")
	}
	for _, f := range t.Contract.Inputs {
		if f.Required {
			if _, ok := in[f.Name]; !ok {
				return nil, fmt.Errorf("falta slot requerido: %s (%s)", f.Name, f.Unit)
			}
		}
	}
	if opt.DryRun {
		if !t.Contract.DryRun {
			return nil, errors.New("herramienta sin dry-run declarado")
		}
		return map[string]any{"dry_run": true, "herramienta": t.Contract.Name}, nil
	}
	if t.Contract.Idempotent && opt.IdempotencyKey != "" {
		r.mu.Lock()
		if prev, ok := r.done[name+"|"+opt.IdempotencyKey]; ok {
			r.mu.Unlock()
			return prev, nil
		}
		r.mu.Unlock()
	}
	if t.Contract.LatencyMS > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(t.Contract.LatencyMS)*time.Millisecond)
		defer cancel()
	}
	out, err := t.Run(ctx, in)
	if err != nil {
		return nil, err
	}
	for _, f := range t.Contract.Outputs {
		if f.Required {
			if _, ok := out[f.Name]; !ok {
				return nil, fmt.Errorf("salida declarada ausente: %s", f.Name)
			}
		}
	}
	if t.Contract.Idempotent && opt.IdempotencyKey != "" {
		r.mu.Lock()
		r.done[name+"|"+opt.IdempotencyKey] = out
		r.mu.Unlock()
	}
	return out, nil
}

// AdaptLegacy envuelve una herramienta actual "nombre: datos" -> texto
// sin reescribirla, para migrar las 235 por adaptador.
func AdaptLegacy(name string, fn func(datos string) (string, error)) Tool {
	return Tool{
		Contract: Contract{
			Name: name, Capabilities: []string{"calcular"}, Permission: PermLibre,
			Inputs:  []Field{{Name: "datos", Type: "texto", Required: true}},
			Outputs: []Field{{Name: "texto", Type: "texto", Required: true}},
		},
		Run: func(ctx context.Context, in map[string]any) (map[string]any, error) {
			s, err := fn(fmt.Sprint(in["datos"]))
			if err != nil {
				return nil, err
			}
			return map[string]any{"texto": s}, nil
		},
	}
}

// ParsearClaveValor convierte "area=2,5; cultivo=cafe" a valores tipados.
func ParsearClaveValor(s string) map[string]any {
	out := map[string]any{}
	for _, part := range strings.FieldsFunc(s, func(r rune) bool { return r == ';' || r == '\n' }) {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		k, v := strings.TrimSpace(kv[0]), strings.TrimSpace(kv[1])
		if n, err := strconv.ParseFloat(strings.ReplaceAll(strings.ReplaceAll(v, ".", ""), ",", "."), 64); err == nil && strings.ContainsAny(v, "0123456789") {
			out[k] = n
		} else {
			out[k] = v
		}
	}
	return out
}
