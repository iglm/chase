package graficos

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

type rgb struct{ r, g, b int }

func mezclarRGB(a, b rgb, t float64) rgb {
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return rgb{
		r: int(math.Round(float64(a.r) + (float64(b.r)-float64(a.r))*t)),
		g: int(math.Round(float64(a.g) + (float64(b.g)-float64(a.g))*t)),
		b: int(math.Round(float64(a.b) + (float64(b.b)-float64(a.b))*t)),
	}
}

func (c rgb) hex() string {
	return fmt.Sprintf("#%02X%02X%02X", c.r, c.g, c.b)
}

func (c rgb) esOscuro() bool {
	return 0.299*float64(c.r)+0.587*float64(c.g)+0.114*float64(c.b) < 145
}

// Paleta secuencial (azul claro → celeste → azul profundo) y divergente
// (azul Okabe–Ito → blanco → bermellón Okabe–Ito), legibles para daltonismo.
var (
	hmSeqMin = rgb{240, 246, 250}
	hmSeqMid = rgb{86, 180, 233}
	hmSeqMax = rgb{0, 76, 120}

	hmDivNeg = rgb{0, 114, 178}
	hmDivMid = rgb{255, 255, 255}
	hmDivPos = rgb{213, 94, 0}
)

func colorHeatmap(v, minVal, maxVal float64, divergente bool) rgb {
	if divergente {
		lim := math.Max(math.Abs(minVal), math.Abs(maxVal))
		if lim == 0 {
			return hmDivMid
		}
		if v < 0 {
			return mezclarRGB(hmDivMid, hmDivNeg, -v/lim)
		}
		return mezclarRGB(hmDivMid, hmDivPos, v/lim)
	}
	if maxVal == minVal {
		return mezclarRGB(hmSeqMin, hmSeqMax, 0.5)
	}
	t := (v - minVal) / (maxVal - minVal)
	if t <= 0.5 {
		return mezclarRGB(hmSeqMin, hmSeqMid, t*2)
	}
	return mezclarRGB(hmSeqMid, hmSeqMax, (t-0.5)*2)
}

// HeatmapSVG dibuja un mapa de calor SVG puro a partir de una matriz de valores.
// Usa escala divergente centrada en cero cuando hay valores negativos y positivos
// (p. ej. matrices de correlación -1..1), y escala secuencial en el resto de casos.
// Incluye un elemento <title> por celda y una barra de leyenda con mínimo y máximo.
func HeatmapSVG(filas, columnas []string, matriz [][]float64, opts Opciones) (string, error) {
	if len(filas) == 0 || len(columnas) == 0 {
		return "", errors.New("graficos: heatmap necesita filas y columnas")
	}
	if len(matriz) != len(filas) {
		return "", fmt.Errorf("graficos: matriz con %d filas para %d etiquetas de fila", len(matriz), len(filas))
	}
	if len(filas)*len(columnas) > MaxValores {
		return "", fmt.Errorf("graficos: heatmap con %d celdas (máximo %d)", len(filas)*len(columnas), MaxValores)
	}

	minVal, maxVal := math.Inf(1), math.Inf(-1)
	for i, fila := range matriz {
		if len(fila) != len(columnas) {
			return "", fmt.Errorf("graficos: fila %d tiene %d valores para %d columnas", i, len(fila), len(columnas))
		}
		for _, v := range fila {
			if !finito(v) {
				return "", fmt.Errorf("graficos: heatmap contiene un valor no finito en (%d)", i)
			}
			minVal = math.Min(minVal, v)
			maxVal = math.Max(maxVal, v)
		}
	}

	w, h, err := opts.dims()
	if err != nil {
		return "", err
	}

	maxLenFila := 0
	for _, f := range filas {
		if n := len([]rune(f)); n > maxLenFila {
			maxLenFila = n
		}
	}
	maxLenCol := 0
	for _, c := range columnas {
		if n := len([]rune(c)); n > maxLenCol {
			maxLenCol = n
		}
	}

	izq := math.Min(180, math.Max(72, float64(maxLenFila)*7+16))
	if opts.EjeY != "" {
		izq += 18
	}
	der := float64(w) - 86 // espacio para barra de leyenda y etiquetas min/max
	arriba := 28.0
	if opts.Titulo != "" {
		arriba = 48.0
	}
	margenInferior := math.Min(90, math.Max(40, float64(maxLenCol)*5+18))
	if opts.EjeX != "" {
		margenInferior += 20
	}
	abajo := float64(h) - margenInferior

	if der-izq < 50 || abajo-arriba < 50 {
		return "", errors.New("graficos: área de trazado demasiado pequeña")
	}

	divergente := minVal < 0 && maxVal > 0
	var b strings.Builder

	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" font-family="sans-serif">`+"\n", w, h, w, h)
	fmt.Fprintf(&b, "<title>%s</title>\n<desc>%s</desc>\n", esc(opts.Titulo),
		esc(fmt.Sprintf("Mapa de calor: %d filas, %d columnas, rango %s a %s", len(filas), len(columnas), fmtNum(minVal), fmtNum(maxVal))))

	// Gradiente para la barra de leyenda (de abajo hacia arriba: min → max).
	b.WriteString("<defs>\n")
	b.WriteString(`<linearGradient id="escala-heatmap" x1="0" y1="1" x2="0" y2="0">` + "\n")
	if divergente {
		fmt.Fprintf(&b, `<stop offset="0%%" stop-color="%s"/>`+"\n", hmDivNeg.hex())
		fmt.Fprintf(&b, `<stop offset="50%%" stop-color="%s"/>`+"\n", hmDivMid.hex())
		fmt.Fprintf(&b, `<stop offset="100%%" stop-color="%s"/>`+"\n", hmDivPos.hex())
	} else {
		fmt.Fprintf(&b, `<stop offset="0%%" stop-color="%s"/>`+"\n", hmSeqMin.hex())
		fmt.Fprintf(&b, `<stop offset="50%%" stop-color="%s"/>`+"\n", hmSeqMid.hex())
		fmt.Fprintf(&b, `<stop offset="100%%" stop-color="%s"/>`+"\n", hmSeqMax.hex())
	}
	b.WriteString("</linearGradient>\n</defs>\n")

	fmt.Fprintf(&b, `<rect class="fondo" x="0" y="0" width="%d" height="%d" fill="%s"/>`+"\n", w, h, colorFondo)
	if opts.Titulo != "" {
		fmt.Fprintf(&b, `<text class="titulo" x="%s" y="28" text-anchor="middle" font-size="17" font-weight="bold" fill="%s">%s</text>`+"\n",
			fmtCoord(float64(w)/2), colorTexto, esc(opts.Titulo))
	}

	anchoCelda := (der - izq) / float64(len(columnas))
	altoCelda := (abajo - arriba) / float64(len(filas))
	mostrarTextoCelda := anchoCelda >= 34 && altoCelda >= 20

	for i, fila := range matriz {
		y := arriba + float64(i)*altoCelda
		for j, v := range fila {
			x := izq + float64(j)*anchoCelda
			col := colorHeatmap(v, minVal, maxVal, divergente)
			fmt.Fprintf(&b, `<rect class="celda" x="%s" y="%s" width="%s" height="%s" fill="%s" stroke="%s" stroke-width="1"><title>%s × %s: %s</title></rect>`+"\n",
				fmtCoord(x), fmtCoord(y), fmtCoord(anchoCelda), fmtCoord(altoCelda),
				col.hex(), colorFondo, esc(filas[i]), esc(columnas[j]), esc(fmtNum(v)))
			if mostrarTextoCelda {
				tc := colorTexto
				if col.esOscuro() {
					tc = "#FFFFFF"
				}
				fmt.Fprintf(&b, `<text class="celda-valor" x="%s" y="%s" text-anchor="middle" font-size="11" fill="%s">%s</text>`+"\n",
					fmtCoord(x+anchoCelda/2), fmtCoord(y+altoCelda/2+4), tc, esc(fmtNum(v)))
			}
		}
		fmt.Fprintf(&b, `<text class="etiqueta-fila" x="%s" y="%s" text-anchor="end" font-size="11" fill="%s">%s</text>`+"\n",
			fmtCoord(izq-8), fmtCoord(y+altoCelda/2+4), colorTexto, esc(filas[i]))
	}

	for j, nombre := range columnas {
		x := izq + (float64(j)+0.5)*anchoCelda
		fmt.Fprintf(&b, `<text class="etiqueta-columna" x="%s" y="%s" text-anchor="middle" font-size="11" fill="%s">%s</text>`+"\n",
			fmtCoord(x), fmtCoord(abajo+16), colorTexto, esc(nombre))
	}

	// Ejes descriptivos opcionales.
	if opts.EjeY != "" {
		cy := (arriba + abajo) / 2
		fmt.Fprintf(&b, `<text class="etiqueta-y" x="18" y="%s" text-anchor="middle" font-size="13" fill="%s" transform="rotate(-90 18 %s)">%s</text>`+"\n",
			fmtCoord(cy), colorTexto, fmtCoord(cy), esc(opts.EjeY))
	}
	if opts.EjeX != "" {
		fmt.Fprintf(&b, `<text class="etiqueta-x" x="%s" y="%s" text-anchor="middle" font-size="13" fill="%s">%s</text>`+"\n",
			fmtCoord((izq+der)/2), fmtCoord(float64(h)-10), colorTexto, esc(opts.EjeX))
	}

	// Leyenda de escala con mínimo y máximo (y 0 si es divergente).
	lx := der + 18
	lw := 16.0
	lh := abajo - arriba
	fmt.Fprintf(&b, `<rect class="leyenda-barra" x="%s" y="%s" width="%s" height="%s" fill="url(#escala-heatmap)" stroke="%s" stroke-width="1"/>`+"\n",
		fmtCoord(lx), fmtCoord(arriba), fmtCoord(lw), fmtCoord(lh), colorEje)
	tx := lx + lw + 6
	labelMin, labelMax := fmtNum(minVal), fmtNum(maxVal)
	if divergente {
		lim := math.Max(math.Abs(minVal), math.Abs(maxVal))
		labelMin, labelMax = fmtNum(-lim), fmtNum(lim)
		fmt.Fprintf(&b, `<text class="leyenda-cero" x="%s" y="%s" font-size="11" fill="%s">0</text>`+"\n",
			fmtCoord(tx), fmtCoord(arriba+lh/2+4), colorTexto)
	}
	fmt.Fprintf(&b, `<text class="leyenda-max" x="%s" y="%s" font-size="11" fill="%s">%s</text>`+"\n",
		fmtCoord(tx), fmtCoord(arriba+10), colorTexto, esc(labelMax))
	fmt.Fprintf(&b, `<text class="leyenda-min" x="%s" y="%s" font-size="11" fill="%s">%s</text>`+"\n",
		fmtCoord(tx), fmtCoord(abajo), colorTexto, esc(labelMin))

	b.WriteString("</svg>\n")
	return b.String(), nil
}
