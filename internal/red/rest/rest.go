// Paquete rest: capacidad 100, cliente REST genérico JSON
// (equivalente acotado de requests/httpx para APIs como Zenodo o GitHub),
// apoyado en httpreintentos para la red rural.
package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"net/url"
	"strings"

	"github.com/iglm/chase/internal/red/httpreintentos"
)

// Cliente REST con base, cabeceras fijas y token Bearer opcional.
type Cliente struct {
	Base     string
	HTTP     *http.Client
	Token    string
	Cabecera map[string]string
	// Reintentos: si no es nil, las peticiones pasan por él.
	Reintentos *httpreintentos.Cliente
}

// Respuesta con estado, cabeceras y cuerpo crudo ya leído.
type Respuesta struct {
	Estado   int
	Cabecera http.Header
	Cuerpo   []byte
}

// ErrorHTTP cuando el estado no es 2xx; trae el cuerpo para diagnosticar.
type ErrorHTTP struct {
	Estado int
	Cuerpo string
}

func (e *ErrorHTTP) Error() string {
	c := e.Cuerpo
	if len(c) > 300 {
		c = c[:300] + "…"
	}
	return fmt.Sprintf("rest: estado %d: %s", e.Estado, c)
}

// Pedir hace la petición: cuerpo se serializa a JSON si no es nil, []byte ni
// io.Reader; salida, si no es nil, recibe el JSON de respuesta.
func (c *Cliente) Pedir(ctx context.Context, metodo, ruta string, query url.Values, cuerpo, salida any) (*Respuesta, error) {
	u := strings.TrimSuffix(c.Base, "/") + "/" + strings.TrimPrefix(ruta, "/")
	if strings.HasPrefix(ruta, "http://") || strings.HasPrefix(ruta, "https://") {
		u = ruta
	}
	if len(query) > 0 {
		sep := "?"
		if strings.Contains(u, "?") {
			sep = "&"
		}
		u += sep + query.Encode()
	}
	var lector io.Reader
	esJSON := false
	switch b := cuerpo.(type) {
	case nil:
	case []byte:
		lector = bytes.NewReader(b)
	case io.Reader:
		lector = b
	case string:
		lector = strings.NewReader(b)
	default:
		datos, err := json.Marshal(b)
		if err != nil {
			return nil, err
		}
		lector = bytes.NewReader(datos)
		esJSON = true
	}
	req, err := http.NewRequestWithContext(ctx, metodo, u, lector)
	if err != nil {
		return nil, err
	}
	if esJSON {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	for k, v := range c.Cabecera {
		req.Header.Set(k, v)
	}
	var resp *http.Response
	if c.Reintentos != nil {
		r := *c.Reintentos
		if r.HTTP == nil {
			r.HTTP = c.HTTP
		}
		resp, err = r.Do(req)
	} else {
		hc := c.HTTP
		if hc == nil {
			hc = &http.Client{Timeout: 30 * time.Second}
		}
		resp, err = hc.Do(req)
	}
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	datos, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, err
	}
	out := &Respuesta{Estado: resp.StatusCode, Cabecera: resp.Header, Cuerpo: datos}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return out, &ErrorHTTP{Estado: resp.StatusCode, Cuerpo: string(datos)}
	}
	if salida != nil && len(datos) > 0 {
		if err := json.Unmarshal(datos, salida); err != nil {
			return out, fmt.Errorf("rest: JSON de respuesta ilegible: %w", err)
		}
	}
	return out, nil
}

func (c *Cliente) Get(ctx context.Context, ruta string, query url.Values, salida any) (*Respuesta, error) {
	return c.Pedir(ctx, http.MethodGet, ruta, query, nil, salida)
}
func (c *Cliente) Post(ctx context.Context, ruta string, cuerpo, salida any) (*Respuesta, error) {
	return c.Pedir(ctx, http.MethodPost, ruta, nil, cuerpo, salida)
}
func (c *Cliente) Put(ctx context.Context, ruta string, cuerpo, salida any) (*Respuesta, error) {
	return c.Pedir(ctx, http.MethodPut, ruta, nil, cuerpo, salida)
}
func (c *Cliente) Patch(ctx context.Context, ruta string, cuerpo, salida any) (*Respuesta, error) {
	return c.Pedir(ctx, http.MethodPatch, ruta, nil, cuerpo, salida)
}
func (c *Cliente) Delete(ctx context.Context, ruta string, salida any) (*Respuesta, error) {
	return c.Pedir(ctx, http.MethodDelete, ruta, nil, nil, salida)
}
