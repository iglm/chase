package graficos

import (
	"errors"
	"fmt"
	"image/color"
	"math"
)

// mezclarColor mezcla fg sobre bg con opacidad alpha en [0, 1].
func mezclarColor(fg, bg color.RGBA, alpha float64) color.RGBA {
	inv := 1 - alpha
	return color.RGBA{
		R: uint8(math.Round(float64(fg.R)*alpha + float64(bg.R)*inv)),
		G: uint8(math.Round(float64(fg.G)*alpha + float64(bg.G)*inv)),
		B: uint8(math.Round(float64(fg.B)*alpha + float64(bg.B)*inv)),
		A: 255,
	}
}

// HistogramaPNG rasteriza el histograma de valores en PNG puro Go (bins<=0: Sturges).
func HistogramaPNG(vals []float64, bins int, op Opciones) ([]byte, error) {
	bordes, conteos, err := BinsHistograma(vals, bins)
	if err != nil {
		return nil, err
	}
	r, err := nuevoRaster(op, nil)
	if err != nil {
		return nil, err
	}
	maxC := 0
	for _, c := range conteos {
		if c > maxC {
			maxC = c
		}
	}
	ticksY, escY := escalaY(r.l, 0, float64(maxC), true)
	escX := EscalaLineal{D0: bordes[0], D1: bordes[len(bordes)-1], R0: r.l.izq, R1: r.l.der}
	r.cabecera(op)
	r.ejes(op, ticksY, escY)
	r.marcasX(TicksBonitos(bordes[0], bordes[len(bordes)-1], 6), escX)
	y0 := escY.Mapear(0)
	cBarra := hexColor(colorSerie(0))
	for i, c := range conteos {
		if c <= 0 {
			continue
		}
		x1, x2 := escX.Mapear(bordes[i]), escX.Mapear(bordes[i+1])
		y := escY.Mapear(float64(c))
		ancho := math.Max(1, x2-x1-1)
		r.rect(x1, y, x1+ancho, y0, cBarra)
	}
	return r.codificar()
}

// CajaPNG rasteriza un diagrama de caja de Tukey por grupo en PNG puro Go.
func CajaPNG(grupos []Grupo, op Opciones) ([]byte, error) {
	if len(grupos) == 0 {
		return nil, errors.New("graficos: caja necesita al menos un grupo")
	}
	if len(grupos) > MaxGrupos {
		return nil, fmt.Errorf("graficos: %d grupos (máximo %d)", len(grupos), MaxGrupos)
	}
	resumenes := make([]Resumen, len(grupos))
	min, max := math.Inf(1), math.Inf(-1)
	for i, g := range grupos {
		res, err := ResumenCaja(g.Valores)
		if err != nil {
			return nil, fmt.Errorf("graficos: grupo %q: %w", g.Nombre, err)
		}
		resumenes[i] = res
		for _, v := range g.Valores {
			min = math.Min(min, v)
			max = math.Max(max, v)
		}
	}
	r, err := nuevoRaster(op, nil)
	if err != nil {
		return nil, err
	}
	ticksY, escY := escalaY(r.l, min, max, false)
	r.cabecera(op)
	r.ejes(op, ticksY, escY)
	cEje := hexColor(colorEje)
	cFondo := hexColor(colorFondo)
	cTexto := hexColor(colorTexto)
	anchoGrupo := (r.l.der - r.l.izq) / float64(len(grupos))
	anchoCaja := math.Min(90, anchoGrupo*0.5)
	for i, g := range grupos {
		res := resumenes[i]
		cx := r.l.izq + (float64(i)+0.5)*anchoGrupo
		x1, x2 := cx-anchoCaja/2, cx+anchoCaja/2
		cBorde := hexColor(colorSerie(i))
		cRelleno := mezclarColor(cBorde, cFondo, 0.55)

		ySup := escY.Mapear(res.BigoteSup)
		yInf := escY.Mapear(res.BigoteInf)
		r.linea(cx, ySup, cx, yInf, cEje, 2)
		for _, yv := range []float64{ySup, yInf} {
			r.linea(cx-anchoCaja/4, yv, cx+anchoCaja/4, yv, cEje, 2)
		}

		yQ3 := escY.Mapear(res.Q3)
		yQ1 := escY.Mapear(res.Q1)
		r.rect(x1, yQ3, x2, yQ1, cRelleno)
		r.linea(x1, yQ3, x2, yQ3, cBorde, 2)
		r.linea(x1, yQ1, x2, yQ1, cBorde, 2)
		r.linea(x1, yQ3, x1, yQ1, cBorde, 2)
		r.linea(x2, yQ3, x2, yQ1, cBorde, 2)

		yMed := escY.Mapear(res.Mediana)
		r.linea(x1, yMed, x2, yMed, cTexto, 3)

		for _, v := range res.Atipicos {
			yv := escY.Mapear(v)
			r.circulo(cx, yv, 4, cBorde)
			r.circulo(cx, yv, 2, cFondo)
		}
		r.textoCentrado(cx, r.l.abajo+8, g.Nombre, 2, cTexto)
	}
	return r.codificar()
}
