// Paquete sitemaps: capacidad 93, lectura de sitemaps XML (urlset e índice,
// con gzip) equivalente acotado de ultimate-sitemap-parser.
package sitemaps

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Entrada es una URL del sitemap.
type Entrada struct {
	Loc        string
	UltimaMod  time.Time // cero si no viene o no se entiende
	ModTexto   string
	Frecuencia string
	Prioridad  float64 // -1 si no viene
	Imagenes   []string
}

// Indice es una entrada de sitemapindex.
type Indice struct {
	Loc       string
	UltimaMod time.Time
}

// Resultado de analizar un documento.
type Resultado struct {
	URLs    []Entrada
	Indices []Indice
}

// Analizar lee un urlset o un sitemapindex, en claro o gzip (por magic bytes).
func Analizar(r io.Reader) (*Resultado, error) {
	br := bufio.NewReader(r)
	if magic, err := br.Peek(2); err == nil && magic[0] == 0x1f && magic[1] == 0x8b {
		gz, err := gzip.NewReader(br)
		if err != nil {
			return nil, err
		}
		defer gz.Close()
		return analizarXML(gz)
	}
	return analizarXML(br)
}

func analizarXML(r io.Reader) (*Resultado, error) {
	dec := xml.NewDecoder(r)
	res := &Resultado{}
	var actual *Entrada
	var indice *Indice
	var campo string
	var texto strings.Builder
	enImagen := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "url":
				actual = &Entrada{Prioridad: -1}
			case "sitemap":
				indice = &Indice{}
			case "image":
				enImagen = true
			default:
				campo = t.Name.Local
				texto.Reset()
			}
		case xml.CharData:
			texto.Write(t)
		case xml.EndElement:
			v := strings.TrimSpace(texto.String())
			switch t.Name.Local {
			case "url":
				if actual != nil && actual.Loc != "" {
					res.URLs = append(res.URLs, *actual)
				}
				actual = nil
			case "sitemap":
				if indice != nil && indice.Loc != "" {
					res.Indices = append(res.Indices, *indice)
				}
				indice = nil
			case "image":
				enImagen = false
			default:
				if campo != t.Name.Local {
					break
				}
				switch {
				case actual != nil && enImagen && campo == "loc":
					actual.Imagenes = append(actual.Imagenes, v)
				case actual != nil:
					switch campo {
					case "loc":
						actual.Loc = v
					case "lastmod":
						actual.ModTexto = v
						actual.UltimaMod = fecha(v)
					case "changefreq":
						actual.Frecuencia = v
					case "priority":
						if f, err := strconv.ParseFloat(v, 64); err == nil {
							actual.Prioridad = f
						}
					}
				case indice != nil:
					switch campo {
					case "loc":
						indice.Loc = v
					case "lastmod":
						indice.UltimaMod = fecha(v)
					}
				}
				campo = ""
			}
		}
	}
	return res, nil
}

func fecha(v string) time.Time {
	for _, f := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02"} {
		if t, err := time.Parse(f, v); err == nil {
			return t
		}
	}
	return time.Time{}
}

// Descargar obtiene un sitemap y, si es índice, sigue los hijos hasta
// maxURLs o profundidad 3, sin revisitar.
func Descargar(ctx context.Context, hc *http.Client, url string, maxURLs int) ([]Entrada, error) {
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	if maxURLs <= 0 {
		maxURLs = 50000
	}
	vistos := map[string]bool{}
	var out []Entrada
	var bajar func(u string, prof int) error
	bajar = func(u string, prof int) error {
		if vistos[u] || prof > 3 || len(out) >= maxURLs {
			return nil
		}
		vistos[u] = true
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return err
		}
		resp, err := hc.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("sitemaps: %s devolvió %d", u, resp.StatusCode)
		}
		res, err := Analizar(io.LimitReader(resp.Body, 50<<20))
		if err != nil {
			return err
		}
		out = append(out, res.URLs...)
		for _, ix := range res.Indices {
			if err := bajar(ix.Loc, prof+1); err != nil {
				return err
			}
		}
		return nil
	}
	err := bajar(url, 0)
	if len(out) > maxURLs {
		out = out[:maxURLs]
	}
	return out, err
}
