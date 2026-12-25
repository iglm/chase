// Paquete httpreintentos: capacidad 91, cliente HTTP con reintentos
// (equivalente acotado de requests/httpx + urllib3.Retry).
// Solo biblioteca estándar.
package httpreintentos

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Cliente reintenta peticiones ante errores de red y códigos transitorios,
// con espera exponencial, jitter y respeto de Retry-After.
type Cliente struct {
	HTTP          *http.Client // nil = http.DefaultClient
	MaxIntentos   int          // total de intentos; <=0 = 3
	EsperaBase    time.Duration
	EsperaMax     time.Duration
	Factor        float64 // <=0 = 2
	Codigos       map[int]bool
	RespetarRetry bool // honrar Retry-After
	// ReintentarNoIdempotentes permite reintentar POST/PATCH (por defecto no,
	// como urllib3: solo métodos idempotentes).
	ReintentarNoIdempotentes bool
	// Dormir y Aleatorio son inyectables para pruebas deterministas.
	Dormir    func(ctx context.Context, d time.Duration) error
	Aleatorio func() float64 // [0,1)
}

func Nuevo() *Cliente {
	return &Cliente{
		MaxIntentos:   3,
		EsperaBase:    500 * time.Millisecond,
		EsperaMax:     30 * time.Second,
		Factor:        2,
		Codigos:       map[int]bool{408: true, 425: true, 429: true, 500: true, 502: true, 503: true, 504: true},
		RespetarRetry: true,
	}
}

func idempotente(m string) bool {
	switch m {
	case http.MethodGet, http.MethodHead, http.MethodPut, http.MethodDelete, http.MethodOptions, http.MethodTrace:
		return true
	}
	return false
}

// Do ejecuta la petición con reintentos. El cuerpo se amortigua en memoria
// (si no trae GetBody) para poder reenviarlo; límite 32 MiB.
func (c *Cliente) Do(req *http.Request) (*http.Response, error) {
	max := c.MaxIntentos
	if max <= 0 {
		max = 3
	}
	base := c.EsperaBase
	if base <= 0 {
		base = 500 * time.Millisecond
	}
	tope := c.EsperaMax
	if tope <= 0 {
		tope = 30 * time.Second
	}
	factor := c.Factor
	if factor <= 0 {
		factor = 2
	}
	codigos := c.Codigos
	if codigos == nil {
		codigos = Nuevo().Codigos
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	if req.Body != nil && req.GetBody == nil {
		datos, err := io.ReadAll(io.LimitReader(req.Body, 32<<20+1))
		req.Body.Close()
		if err != nil {
			return nil, err
		}
		if len(datos) > 32<<20 {
			return nil, fmt.Errorf("httpreintentos: cuerpo mayor de 32 MiB sin GetBody, no reintentable")
		}
		req.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(datos)), nil }
		req.Body, _ = req.GetBody()
		req.ContentLength = int64(len(datos))
	}
	puede := c.ReintentarNoIdempotentes || idempotente(req.Method)
	var ultimoErr error
	for intento := 1; intento <= max; intento++ {
		clon := req
		if intento > 1 {
			clon = req.Clone(req.Context())
			if req.GetBody != nil {
				b, err := req.GetBody()
				if err != nil {
					return nil, err
				}
				clon.Body = b
			}
		}
		resp, err := hc.Do(clon)
		if err == nil && !codigos[resp.StatusCode] {
			return resp, nil
		}
		if err == nil && intento == max {
			return resp, nil // se devuelve la última respuesta, no un error inventado
		}
		if !puede || intento == max {
			if err != nil {
				return nil, err
			}
			return resp, nil
		}
		espera := time.Duration(float64(base) * pow(factor, intento-1))
		if espera > tope {
			espera = tope
		}
		if err == nil {
			if c.RespetarRetry {
				if ra, ok := retryAfter(resp.Header.Get("Retry-After"), time.Now()); ok {
					espera = ra
					if espera > tope {
						espera = tope
					}
				}
			}
			io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
			resp.Body.Close()
		} else {
			ultimoErr = err
		}
		// Jitter completo: espera/2 + aleatorio*espera/2.
		ale := rand.Float64
		if c.Aleatorio != nil {
			ale = c.Aleatorio
		}
		espera = espera/2 + time.Duration(ale()*float64(espera/2))
		if err := c.dormir(req.Context(), espera); err != nil {
			if ultimoErr != nil {
				return nil, ultimoErr
			}
			return nil, err
		}
	}
	return nil, ultimoErr
}

func pow(f float64, n int) float64 {
	r := 1.0
	for i := 0; i < n; i++ {
		r *= f
	}
	return r
}

func (c *Cliente) dormir(ctx context.Context, d time.Duration) error {
	if c.Dormir != nil {
		return c.Dormir(ctx, d)
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// retryAfter interpreta segundos o fecha HTTP.
func retryAfter(v string, ahora time.Time) (time.Duration, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, false
	}
	if s, err := strconv.Atoi(v); err == nil {
		if s < 0 {
			return 0, false
		}
		return time.Duration(s) * time.Second, true
	}
	if t, err := http.ParseTime(v); err == nil {
		d := t.Sub(ahora)
		if d < 0 {
			d = 0
		}
		return d, true
	}
	return 0, false
}

// Get es un atajo con contexto.
func (c *Cliente) Get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	return c.Do(req)
}
