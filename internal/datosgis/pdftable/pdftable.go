// Package pdftable: tablas PDF a CSV por geometría sobre texto posicionado
// (idea pdfplumber/Camelot, implementación propia). La extracción del texto
// posicionado del PDF es de la capa PDF existente; aquí entra []Palabra con
// coordenadas y salen filas/columnas: agrupación por Y (tolerancia), columnas
// por huecos X o por líneas de regla verticales, CSV con escape.
package pdftable

import (
	"encoding/csv"
	"sort"
	"strconv"
	"strings"
)

type Palabra struct {
	Texto               string
	X0, X1, Top, Bottom float64 // origen arriba-izquierda, como pdfplumber
}

type Opciones struct {
	ToleranciaY  float64   // defecto 3
	HuecoColumna float64   // hueco X mínimo para nueva columna, defecto 12
	LineasX      []float64 // reglas verticales: si hay, mandan sobre huecos
}

type Tabla struct {
	Filas [][]string
}

// Extraer agrupa palabras en filas (Y) y columnas (huecos X o reglas).
func Extraer(palabras []Palabra, op Opciones) Tabla {
	if op.ToleranciaY == 0 {
		op.ToleranciaY = 3
	}
	if op.HuecoColumna == 0 {
		op.HuecoColumna = 12
	}
	if len(palabras) == 0 {
		return Tabla{}
	}
	ordenadas := append([]Palabra(nil), palabras...)
	sort.Slice(ordenadas, func(i, j int) bool {
		if ordenadas[i].Top != ordenadas[j].Top {
			return ordenadas[i].Top < ordenadas[j].Top
		}
		return ordenadas[i].X0 < ordenadas[j].X0
	})
	// filas por cercanía de Top al ancla de la fila
	var filas [][]Palabra
	for _, p := range ordenadas {
		puesta := false
		if len(filas) > 0 {
			ancla := filas[len(filas)-1][0].Top
			if p.Top-ancla <= op.ToleranciaY {
				filas[len(filas)-1] = append(filas[len(filas)-1], p)
				puesta = true
			}
		}
		if !puesta {
			filas = append(filas, []Palabra{p})
		}
	}
	// columnas: centros X de todas las palabras agrupados por hueco, o reglas
	var bordes []float64 // límites izquierdos de cada columna
	if len(op.LineasX) > 0 {
		bordes = append([]float64(nil), op.LineasX...)
		sort.Float64s(bordes)
	} else {
		var inicios []float64
		for _, p := range ordenadas {
			inicios = append(inicios, p.X0)
		}
		sort.Float64s(inicios)
		for _, x := range inicios {
			if len(bordes) == 0 || x-bordes[len(bordes)-1] > op.HuecoColumna {
				bordes = append(bordes, x)
			}
		}
	}
	colDe := func(p Palabra) int {
		centro := (p.X0 + p.X1) / 2
		col := 0
		for i, b := range bordes {
			if centro >= b-op.HuecoColumna/2 {
				col = i
			}
		}
		return col
	}
	// Con reglas, las columnas son los intervalos entre reglas: descartar la
	// primera si es el borde izquierdo exterior y hay palabras a su derecha.
	ncols := len(bordes)
	if len(op.LineasX) > 0 && ncols > 1 {
		// bordes = reglas; columnas = intervalos; colDe ya mapea a regla previa
		ncols = len(bordes) - 1
		if ncols < 1 {
			ncols = 1
		}
	}
	var out [][]string
	for _, fila := range filas {
		sort.Slice(fila, func(i, j int) bool { return fila[i].X0 < fila[j].X0 })
		celdas := make([][]string, ncols)
		for _, p := range fila {
			c := colDe(p)
			if len(op.LineasX) > 0 {
				// intervalo: nº de reglas a la izquierda del centro, menos 1
				centro := (p.X0 + p.X1) / 2
				c = -1
				for i, b := range bordes {
					if centro > b {
						c = i
					}
				}
				if c >= ncols {
					c = ncols - 1
				}
				if c < 0 {
					c = 0
				}
			}
			if c >= ncols {
				c = ncols - 1
			}
			celdas[c] = append(celdas[c], p.Texto)
		}
		filaTxt := make([]string, ncols)
		for i, partes := range celdas {
			filaTxt[i] = strings.Join(partes, " ")
		}
		out = append(out, filaTxt)
	}
	return Tabla{Filas: out}
}

func (t Tabla) CSV() string {
	var b strings.Builder
	w := csv.NewWriter(&b)
	for _, f := range t.Filas {
		_ = w.Write(f)
	}
	w.Flush()
	return b.String()
}

// NumeroES parsea números en formato español/colombiano: 1.234,56 / 12,5 / 1.234
func NumeroES(s string) (float64, bool) {
	s = strings.TrimSpace(strings.ReplaceAll(s, " ", ""))
	s = strings.TrimSuffix(s, "%")
	if s == "" {
		return 0, false
	}
	if strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.Replace(s, ",", ".", 1)
	} else if strings.Count(s, ".") > 1 || (strings.Contains(s, ".") && len(s)-strings.Index(s, ".") == 4) {
		// 1.234 o 1.234.567 = miles
		s = strings.ReplaceAll(s, ".", "")
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil
}

// EsEncabezado: primera fila mayormente no numérica y segunda con números.
func (t Tabla) EsEncabezado() bool {
	if len(t.Filas) < 2 {
		return false
	}
	noNum, num := 0, 0
	for _, c := range t.Filas[0] {
		if _, ok := NumeroES(c); !ok && c != "" {
			noNum++
		}
	}
	for _, c := range t.Filas[1] {
		if _, ok := NumeroES(c); ok {
			num++
		}
	}
	return noNum > 0 && num > 0
}
