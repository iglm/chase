// Package mcp: cliente MCP gobernado. Herramientas externas solo con
// allowlist explícita y validación de argumentos contra esquema JSON
// (subconjunto: type, properties, required, additionalProperties, enum,
// items, minimum/maximum, minLength). Transporte inyectado: el núcleo no
// abre red ni procesos por su cuenta. Cada llamada puede auditarse con
// el paquete permisos antes de salir.
package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Herramienta MCP declarada por un servidor.
type Herramienta struct {
	Nombre      string
	Descripcion string
	Esquema     map[string]any // JSON Schema de argumentos
}

// Transporte inyectado por el integrador (stdio/HTTP al servidor MCP).
type Transporte func(herramienta string, argumentos json.RawMessage) (json.RawMessage, error)

// Cliente gobernado.
type Cliente struct {
	transporte Transporte
	permitidas map[string]Herramienta // allowlist
}

// NuevoCliente: solo las herramientas en la allowlist existen para el cliente.
func NuevoCliente(t Transporte, catalogo []Herramienta, allowlist []string) *Cliente {
	porNombre := map[string]Herramienta{}
	for _, h := range catalogo {
		porNombre[h.Nombre] = h
	}
	c := &Cliente{transporte: t, permitidas: map[string]Herramienta{}}
	for _, nombre := range allowlist {
		if h, ok := porNombre[nombre]; ok {
			c.permitidas[nombre] = h
		}
	}
	return c
}

// Herramientas permitidas (ordenadas).
func (c *Cliente) Herramientas() []string {
	out := make([]string, 0, len(c.permitidas))
	for n := range c.permitidas {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Llamar valida allowlist + esquema antes de tocar el transporte.
func (c *Cliente) Llamar(nombre string, argumentos map[string]any) (json.RawMessage, error) {
	h, ok := c.permitidas[nombre]
	if !ok {
		return nil, fmt.Errorf("mcp: herramienta %q fuera de la allowlist", nombre)
	}
	if argumentos == nil {
		argumentos = map[string]any{}
	}
	if err := ValidarEsquema(h.Esquema, argumentos); err != nil {
		return nil, fmt.Errorf("mcp: argumentos inválidos para %s: %w", nombre, err)
	}
	raw, err := json.Marshal(argumentos)
	if err != nil {
		return nil, err
	}
	if c.transporte == nil {
		return nil, errors.New("mcp: sin transporte inyectado")
	}
	return c.transporte(nombre, raw)
}

// ValidarEsquema valida un valor contra el subconjunto de JSON Schema
// declarado en el paquete. Esquema vacío/nil = sin restricción.
func ValidarEsquema(esquema map[string]any, valor any) error {
	if len(esquema) == 0 {
		return nil
	}
	if enum, ok := esquema["enum"].([]any); ok {
		for _, e := range enum {
			if fmt.Sprint(e) == fmt.Sprint(valor) {
				goto enumOK
			}
		}
		return fmt.Errorf("valor %v fuera del enum", valor)
	enumOK:
	}
	tipo, _ := esquema["type"].(string)
	switch tipo {
	case "", "any":
	case "object":
		obj, ok := valor.(map[string]any)
		if !ok {
			return fmt.Errorf("se esperaba objeto, vino %T", valor)
		}
		props, _ := esquema["properties"].(map[string]any)
		if req, ok := esquema["required"].([]any); ok {
			for _, r := range req {
				if _, existe := obj[fmt.Sprint(r)]; !existe {
					return fmt.Errorf("falta campo requerido %v", r)
				}
			}
		}
		if add, ok := esquema["additionalProperties"].(bool); ok && !add {
			for k := range obj {
				if _, existe := props[k]; !existe {
					return fmt.Errorf("campo no permitido %q", k)
				}
			}
		}
		for k, v := range obj {
			if sub, ok := props[k].(map[string]any); ok {
				if err := ValidarEsquema(sub, v); err != nil {
					return fmt.Errorf("%s: %w", k, err)
				}
			}
		}
	case "array":
		arr, ok := valor.([]any)
		if !ok {
			return fmt.Errorf("se esperaba arreglo, vino %T", valor)
		}
		if items, ok := esquema["items"].(map[string]any); ok {
			for i, v := range arr {
				if err := ValidarEsquema(items, v); err != nil {
					return fmt.Errorf("[%d]: %w", i, err)
				}
			}
		}
	case "string":
		s, ok := valor.(string)
		if !ok {
			return fmt.Errorf("se esperaba texto, vino %T", valor)
		}
		if min, ok := numero(esquema["minLength"]); ok && float64(len([]rune(s))) < min {
			return errors.New("texto demasiado corto")
		}
		if max, ok := numero(esquema["maxLength"]); ok && float64(len([]rune(s))) > max {
			return errors.New("texto demasiado largo")
		}
	case "number", "integer":
		n, ok := numero(valor)
		if !ok {
			return fmt.Errorf("se esperaba número, vino %T", valor)
		}
		if tipo == "integer" && n != float64(int64(n)) {
			return errors.New("se esperaba entero")
		}
		if min, ok := numero(esquema["minimum"]); ok && n < min {
			return fmt.Errorf("%v < mínimo %v", n, min)
		}
		if max, ok := numero(esquema["maximum"]); ok && n > max {
			return fmt.Errorf("%v > máximo %v", n, max)
		}
	case "boolean":
		if _, ok := valor.(bool); !ok {
			return fmt.Errorf("se esperaba booleano, vino %T", valor)
		}
	default:
		return fmt.Errorf("tipo de esquema no soportado: %s", tipo)
	}
	return nil
}

func numero(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	}
	return 0, false
}

// ParsearCatalogo lee la lista de herramientas de un servidor MCP
// (formato tools/list: {"tools":[{name,description,inputSchema}]}).
func ParsearCatalogo(datos []byte) ([]Herramienta, error) {
	var crudo struct {
		Tools []struct {
			Name        string         `json:"name"`
			Description string         `json:"description"`
			InputSchema map[string]any `json:"inputSchema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(datos, &crudo); err != nil {
		return nil, err
	}
	out := make([]Herramienta, 0, len(crudo.Tools))
	for _, t := range crudo.Tools {
		if strings.TrimSpace(t.Name) == "" {
			continue
		}
		out = append(out, Herramienta{Nombre: t.Name, Descripcion: t.Description, Esquema: t.InputSchema})
	}
	return out, nil
}
