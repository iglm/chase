// Paquete velocidad: capacidad 97, velocidad de red limitada contra un
// extremo propio (sin depender de speedtest.net): mide descarga, subida y
// latencia HTTP contra una URL dada, y trae los handlers del extremo.
package velocidad

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Medida de una transferencia.
type Medida struct {
	Bytes    int64
	Duracion time.Duration
	Mbps     float64
}

func medida(bytes int64, d time.Duration) Medida {
	m := Medida{Bytes: bytes, Duracion: d}
	if d > 0 {
		m.Mbps = float64(bytes) * 8 / d.Seconds() / 1e6
	}
	return m
}

// Descarga baja la URL entera contando bytes (tope maxBytes, 0 = 256 MiB).
func Descarga(ctx context.Context, hc *http.Client, url string, maxBytes int64) (Medida, error) {
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	if maxBytes <= 0 {
		maxBytes = 256 << 20
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Medida{}, err
	}
	inicio := time.Now()
	resp, err := hc.Do(req)
	if err != nil {
		return Medida{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Medida{}, fmt.Errorf("velocidad: descarga devolvió %d", resp.StatusCode)
	}
	n, err := io.Copy(io.Discard, io.LimitReader(resp.Body, maxBytes))
	return medida(n, time.Since(inicio)), err
}

// Subida envía n bytes aleatorios (no compresibles) por POST.
func Subida(ctx context.Context, hc *http.Client, url string, n int64) (Medida, error) {
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, io.LimitReader(rand.Reader, n))
	if err != nil {
		return Medida{}, err
	}
	req.ContentLength = n
	req.Header.Set("Content-Type", "application/octet-stream")
	inicio := time.Now()
	resp, err := hc.Do(req)
	if err != nil {
		return Medida{}, err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Medida{}, fmt.Errorf("velocidad: subida devolvió %d", resp.StatusCode)
	}
	return medida(n, time.Since(inicio)), nil
}

// Latencia hace n GET (HEAD si se pide) y devuelve mínimo y promedio.
func Latencia(ctx context.Context, hc *http.Client, url string, n int) (minimo, promedio time.Duration, err error) {
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	if n <= 0 {
		n = 5
	}
	var suma time.Duration
	for i := 0; i < n; i++ {
		req, e := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
		if e != nil {
			return 0, 0, e
		}
		inicio := time.Now()
		resp, e := hc.Do(req)
		if e != nil {
			return 0, 0, e
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		d := time.Since(inicio)
		suma += d
		if minimo == 0 || d < minimo {
			minimo = d
		}
	}
	return minimo, suma / time.Duration(n), nil
}

// HandlerDescarga sirve n bytes aleatorios: el extremo propio de medición.
func HandlerDescarga(n int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", fmt.Sprint(n))
		if r.Method == http.MethodHead {
			return
		}
		io.Copy(w, io.LimitReader(rand.Reader, n))
	}
}

// HandlerSubida consume el cuerpo y responde cuántos bytes llegaron.
func HandlerSubida() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		n, _ := io.Copy(io.Discard, r.Body)
		fmt.Fprintf(w, "%d", n)
	}
}
