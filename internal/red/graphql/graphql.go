// Paquete graphql: capacidad 101, cliente GraphQL mínimo sobre HTTP/JSON
// (subconjunto de gql: consulta/mutación con variables, sin suscripciones).
package graphql

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"strings"
)

// Cliente GraphQL.
type Cliente struct {
	URL      string
	HTTP     *http.Client
	Token    string
	Cabecera map[string]string
}

// Error de la respuesta GraphQL.
type Error struct {
	Mensaje     string         `json:"message"`
	Ruta        []any          `json:"path"`
	Extensiones map[string]any `json:"extensions"`
}

func (e Error) Error() string { return "graphql: " + e.Mensaje }

// Errores agrupa los errores devueltos por el servidor.
type Errores []Error

func (es Errores) Error() string {
	partes := make([]string, len(es))
	for i, e := range es {
		partes[i] = e.Mensaje
	}
	return "graphql: " + strings.Join(partes, "; ")
}

type peticion struct {
	Consulta  string         `json:"query"`
	Variables map[string]any `json:"variables,omitempty"`
	Operacion string         `json:"operationName,omitempty"`
}

// Ejecutar envía consulta o mutación; salida recibe el campo data.
// Si el servidor devuelve errors, se devuelven como Errores (y data parcial
// igual se entrega en salida si vino).
func (c *Cliente) Ejecutar(ctx context.Context, consulta string, variables map[string]any, salida any) error {
	return c.ejecutar(ctx, peticion{Consulta: consulta, Variables: variables}, salida)
}

// EjecutarOperacion igual, nombrando la operación.
func (c *Cliente) EjecutarOperacion(ctx context.Context, operacion, consulta string, variables map[string]any, salida any) error {
	return c.ejecutar(ctx, peticion{Consulta: consulta, Variables: variables, Operacion: operacion}, salida)
}

func (c *Cliente) ejecutar(ctx context.Context, p peticion, salida any) error {
	datos, err := json.Marshal(p)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, bytes.NewReader(datos))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	for k, v := range c.Cabecera {
		req.Header.Set(k, v)
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	cuerpo, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("graphql: estado %d: %s", resp.StatusCode, recortar(cuerpo))
	}
	var sobre struct {
		Data   json.RawMessage `json:"data"`
		Errors Errores         `json:"errors"`
	}
	if err := json.Unmarshal(cuerpo, &sobre); err != nil {
		return fmt.Errorf("graphql: respuesta ilegible: %w", err)
	}
	if salida != nil && len(sobre.Data) > 0 && string(sobre.Data) != "null" {
		if err := json.Unmarshal(sobre.Data, salida); err != nil {
			return fmt.Errorf("graphql: data ilegible: %w", err)
		}
	}
	if len(sobre.Errors) > 0 {
		return sobre.Errors
	}
	return nil
}

func recortar(b []byte) string {
	s := string(b)
	if len(s) > 300 {
		return s[:300] + "…"
	}
	return s
}
