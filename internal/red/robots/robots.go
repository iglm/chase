// Paquete robots: capacidad 94, robots.txt según RFC 9309
// (equivalente de protego; más completo que urllib.robotparser, que no
// honra Allow ni comodines: divergencia declarada y probada).
package robots

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type regla struct {
	permitir bool
	patron   string
}

type grupo struct {
	agentes []string
	reglas  []regla
	espera  time.Duration
	tieneEs bool
}

// Reglas es un robots.txt analizado.
type Reglas struct {
	grupos   []grupo
	Sitemaps []string
}

// Analizar lee un robots.txt.
func Analizar(r io.Reader) (*Reglas, error) {
	out := &Reglas{}
	var actual *grupo
	trasReglas := false
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		linea := sc.Text()
		if i := strings.Index(linea, "#"); i >= 0 {
			linea = linea[:i]
		}
		linea = strings.TrimSpace(linea)
		if linea == "" {
			continue
		}
		clave, valor, ok := strings.Cut(linea, ":")
		if !ok {
			continue
		}
		clave = strings.ToLower(strings.TrimSpace(clave))
		valor = strings.TrimSpace(valor)
		switch clave {
		case "user-agent":
			if actual == nil || trasReglas {
				out.grupos = append(out.grupos, grupo{})
				actual = &out.grupos[len(out.grupos)-1]
				trasReglas = false
			}
			actual.agentes = append(actual.agentes, strings.ToLower(valor))
		case "allow", "disallow":
			if actual == nil || valor == "" {
				continue // Disallow vacío = permitir todo
			}
			actual.reglas = append(actual.reglas, regla{clave == "allow", valor})
			trasReglas = true
		case "crawl-delay":
			if actual == nil {
				continue
			}
			if s, err := strconv.ParseFloat(valor, 64); err == nil {
				actual.espera = time.Duration(s * float64(time.Second))
				actual.tieneEs = true
			}
			trasReglas = true
		case "sitemap":
			out.Sitemaps = append(out.Sitemaps, valor)
		}
	}
	return out, sc.Err()
}

// grupoPara elige el grupo más específico: coincidencia de token de producto
// más larga; "*" solo si ningún grupo específico coincide (RFC 9309 §2.2.1).
func (r *Reglas) grupoPara(ua string) *grupo {
	ua = strings.ToLower(ua)
	var mejor *grupo
	mejorLen := -1
	var comodin *grupo
	for i := range r.grupos {
		g := &r.grupos[i]
		for _, a := range g.agentes {
			if a == "*" {
				if comodin == nil {
					comodin = g
				}
				continue
			}
			if strings.Contains(ua, a) && len(a) > mejorLen {
				mejor, mejorLen = g, len(a)
			}
		}
	}
	if mejor != nil {
		return mejor
	}
	return comodin
}

// Permitido dice si el agente puede visitar la ruta (con query si la hay).
// Gana la regla coincidente más larga; en empate, Allow (RFC 9309 §2.2.2).
func (r *Reglas) Permitido(ua, ruta string) bool {
	if ruta == "" {
		ruta = "/"
	}
	g := r.grupoPara(ua)
	if g == nil {
		return true
	}
	mejorLen := -1
	permitido := true
	for _, rg := range g.reglas {
		if coincide(rg.patron, ruta) {
			l := len(strings.TrimSuffix(rg.patron, "$"))
			if l > mejorLen || (l == mejorLen && rg.permitir) {
				mejorLen, permitido = l, rg.permitir
			}
		}
	}
	return permitido
}

// Espera devuelve el Crawl-delay del grupo aplicable (0 si no hay).
func (r *Reglas) Espera(ua string) time.Duration {
	g := r.grupoPara(ua)
	if g == nil || !g.tieneEs {
		return 0
	}
	return g.espera
}

// coincide aplica el patrón RFC 9309: prefijo con "*" comodín y "$" final.
func coincide(patron, ruta string) bool {
	anclado := strings.HasSuffix(patron, "$")
	patron = strings.TrimSuffix(patron, "$")
	partes := strings.Split(patron, "*")
	pos := 0
	for i, p := range partes {
		if p == "" {
			continue
		}
		if i == 0 {
			if !strings.HasPrefix(ruta, p) {
				return false
			}
			pos = len(p)
			continue
		}
		j := strings.Index(ruta[pos:], p)
		if j < 0 {
			return false
		}
		pos += j + len(p)
	}
	if anclado {
		ultima := partes[len(partes)-1]
		if ultima != "" {
			return strings.HasSuffix(ruta, ultima) && pos == len(ruta)
		}
		return true
	}
	return true
}

// Descargar obtiene y analiza /robots.txt de un origen (esquema://host).
// Un 404 significa sin restricciones; 5xx, todo prohibido (RFC 9309 §2.3).
func Descargar(ctx context.Context, hc *http.Client, origen string) (*Reglas, error) {
	u, err := url.Parse(origen)
	if err != nil {
		return nil, err
	}
	u.Path, u.RawQuery, u.Fragment = "/robots.txt", "", ""
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return Analizar(io.LimitReader(resp.Body, 500<<10))
	case resp.StatusCode >= 400 && resp.StatusCode < 500:
		return &Reglas{}, nil
	case resp.StatusCode >= 500:
		return Analizar(strings.NewReader("User-agent: *\nDisallow: /\n"))
	default:
		return nil, fmt.Errorf("robots: estado %d", resp.StatusCode)
	}
}
