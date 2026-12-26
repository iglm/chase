package agent

import (
	"bytes"
	"fmt"
	"image/jpeg"
	"image/png"
	"math"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/graficos"
)

// renderGraficoJPEGForPDF parses a compact chart spec:
//
//	barras     | titulo=Ventas | Ene=10, Feb=25, Mar=18
//	linea      | titulo=Tendencia | 1=10, 2=14, 3=12
//	dispersion | titulo=Correlación | 1=2, 2=4, 3=5
//
// Renders via internal/graficos (pure Go PNG) and re-encodes as JPEG
// (pure Go stdlib) for direct embedding inside crear_pdf documents.
func renderGraficoJPEGForPDF(raw string) ([]byte, string, error) {
	chartType := "barras"
	title := "Gráfico"
	dataPart := raw

	sections := strings.Split(raw, "|")
	if len(sections) > 1 {
		dataPart = sections[len(sections)-1]
		for _, sec := range sections[:len(sections)-1] {
			s := strings.TrimSpace(sec)
			low := strings.ToLower(s)
			switch {
			case low == "barras" || low == "bar":
				chartType = "barras"
			case low == "linea" || low == "línea" || low == "line":
				chartType = "linea"
			case low == "dispersion" || low == "dispersión" || low == "scatter":
				chartType = "dispersion"
			case strings.HasPrefix(low, "tipo="):
				t := strings.TrimSpace(low[5:])
				switch t {
				case "linea", "línea", "line":
					chartType = "linea"
				case "dispersion", "dispersión", "scatter":
					chartType = "dispersion"
				default:
					chartType = "barras"
				}
			case strings.HasPrefix(low, "titulo=") || strings.HasPrefix(low, "título="):
				if idx := strings.Index(s, "="); idx >= 0 {
					title = limpiarMarkdownSimple(s[idx+1:])
				}
			}
		}
	}

	var labels []string
	var vals []float64
	for _, item := range strings.Split(dataPart, ",") {
		it := strings.TrimSpace(item)
		if it == "" {
			continue
		}
		if eq := strings.Index(it, "="); eq >= 0 {
			lbl := strings.TrimSpace(it[:eq])
			v, err := strconv.ParseFloat(strings.TrimSpace(it[eq+1:]), 64)
			if err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) {
				labels = append(labels, lbl)
				vals = append(vals, v)
			}
		} else if v, err := strconv.ParseFloat(it, 64); err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) {
			labels = append(labels, fmt.Sprintf("%d", len(vals)+1))
			vals = append(vals, v)
		}
	}
	if len(vals) == 0 {
		return nil, "", fmt.Errorf("gráfico sin datos válidos")
	}

	opts := graficos.Opciones{Titulo: title, Ancho: 720, Alto: 380}
	var pngBytes []byte
	var err error
	if chartType == "linea" || chartType == "dispersion" {
		pts := make([]graficos.Punto, len(vals))
		for i, v := range vals {
			x := float64(i + 1)
			if fx, e := strconv.ParseFloat(labels[i], 64); e == nil {
				x = fx
			}
			pts[i] = graficos.Punto{X: x, Y: v}
		}
		series := []graficos.SerieXY{{Nombre: title, Puntos: pts}}
		if chartType == "dispersion" {
			pngBytes, err = graficos.DispersionPNG(series, len(pts) >= 2, opts)
		} else {
			pngBytes, err = graficos.LineasPNG(series, opts)
		}
	} else {
		pngBytes, err = graficos.BarrasPNG(labels, []graficos.Serie{{Nombre: title, Valores: vals}}, opts)
	}
	if err != nil {
		return nil, "", err
	}

	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		return nil, "", err
	}
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, img, &jpeg.Options{Quality: 85}); err != nil {
		return nil, "", err
	}
	return jpg.Bytes(), title, nil
}
