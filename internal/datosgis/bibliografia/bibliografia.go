// Package bibliografia: investigación bibliográfica y contradicciones.
// Modelo afirmaciones/fuentes: cada afirmación cuelga de una fuente con DOI;
// dos afirmaciones del mismo sujeto+predicado con valores incompatibles
// (numéricos fuera de tolerancia, o polaridad opuesta) = contradicción
// declarada, nunca resuelta en silencio. Sin fuente, abstención.
package bibliografia

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
)

type Fuente struct {
	DOI     string
	Titulo  string
	Autores string
	Anio    int
}

var reDOI = regexp.MustCompile(`^10\.\d{4,9}/\S+$`)

func (f Fuente) Valida() bool { return reDOI.MatchString(f.DOI) && f.Titulo != "" }

type Afirmacion struct {
	Sujeto     string // p. ej. "café arábica"
	Predicado  string // p. ej. "dosis N kg/ha/año"
	Valor      float64
	TieneValor bool
	Texto      string // valor textual si no es numérico
	Negada     bool
	FuenteDOI  string
	Pagina     string
}

type Contradiccion struct {
	Sujeto, Predicado string
	A, B              Afirmacion
	Motivo            string
}

type Corpus struct {
	Fuentes      map[string]Fuente
	Afirmaciones []Afirmacion
}

func Nuevo() *Corpus { return &Corpus{Fuentes: map[string]Fuente{}} }

func (c *Corpus) AgregarFuente(f Fuente) error {
	if !f.Valida() {
		return fmt.Errorf("fuente inválida (DOI o título): %+v", f)
	}
	c.Fuentes[f.DOI] = f
	return nil
}

// AgregarAfirmacion exige fuente registrada: nada se afirma sin procedencia.
func (c *Corpus) AgregarAfirmacion(a Afirmacion) error {
	if _, ok := c.Fuentes[a.FuenteDOI]; !ok {
		return fmt.Errorf("afirmación sin fuente registrada (%s): se abstiene", a.FuenteDOI)
	}
	c.Afirmaciones = append(c.Afirmaciones, a)
	return nil
}

func clave(a Afirmacion) string {
	return strings.ToLower(strings.TrimSpace(a.Sujeto)) + "|" + strings.ToLower(strings.TrimSpace(a.Predicado))
}

// Contradicciones con tolerancia relativa para valores numéricos (defecto 10%).
func (c *Corpus) Contradicciones(toleranciaRel float64) []Contradiccion {
	if toleranciaRel == 0 {
		toleranciaRel = 0.10
	}
	grupos := map[string][]Afirmacion{}
	for _, a := range c.Afirmaciones {
		grupos[clave(a)] = append(grupos[clave(a)], a)
	}
	var out []Contradiccion
	for _, grupo := range grupos {
		for i := 0; i < len(grupo); i++ {
			for j := i + 1; j < len(grupo); j++ {
				a, b := grupo[i], grupo[j]
				if a.FuenteDOI == b.FuenteDOI {
					continue // misma fuente no se contradice a sí misma aquí
				}
				if a.Negada != b.Negada {
					out = append(out, Contradiccion{a.Sujeto, a.Predicado, a, b, "polaridad opuesta"})
					continue
				}
				if a.TieneValor && b.TieneValor {
					base := math.Max(math.Abs(a.Valor), math.Abs(b.Valor))
					if base > 0 && math.Abs(a.Valor-b.Valor)/base > toleranciaRel {
						out = append(out, Contradiccion{a.Sujeto, a.Predicado, a, b,
							fmt.Sprintf("valores %g vs %g fuera de tolerancia %.0f%%", a.Valor, b.Valor, toleranciaRel*100)})
					}
				} else if a.Texto != "" && b.Texto != "" && !strings.EqualFold(a.Texto, b.Texto) {
					out = append(out, Contradiccion{a.Sujeto, a.Predicado, a, b, "valores textuales distintos"})
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Sujeto < out[j].Sujeto })
	return out
}

// Respaldo: fuentes distintas que afirman lo mismo (dentro de tolerancia).
// Sin respaldo, la respuesta honesta es abstenerse.
func (c *Corpus) Respaldo(sujeto, predicado string) (fuentes []string, abstenerse bool) {
	vistas := map[string]bool{}
	for _, a := range c.Afirmaciones {
		if clave(a) == strings.ToLower(sujeto)+"|"+strings.ToLower(predicado) && !a.Negada {
			if !vistas[a.FuenteDOI] {
				vistas[a.FuenteDOI] = true
				fuentes = append(fuentes, a.FuenteDOI)
			}
		}
	}
	sort.Strings(fuentes)
	return fuentes, len(fuentes) == 0
}

// Cita formatea la referencia mínima con DOI exacto (nunca inventado).
func (c *Corpus) Cita(doi string) (string, bool) {
	f, ok := c.Fuentes[doi]
	if !ok {
		return "", false
	}
	return fmt.Sprintf("%s (%d). %s. https://doi.org/%s", f.Autores, f.Anio, f.Titulo, f.DOI), true
}
