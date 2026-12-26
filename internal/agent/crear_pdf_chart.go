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

// renderGraficoPNG parses a compact chart spec and renders it via
// internal/graficos (pure Go PNG). Shared by crear_pdf (re-encoded as
// JPEG), crear_word and crear_pptx (embedded as PNG media):
//
//	barras     | titulo=Ventas | Ene=10, Feb=25, Mar=18
//	linea      | titulo=Tendencia | 1=10, 2=14, 3=12
//	dispersion | titulo=Correlación | 1=2, 2=4, 3=5
//	velas      | titulo=Precio | D1:100,108,98,106,1200; D2:106,110,101,103,950
//
// En velas cada vela es O,H,L,C con volumen opcional, separadas por
// «;» y con etiqueta opcional antes de «:» (misma sintaxis que la
// herramienta velas-svg).
func renderGraficoPNG(raw string) ([]byte, string, error) {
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
			case esTipoVelas(low):
				chartType = "velas"
			case strings.HasPrefix(low, "tipo="):
				t := strings.TrimSpace(low[5:])
				switch {
				case t == "linea" || t == "línea" || t == "line":
					chartType = "linea"
				case t == "dispersion" || t == "dispersión" || t == "scatter":
					chartType = "dispersion"
				case esTipoVelas(t):
					chartType = "velas"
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

	opts := graficos.Opciones{Titulo: title, Ancho: 720, Alto: 380}

	if chartType == "velas" {
		velas, err := parsearVelasGrafico(dataPart)
		if err != nil {
			return nil, "", err
		}
		pngBytes, err := graficos.VelasPNG(velas, opts)
		if err != nil {
			return nil, "", err
		}
		return pngBytes, title, nil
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
	return pngBytes, title, nil
}

func esTipoVelas(t string) bool {
	switch t {
	case "velas", "vela", "candlestick", "candlesticks", "ohlc":
		return true
	}
	return false
}

// parsearVelasGrafico lee velas «etiqueta:O,H,L,C[,volumen]» separadas
// por «;». A diferencia de barras/línea, una vela mal formada es error
// explícito (no se descarta en silencio): un OHLC incompleto o
// inconsistente dibujaría un precio falso.
func parsearVelasGrafico(dataPart string) ([]graficos.Vela, error) {
	var velas []graficos.Vela
	for _, raw := range strings.Split(dataPart, ";") {
		it := strings.TrimSpace(raw)
		if it == "" {
			continue
		}
		etiqueta := fmt.Sprintf("V%d", len(velas)+1)
		numsStr := it
		if col := strings.Index(it, ":"); col >= 0 {
			etiqueta = strings.TrimSpace(it[:col])
			numsStr = it[col+1:]
		}
		campos := strings.FieldsFunc(numsStr, func(r rune) bool {
			return r == ',' || r == ' ' || r == '\t'
		})
		if len(campos) < 4 || len(campos) > 5 {
			return nil, fmt.Errorf("gráfico de velas: la vela %q requiere O,H,L,C y volumen opcional (ej. «D1:100,108,98,106,1200»)", it)
		}
		nums := make([]float64, len(campos))
		for i, c := range campos {
			v, err := strconv.ParseFloat(strings.TrimSpace(c), 64)
			if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
				return nil, fmt.Errorf("gráfico de velas: valor no numérico %q en la vela %q", c, it)
			}
			nums[i] = v
		}
		vela := graficos.Vela{
			Etiqueta: etiqueta,
			Apertura: nums[0],
			Maximo:   nums[1],
			Minimo:   nums[2],
			Cierre:   nums[3],
		}
		if len(nums) == 5 {
			vela.Volumen = nums[4]
		}
		velas = append(velas, vela)
	}
	if len(velas) == 0 {
		return nil, fmt.Errorf("gráfico de velas sin datos válidos (ej. «velas | titulo=Precio | D1:100,108,98,106; D2:106,110,101,103»)")
	}
	return velas, nil
}

// renderGraficoJPEGForPDF renders the chart spec as PNG via
// renderGraficoPNG and re-encodes it as JPEG (pure Go stdlib) for
// direct embedding inside crear_pdf documents.
func renderGraficoJPEGForPDF(raw string) ([]byte, string, error) {
	pngBytes, title, err := renderGraficoPNG(raw)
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
