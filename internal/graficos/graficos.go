// Package graficos genera gráficos SVG y PNG propios usando solo la
// biblioteca estándar de Go, sin cgo y sin dependencias externas.
//
// Tipos de gráfico: barras agrupadas, líneas, dispersión con recta de
// regresión opcional, histograma y diagrama de caja (SVG); barras,
// líneas y dispersión (PNG rasterizado con image/draw).
//
// La salida es determinista byte a byte para la misma entrada: no hay
// marcas de tiempo, la paleta es una lista fija y todo número se formatea
// con precisión fija.
package graficos

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

// PaletaAccesible es la paleta Okabe–Ito, distinguible con los tipos
// comunes de daltonismo. El orden es fijo (determinismo).
var PaletaAccesible = []string{
	"#0072B2", "#E69F00", "#009E73", "#D55E00",
	"#CC79A7", "#56B4E9", "#B58900", "#000000",
}

// Topes de entrada (integración 0.28): un PNG gigante o una serie
// sin cota reservarían memoria proporcional sin aportar lectura.
const (
	MaxAncho     = 2400
	MaxAlto      = 1800
	MaxSeries    = 12
	MaxPuntos    = 2000 // por serie XY
	MaxBarras    = 500  // categorías
	MaxValores   = 100000
	MaxGrupos    = 60
	MaxPorciones = 60
)

const (
	colorTexto   = "#1A1A1A"
	colorEje     = "#333333"
	colorRejilla = "#D9D9D9"
	colorFondo   = "#FFFFFF"
)

// Punto es un par (x, y).
type Punto struct{ X, Y float64 }

// Serie es una serie de valores sobre categorías (barras) .
type Serie struct {
	Nombre  string
	Valores []float64
}

// SerieXY es una serie de puntos (líneas y dispersión).
type SerieXY struct {
	Nombre string
	Puntos []Punto
}

// Grupo es un conjunto de valores para el diagrama de caja.
type Grupo struct {
	Nombre  string
	Valores []float64
}

// Opciones comunes de presentación. Ancho/Alto <= 0 usan 800×500.
type Opciones struct {
	Titulo  string
	EjeX    string
	EjeY    string
	Ancho   int
	Alto    int
	Leyenda bool // forzar leyenda aunque haya una sola serie
}

func (o Opciones) dims() (int, int, error) {
	w, h := o.Ancho, o.Alto
	if w <= 0 {
		w = 800
	}
	if h <= 0 {
		h = 500
	}
	if w < 200 || h < 160 {
		return 0, 0, errors.New("graficos: dimensiones mínimas 200x160")
	}
	if w > MaxAncho || h > MaxAlto {
		return 0, 0, fmt.Errorf("graficos: dimensiones máximas %dx%d", MaxAncho, MaxAlto)
	}
	return w, h, nil
}

func finito(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func validarValores(nombre string, vs []float64) error {
	if len(vs) > MaxValores {
		return fmt.Errorf("graficos: %s con %d valores (máximo %d)", nombre, len(vs), MaxValores)
	}
	if len(vs) == 0 {
		return fmt.Errorf("graficos: %s sin valores", nombre)
	}
	for _, v := range vs {
		if !finito(v) {
			return fmt.Errorf("graficos: %s contiene un valor no finito", nombre)
		}
	}
	return nil
}

func validarSeriesXY(series []SerieXY) error {
	if len(series) > MaxSeries {
		return fmt.Errorf("graficos: %d series (máximo %d)", len(series), MaxSeries)
	}
	if len(series) == 0 {
		return errors.New("graficos: sin series")
	}
	for _, s := range series {
		if len(s.Puntos) == 0 {
			return fmt.Errorf("graficos: serie %q sin puntos", s.Nombre)
		}
		if len(s.Puntos) > MaxPuntos {
			return fmt.Errorf("graficos: serie %q con %d puntos (máximo %d)", s.Nombre, len(s.Puntos), MaxPuntos)
		}
		for _, p := range s.Puntos {
			if !finito(p.X) || !finito(p.Y) {
				return fmt.Errorf("graficos: serie %q contiene un punto no finito", s.Nombre)
			}
		}
	}
	return nil
}

// EscalaLineal mapea el dominio [d0,d1] al rango [r0,r1].
type EscalaLineal struct{ D0, D1, R0, R1 float64 }

// Mapear convierte un valor del dominio a coordenadas del rango.
func (e EscalaLineal) Mapear(v float64) float64 {
	if e.D1 == e.D0 {
		return (e.R0 + e.R1) / 2
	}
	return e.R0 + (v-e.D0)*(e.R1-e.R0)/(e.D1-e.D0)
}

// TicksBonitos devuelve marcas con paso 1, 2 o 5 por potencia de diez
// que cubren [min, max] con aproximadamente objetivo intervalos.
func TicksBonitos(min, max float64, objetivo int) []float64 {
	if objetivo < 1 {
		objetivo = 5
	}
	if min == max {
		min -= 0.5
		max += 0.5
	}
	if min > max {
		min, max = max, min
	}
	pasoCrudo := (max - min) / float64(objetivo)
	magnitud := math.Pow(10, math.Floor(math.Log10(pasoCrudo)))
	norm := pasoCrudo / magnitud
	var paso float64
	switch {
	case norm < 1.5:
		paso = magnitud
	case norm < 3.5:
		paso = 2 * magnitud
	case norm < 7.5:
		paso = 5 * magnitud
	default:
		paso = 10 * magnitud
	}
	desde := math.Floor(min/paso) * paso
	hasta := math.Ceil(max/paso) * paso
	n := int(math.Round((hasta - desde) / paso))
	ticks := make([]float64, 0, n+1)
	for i := 0; i <= n; i++ {
		ticks = append(ticks, desde+float64(i)*paso)
	}
	return ticks
}

// BinsHistograma reparte valores en bins de igual ancho sobre [min,max].
// Cada bin es [borde[i], borde[i+1]) salvo el último, cerrado. Si
// nBins <= 0 se usa la regla de Sturges. Si todos los valores son
// iguales se crea un único bin [v-0.5, v+0.5].
func BinsHistograma(valores []float64, nBins int) (bordes []float64, conteos []int, err error) {
	if err := validarValores("histograma", valores); err != nil {
		return nil, nil, err
	}
	min, max := valores[0], valores[0]
	for _, v := range valores {
		min = math.Min(min, v)
		max = math.Max(max, v)
	}
	if min == max {
		return []float64{min - 0.5, max + 0.5}, []int{len(valores)}, nil
	}
	if nBins <= 0 {
		nBins = int(math.Ceil(math.Log2(float64(len(valores))))) + 1
	}
	ancho := (max - min) / float64(nBins)
	bordes = make([]float64, nBins+1)
	for i := range bordes {
		bordes[i] = min + float64(i)*ancho
	}
	bordes[nBins] = max
	conteos = make([]int, nBins)
	for _, v := range valores {
		idx := int((v - min) / ancho)
		if idx >= nBins {
			idx = nBins - 1
		}
		conteos[idx]++
	}
	return bordes, conteos, nil
}

// Cuartiles devuelve Q1, mediana y Q3 con interpolación lineal tipo 7
// (la de numpy por defecto): posición p*(n-1) sobre los datos ordenados.
func Cuartiles(valores []float64) (q1, mediana, q3 float64, err error) {
	if err := validarValores("cuartiles", valores); err != nil {
		return 0, 0, 0, err
	}
	s := append([]float64(nil), valores...)
	sort.Float64s(s)
	cuantil := func(p float64) float64 {
		pos := p * float64(len(s)-1)
		bajo := int(math.Floor(pos))
		alto := int(math.Ceil(pos))
		if bajo == alto {
			return s[bajo]
		}
		return s[bajo] + (pos-float64(bajo))*(s[alto]-s[bajo])
	}
	return cuantil(0.25), cuantil(0.5), cuantil(0.75), nil
}

// Resumen de caja de Tukey: cuartiles, bigotes a 1.5·IQR y atípicos.
type Resumen struct {
	Q1, Mediana, Q3 float64
	BigoteInf       float64
	BigoteSup       float64
	Atipicos        []float64
}

// ResumenCaja calcula el resumen de Tukey de un grupo.
func ResumenCaja(valores []float64) (Resumen, error) {
	q1, med, q3, err := Cuartiles(valores)
	if err != nil {
		return Resumen{}, err
	}
	iqr := q3 - q1
	limInf, limSup := q1-1.5*iqr, q3+1.5*iqr
	s := append([]float64(nil), valores...)
	sort.Float64s(s)
	r := Resumen{Q1: q1, Mediana: med, Q3: q3, BigoteInf: s[len(s)-1], BigoteSup: s[0]}
	for _, v := range s {
		if v < limInf || v > limSup {
			r.Atipicos = append(r.Atipicos, v)
		} else {
			r.BigoteInf = math.Min(r.BigoteInf, v)
			r.BigoteSup = math.Max(r.BigoteSup, v)
		}
	}
	if len(r.Atipicos) == len(s) { // IQR=0 y todos fuera: bigotes en la mediana
		r.BigoteInf, r.BigoteSup = med, med
	}
	return r, nil
}

// RegresionLineal ajusta y = pendiente·x + intercepto por mínimos
// cuadrados y devuelve también R².
func RegresionLineal(puntos []Punto) (pendiente, intercepto, r2 float64, err error) {
	if len(puntos) < 2 {
		return 0, 0, 0, errors.New("graficos: regresión necesita al menos 2 puntos")
	}
	var sx, sy float64
	for _, p := range puntos {
		if !finito(p.X) || !finito(p.Y) {
			return 0, 0, 0, errors.New("graficos: punto no finito en regresión")
		}
		sx += p.X
		sy += p.Y
	}
	n := float64(len(puntos))
	mx, my := sx/n, sy/n
	var sxx, sxy, syy float64
	for _, p := range puntos {
		dx, dy := p.X-mx, p.Y-my
		sxx += dx * dx
		sxy += dx * dy
		syy += dy * dy
	}
	if sxx == 0 {
		return 0, 0, 0, errors.New("graficos: regresión indefinida, x constante")
	}
	pendiente = sxy / sxx
	intercepto = my - pendiente*mx
	if syy > 0 {
		r2 = (sxy * sxy) / (sxx * syy)
	} else {
		r2 = 1
	}
	return pendiente, intercepto, r2, nil
}

// dominio con margen del 5 % (o ±0.5 si es degenerado).
func dominio(min, max float64, incluirCero bool) (float64, float64) {
	if incluirCero {
		min = math.Min(min, 0)
		max = math.Max(max, 0)
	}
	if min == max {
		return min - 0.5, max + 0.5
	}
	margen := (max - min) * 0.05
	if incluirCero {
		if min == 0 {
			return 0, max + margen
		}
		if max == 0 {
			return min - margen, 0
		}
	}
	return min - margen, max + margen
}

func colorSerie(i int) string { return PaletaAccesible[i%len(PaletaAccesible)] }

// formato fijo de números de eje: sin ceros sobrantes, determinista.
func fmtNum(v float64) string {
	if v == 0 {
		v = 0 // evita "-0"
	}
	s := fmt.Sprintf("%.4f", v)
	for len(s) > 0 && s[len(s)-1] == '0' {
		s = s[:len(s)-1]
	}
	if len(s) > 0 && s[len(s)-1] == '.' {
		s = s[:len(s)-1]
	}
	if s == "-0" {
		s = "0"
	}
	return s
}

func fmtCoord(v float64) string { return fmt.Sprintf("%.2f", v) }

// validarBarras acota categorías y series de un gráfico de barras.
func validarBarras(etiquetas []string, series []Serie) error {
	if len(etiquetas) > MaxBarras {
		return fmt.Errorf("graficos: %d categorías (máximo %d)", len(etiquetas), MaxBarras)
	}
	if len(series) > MaxSeries {
		return fmt.Errorf("graficos: %d series (máximo %d)", len(series), MaxSeries)
	}
	return nil
}
