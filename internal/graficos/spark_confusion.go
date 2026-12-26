package graficos

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// SparklineSVG genera un minigráfico SVG puro (sin ejes) de una serie de
// valores numéricos. Si w <= 0 usa 120; si h <= 0 usa 32. Si color está vacío
// usa el primer color de PaletaAccesible.
func SparklineSVG(vals []float64, w, h int, color string) (string, error) {
	if err := validarValores("sparkline", vals); err != nil {
		return "", err
	}
	if w <= 0 {
		w = 120
	}
	if h <= 0 {
		h = 32
	}
	if w < 16 || h < 8 {
		return "", errors.New("graficos: sparkline con dimensiones mínimas 16x8")
	}
	if w > MaxAncho || h > MaxAlto {
		return "", fmt.Errorf("graficos: dimensiones máximas %dx%d", MaxAncho, MaxAlto)
	}
	color = strings.TrimSpace(color)
	if color == "" {
		color = PaletaAccesible[0]
	}

	minVal, maxVal := vals[0], vals[0]
	for _, v := range vals[1:] {
		minVal = math.Min(minVal, v)
		maxVal = math.Max(maxVal, v)
	}

	padX := math.Min(3.0, float64(w)*0.08)
	padY := math.Min(3.0, float64(h)*0.12)
	escY := EscalaLineal{D0: minVal, D1: maxVal, R0: float64(h) - padY, R1: padY}
	colorEsc := esc(color)

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img">`+"\n", w, h, w, h)
	fmt.Fprintf(&b, "<title>Sparkline</title>\n<desc>%s</desc>\n",
		esc(fmt.Sprintf("Sparkline: %d valores, mínimo %s, máximo %s, último %s",
			len(vals), fmtNum(minVal), fmtNum(maxVal), fmtNum(vals[len(vals)-1]))))

	if len(vals) == 1 {
		cx := float64(w) / 2
		cy := escY.Mapear(vals[0])
		fmt.Fprintf(&b, `<circle class="sparkline-punto" cx="%s" cy="%s" r="2.5" fill="%s"><title>%s</title></circle>`+"\n",
			fmtCoord(cx), fmtCoord(cy), colorEsc, esc(fmtNum(vals[0])))
		b.WriteString("</svg>\n")
		return b.String(), nil
	}

	escX := EscalaLineal{D0: 0, D1: float64(len(vals) - 1), R0: padX, R1: float64(w) - padX}
	var pts strings.Builder
	for i, v := range vals {
		if i > 0 {
			pts.WriteByte(' ')
		}
		fmt.Fprintf(&pts, "%s,%s", fmtCoord(escX.Mapear(float64(i))), fmtCoord(escY.Mapear(v)))
	}
	fmt.Fprintf(&b, `<polyline class="sparkline-linea" points="%s" fill="none" stroke="%s" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>`+"\n",
		pts.String(), colorEsc)

	lastX := escX.Mapear(float64(len(vals) - 1))
	lastY := escY.Mapear(vals[len(vals)-1])
	fmt.Fprintf(&b, `<circle class="sparkline-punto" cx="%s" cy="%s" r="2" fill="%s"><title>%s</title></circle>`+"\n",
		fmtCoord(lastX), fmtCoord(lastY), colorEsc, esc(fmtNum(vals[len(vals)-1])))

	b.WriteString("</svg>\n")
	return b.String(), nil
}

// MatrizConfusionSVG dibuja una matriz de confusión SVG pura a partir de las
// etiquetas de clase y la matriz cuadrada de conteos enteros no negativos
// (filas = clase real, columnas = clase predicha).
func MatrizConfusionSVG(clases []string, matriz [][]int, op Opciones) (string, error) {
	n := len(clases)
	if n == 0 {
		return "", errors.New("graficos: matriz de confusión sin clases")
	}
	if len(matriz) != n {
		return "", fmt.Errorf("graficos: matriz de confusión con %d filas para %d clases", len(matriz), n)
	}
	if n*n > MaxValores {
		return "", fmt.Errorf("graficos: matriz de confusión con %d celdas (máximo %d)", n*n, MaxValores)
	}

	maxVal := 0
	total := 0
	aciertos := 0
	totalesFila := make([]int, n)
	for i, fila := range matriz {
		if len(fila) != n {
			return "", fmt.Errorf("graficos: fila %d de matriz de confusión tiene %d valores para %d clases", i, len(fila), n)
		}
		for j, v := range fila {
			if v < 0 {
				return "", fmt.Errorf("graficos: matriz de confusión contiene valor negativo en (%d, %d)", i, j)
			}
			totalesFila[i] += v
			total += v
			if i == j {
				aciertos += v
			}
			if v > maxVal {
				maxVal = v
			}
		}
	}

	w, h, err := op.dims()
	if err != nil {
		return "", err
	}

	ejeX := op.EjeX
	if ejeX == "" {
		ejeX = "Predicha"
	}
	ejeY := op.EjeY
	if ejeY == "" {
		ejeY = "Real"
	}

	maxLenEtiqueta := 0
	for _, c := range clases {
		if l := len([]rune(c)); l > maxLenEtiqueta {
			maxLenEtiqueta = l
		}
	}

	izq := math.Min(180, math.Max(72, float64(maxLenEtiqueta)*7+16)) + 18
	der := float64(w) - 86
	arriba := 28.0
	if op.Titulo != "" {
		arriba = 48.0
	}
	margenInferior := math.Min(90, math.Max(40, float64(maxLenEtiqueta)*5+18)) + 20
	abajo := float64(h) - margenInferior

	if der-izq < 50 || abajo-arriba < 50 {
		return "", errors.New("graficos: área de trazado demasiado pequeña")
	}

	exactitud := 0.0
	if total > 0 {
		exactitud = 100 * float64(aciertos) / float64(total)
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" font-family="sans-serif">`+"\n", w, h, w, h)
	fmt.Fprintf(&b, "<title>%s</title>\n<desc>%s</desc>\n", esc(op.Titulo),
		esc(fmt.Sprintf("Matriz de confusión: %d clases, %d muestras, exactitud %.1f%% (%d/%d)",
			n, total, exactitud, aciertos, total)))

	b.WriteString("<defs>\n")
	b.WriteString(`<linearGradient id="escala-confusion" x1="0" y1="1" x2="0" y2="0">` + "\n")
	fmt.Fprintf(&b, `<stop offset="0%%" stop-color="%s"/>`+"\n", hmSeqMin.hex())
	fmt.Fprintf(&b, `<stop offset="50%%" stop-color="%s"/>`+"\n", hmSeqMid.hex())
	fmt.Fprintf(&b, `<stop offset="100%%" stop-color="%s"/>`+"\n", hmSeqMax.hex())
	b.WriteString("</linearGradient>\n</defs>\n")

	fmt.Fprintf(&b, `<rect class="fondo" x="0" y="0" width="%d" height="%d" fill="%s"/>`+"\n", w, h, colorFondo)
	if op.Titulo != "" {
		fmt.Fprintf(&b, `<text class="titulo" x="%s" y="28" text-anchor="middle" font-size="17" font-weight="bold" fill="%s">%s</text>`+"\n",
			fmtCoord(float64(w)/2), colorTexto, esc(op.Titulo))
	}

	anchoCelda := (der - izq) / float64(n)
	altoCelda := (abajo - arriba) / float64(n)
	mostrarTextoCelda := anchoCelda >= 30 && altoCelda >= 20

	for i, fila := range matriz {
		y := arriba + float64(i)*altoCelda
		for j, v := range fila {
			x := izq + float64(j)*anchoCelda
			col := colorHeatmap(float64(v), 0, float64(maxVal), false)
			stroke := colorFondo
			strokeWidth := "1"
			claseCelda := "celda"
			if i == j {
				stroke = colorEje
				strokeWidth = "1.5"
				claseCelda = "celda diagonal"
			}
			pct := 0.0
			if totalesFila[i] > 0 {
				pct = 100 * float64(v) / float64(totalesFila[i])
			}
			fmt.Fprintf(&b, `<rect class="%s" x="%s" y="%s" width="%s" height="%s" fill="%s" stroke="%s" stroke-width="%s"><title>%s × %s: %d (%.1f%%)</title></rect>`+"\n",
				claseCelda, fmtCoord(x), fmtCoord(y), fmtCoord(anchoCelda), fmtCoord(altoCelda),
				col.hex(), stroke, strokeWidth, esc(clases[i]), esc(clases[j]), v, pct)
			if mostrarTextoCelda {
				tc := colorTexto
				if col.esOscuro() {
					tc = "#FFFFFF"
				}
				fmt.Fprintf(&b, `<text class="celda-valor" x="%s" y="%s" text-anchor="middle" font-size="11" fill="%s">%d</text>`+"\n",
					fmtCoord(x+anchoCelda/2), fmtCoord(y+altoCelda/2+4), tc, v)
			}
		}
		fmt.Fprintf(&b, `<text class="etiqueta-fila" x="%s" y="%s" text-anchor="end" font-size="11" fill="%s">%s</text>`+"\n",
			fmtCoord(izq-8), fmtCoord(y+altoCelda/2+4), colorTexto, esc(clases[i]))
	}

	for j, nombre := range clases {
		x := izq + (float64(j)+0.5)*anchoCelda
		fmt.Fprintf(&b, `<text class="etiqueta-columna" x="%s" y="%s" text-anchor="middle" font-size="11" fill="%s">%s</text>`+"\n",
			fmtCoord(x), fmtCoord(abajo+16), colorTexto, esc(nombre))
	}

	cy := (arriba + abajo) / 2
	fmt.Fprintf(&b, `<text class="etiqueta-y" x="18" y="%s" text-anchor="middle" font-size="13" fill="%s" transform="rotate(-90 18 %s)">%s</text>`+"\n",
		fmtCoord(cy), colorTexto, fmtCoord(cy), esc(ejeY))
	fmt.Fprintf(&b, `<text class="etiqueta-x" x="%s" y="%s" text-anchor="middle" font-size="13" fill="%s">%s</text>`+"\n",
		fmtCoord((izq+der)/2), fmtCoord(float64(h)-10), colorTexto, esc(ejeX))

	// Barra de leyenda de escala secuencial 0..maxVal.
	lx := der + 18
	lw := 16.0
	lh := abajo - arriba
	fmt.Fprintf(&b, `<rect class="leyenda-barra" x="%s" y="%s" width="%s" height="%s" fill="url(#escala-confusion)" stroke="%s" stroke-width="1"/>`+"\n",
		fmtCoord(lx), fmtCoord(arriba), fmtCoord(lw), fmtCoord(lh), colorEje)
	tx := lx + lw + 6
	fmt.Fprintf(&b, `<text class="leyenda-max" x="%s" y="%s" font-size="11" fill="%s">%d</text>`+"\n",
		fmtCoord(tx), fmtCoord(arriba+10), colorTexto, maxVal)
	fmt.Fprintf(&b, `<text class="leyenda-min" x="%s" y="%s" font-size="11" fill="%s">0</text>`+"\n",
		fmtCoord(tx), fmtCoord(abajo), colorTexto)

	b.WriteString("</svg>\n")
	return b.String(), nil
}
