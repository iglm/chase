// Package evaluacion: evaluación continua y regresión. Cada corrección
// del usuario se vuelve un caso; la suite corre contra una función bajo
// prueba y compara con la línea base: una regresión es un caso que pasaba
// y ahora falla. Nada se rompe en silencio.
package evaluacion

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// Caso de regresión: entrada, expectativa y origen (la corrección).
type Caso struct {
	ID         string   `json:"id"`
	Entrada    string   `json:"entrada"`
	Contiene   []string `json:"contiene,omitempty"` // substrings exigidos
	NoContiene []string `json:"no_contiene,omitempty"`
	Exacto     string   `json:"exacto,omitempty"`
	Origen     string   `json:"origen"` // p.ej. "corrección de Lucas 2026-12-20"
}

// Suite de casos persistible en JSON.
type Suite struct {
	Casos []Caso `json:"casos"`
}

// Agregar añade o reemplaza por ID.
func (s *Suite) Agregar(c Caso) {
	for i := range s.Casos {
		if s.Casos[i].ID == c.ID {
			s.Casos[i] = c
			return
		}
	}
	s.Casos = append(s.Casos, c)
}

// Guardar/Cargar en disco.
func (s Suite) Guardar(ruta string) error {
	raw, err := json.MarshalIndent(s, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(ruta, raw, 0o644)
}
func Cargar(ruta string) (Suite, error) {
	raw, err := os.ReadFile(ruta)
	if err != nil {
		return Suite{}, err
	}
	var s Suite
	err = json.Unmarshal(raw, &s)
	return s, err
}

// Resultado por caso e informe.
type Resultado struct {
	CasoID string
	Pasa   bool
	Salida string
	Fallo  string
}
type Informe struct {
	Resultados   []Resultado
	Pasan, Total int
	// Regresiones: pasaban en la línea base y ahora fallan.
	Regresiones []string
	// Mejoras: fallaban en la línea base y ahora pasan.
	Mejoras []string
}

// Correr ejecuta la función bajo prueba sobre cada caso y compara con la
// línea base (mapa id->pasaba; nil = sin comparación).
func (s Suite) Correr(fn func(entrada string) (string, error), base map[string]bool) Informe {
	inf := Informe{Total: len(s.Casos)}
	for _, c := range s.Casos {
		r := Resultado{CasoID: c.ID, Pasa: true}
		salida, err := fn(c.Entrada)
		r.Salida = salida
		switch {
		case err != nil:
			r.Pasa, r.Fallo = false, "error: "+err.Error()
		case c.Exacto != "" && salida != c.Exacto:
			r.Pasa, r.Fallo = false, fmt.Sprintf("exacto: %q != %q", salida, c.Exacto)
		default:
			for _, sub := range c.Contiene {
				if !strings.Contains(salida, sub) {
					r.Pasa, r.Fallo = false, "falta: "+sub
				}
			}
			for _, sub := range c.NoContiene {
				if strings.Contains(salida, sub) {
					r.Pasa, r.Fallo = false, "sobra: "+sub
				}
			}
		}
		if r.Pasa {
			inf.Pasan++
		}
		if base != nil {
			if antes, ok := base[c.ID]; ok && antes && !r.Pasa {
				inf.Regresiones = append(inf.Regresiones, c.ID)
			}
			if antes, ok := base[c.ID]; ok && !antes && r.Pasa {
				inf.Mejoras = append(inf.Mejoras, c.ID)
			}
		}
		inf.Resultados = append(inf.Resultados, r)
	}
	sort.Strings(inf.Regresiones)
	sort.Strings(inf.Mejoras)
	return inf
}

// LineaBase extrae el mapa id->pasaba para la próxima corrida.
func (inf Informe) LineaBase() map[string]bool {
	base := map[string]bool{}
	for _, r := range inf.Resultados {
		base[r.CasoID] = r.Pasa
	}
	return base
}
