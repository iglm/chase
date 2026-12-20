package graficos

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"strconv"
	"strings"
)

// Rasterizado PNG propio: image/draw de la stdlib para rellenos y
// primitivas propias (Bresenham, círculos, fuente bitmap 3×5).

func hexColor(hex string) color.RGBA {
	n, _ := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	return color.RGBA{uint8(n >> 16), uint8(n >> 8), uint8(n), 255}
}

type raster struct {
	img *image.RGBA
	l   lienzo
}

func nuevoRaster(op Opciones, nombres []string) (*raster, error) {
	l, err := nuevoLienzo(op, nombres)
	if err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rect(0, 0, l.w, l.h))
	draw.Draw(img, img.Bounds(), &image.Uniform{hexColor(colorFondo)}, image.Point{}, draw.Src)
	return &raster{img: img, l: l}, nil
}

func (r *raster) rect(x0, y0, x1, y1 float64, c color.RGBA) {
	rect := image.Rect(int(math.Round(math.Min(x0, x1))), int(math.Round(math.Min(y0, y1))),
		int(math.Round(math.Max(x0, x1))), int(math.Round(math.Max(y0, y1))))
	draw.Draw(r.img, rect, &image.Uniform{c}, image.Point{}, draw.Src)
}

func (r *raster) pixel(x, y int, c color.RGBA) {
	if (image.Point{x, y}.In(r.img.Bounds())) {
		r.img.SetRGBA(x, y, c)
	}
}

// linea con Bresenham y grosor por estampado cuadrado.
func (r *raster) linea(x0, y0, x1, y1 float64, c color.RGBA, grosor int) {
	ax, ay := int(math.Round(x0)), int(math.Round(y0))
	bx, by := int(math.Round(x1)), int(math.Round(y1))
	dx, dy := math.Abs(float64(bx-ax)), -math.Abs(float64(by-ay))
	sx, sy := 1, 1
	if ax > bx {
		sx = -1
	}
	if ay > by {
		sy = -1
	}
	err := dx + dy
	for {
		for i := 0; i < grosor; i++ {
			for j := 0; j < grosor; j++ {
				r.pixel(ax+i-grosor/2, ay+j-grosor/2, c)
			}
		}
		if ax == bx && ay == by {
			break
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			ax += sx
		}
		if e2 <= dx {
			err += dx
			ay += sy
		}
	}
}

func (r *raster) circulo(cx, cy, radio float64, c color.RGBA) {
	for y := int(cy - radio); y <= int(cy+radio); y++ {
		for x := int(cx - radio); x <= int(cx+radio); x++ {
			if math.Hypot(float64(x)-cx, float64(y)-cy) <= radio {
				r.pixel(x, y, c)
			}
		}
	}
}

// texto con la fuente bitmap propia, escala entera; devuelve el ancho.
func (r *raster) texto(x, y float64, s string, escala int, c color.RGBA) int {
	cx := int(math.Round(x))
	for _, ch := range normalizarTexto(s) {
		glifo, ok := fuente3x5[ch]
		if !ok {
			glifo = fuente3x5[' ']
		}
		for fila, bits := range glifo {
			for col := 0; col < 3; col++ {
				if bits&(1<<(2-col)) != 0 {
					r.rect(float64(cx+col*escala), y+float64(fila*escala),
						float64(cx+(col+1)*escala), y+float64((fila+1)*escala), c)
				}
			}
		}
		cx += 4 * escala
	}
	return cx - int(math.Round(x))
}

func anchoTexto(s string, escala int) int { return len([]rune(normalizarTexto(s))) * 4 * escala }

func (r *raster) textoCentrado(cx, y float64, s string, escala int, c color.RGBA) {
	r.texto(cx-float64(anchoTexto(s, escala))/2, y, s, escala, c)
}

func (r *raster) cabecera(op Opciones) {
	if op.Titulo != "" {
		r.textoCentrado(float64(r.l.w)/2, 10, op.Titulo, 3, hexColor(colorTexto))
	}
	x, fila := r.l.izq, 0
	for i, n := range r.l.leyenda {
		anchoItem := 26 + float64(len([]rune(n)))*7 + 18
		if x+anchoItem > r.l.der && x > r.l.izq {
			fila++
			x = r.l.izq
		}
		y := 44 + float64(fila)*20
		r.rect(x, y, x+14, y+10, hexColor(colorSerie(i)))
		r.texto(x+19, y, n, 2, hexColor(colorTexto))
		x += anchoItem
	}
}

func (r *raster) ejes(op Opciones, ticksY []float64, escY EscalaLineal) {
	for _, t := range ticksY {
		y := escY.Mapear(t)
		r.linea(r.l.izq, y, r.l.der, y, hexColor(colorRejilla), 1)
		et := fmtNum(t)
		r.texto(r.l.izq-6-float64(anchoTexto(et, 2)), y-5, et, 2, hexColor(colorTexto))
	}
	r.linea(r.l.izq, r.l.arriba, r.l.izq, r.l.abajo, hexColor(colorEje), 2)
	r.linea(r.l.izq, r.l.abajo, r.l.der, r.l.abajo, hexColor(colorEje), 2)
	if op.EjeX != "" {
		r.textoCentrado((r.l.izq+r.l.der)/2, float64(r.l.h)-16, op.EjeX, 2, hexColor(colorTexto))
	}
	if op.EjeY != "" {
		// etiqueta vertical: letras apiladas (la fuente no rota)
		y := (r.l.arriba+r.l.abajo)/2 - float64(len([]rune(op.EjeY))*11)/2
		for _, ch := range normalizarTexto(op.EjeY) {
			r.texto(6, y, string(ch), 2, hexColor(colorTexto))
			y += 11
		}
	}
}

func (r *raster) marcasX(ticks []float64, escX EscalaLineal) {
	for _, t := range ticks {
		x := escX.Mapear(t)
		r.linea(x, r.l.abajo, x, r.l.abajo+5, hexColor(colorEje), 1)
		r.textoCentrado(x, r.l.abajo+8, fmtNum(t), 2, hexColor(colorTexto))
	}
}

func (r *raster) codificar() ([]byte, error) {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.DefaultCompression}
	if err := enc.Encode(&buf, r.img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// BarrasPNG rasteriza barras agrupadas.
func BarrasPNG(etiquetas []string, series []Serie, op Opciones) ([]byte, error) {
	if len(etiquetas) == 0 || len(series) == 0 {
		return nil, errors.New("graficos: barras necesitan categorías y series")
	}
	if err := validarBarras(etiquetas, series); err != nil {
		return nil, err
	}
	min, max := math.Inf(1), math.Inf(-1)
	for _, s := range series {
		if len(s.Valores) != len(etiquetas) {
			return nil, fmt.Errorf("graficos: serie %q tiene %d valores para %d categorías", s.Nombre, len(s.Valores), len(etiquetas))
		}
		if err := validarValores("serie "+s.Nombre, s.Valores); err != nil {
			return nil, err
		}
		for _, v := range s.Valores {
			min, max = math.Min(min, v), math.Max(max, v)
		}
	}
	r, err := nuevoRaster(op, nombresSeries(series))
	if err != nil {
		return nil, err
	}
	ticksY, escY := escalaY(r.l, min, max, true)
	r.cabecera(op)
	r.ejes(op, ticksY, escY)
	anchoGrupo := (r.l.der - r.l.izq) / float64(len(etiquetas))
	anchoBarra := anchoGrupo * 0.8 / float64(len(series))
	y0 := escY.Mapear(0)
	for i, et := range etiquetas {
		xGrupo := r.l.izq + float64(i)*anchoGrupo + anchoGrupo*0.1
		for j, s := range series {
			x := xGrupo + float64(j)*anchoBarra
			r.rect(x, escY.Mapear(s.Valores[i]), x+anchoBarra*0.92, y0, hexColor(colorSerie(j)))
		}
		r.textoCentrado(r.l.izq+(float64(i)+0.5)*anchoGrupo, r.l.abajo+8, et, 2, hexColor(colorTexto))
	}
	return r.codificar()
}

func (r *raster) escalasXY(series []SerieXY) (ticksX, ticksY []float64, escX, escY EscalaLineal) {
	minX, maxX, minY, maxY := limitesXY(series)
	ticksY, escY = escalaY(r.l, minY, maxY, false)
	dx0, dx1 := dominio(minX, maxX, false)
	ticksX = TicksBonitos(dx0, dx1, 6)
	escX = EscalaLineal{D0: ticksX[0], D1: ticksX[len(ticksX)-1], R0: r.l.izq, R1: r.l.der}
	return
}

// LineasPNG rasteriza líneas con marcadores.
func LineasPNG(series []SerieXY, op Opciones) ([]byte, error) {
	if err := validarSeriesXY(series); err != nil {
		return nil, err
	}
	r, err := nuevoRaster(op, nombresSeriesXY(series))
	if err != nil {
		return nil, err
	}
	ticksX, ticksY, escX, escY := r.escalasXY(series)
	r.cabecera(op)
	r.ejes(op, ticksY, escY)
	r.marcasX(ticksX, escX)
	for j, s := range series {
		c := hexColor(colorSerie(j))
		for i := 1; i < len(s.Puntos); i++ {
			r.linea(escX.Mapear(s.Puntos[i-1].X), escY.Mapear(s.Puntos[i-1].Y),
				escX.Mapear(s.Puntos[i].X), escY.Mapear(s.Puntos[i].Y), c, 3)
		}
		for _, p := range s.Puntos {
			r.circulo(escX.Mapear(p.X), escY.Mapear(p.Y), 4, c)
		}
	}
	return r.codificar()
}

// DispersionPNG rasteriza puntos y la recta de regresión opcional
// (discontinua, recortada al área de trazado por segmentos).
func DispersionPNG(series []SerieXY, regresion bool, op Opciones) ([]byte, error) {
	if err := validarSeriesXY(series); err != nil {
		return nil, err
	}
	r, err := nuevoRaster(op, nombresSeriesXY(series))
	if err != nil {
		return nil, err
	}
	ticksX, ticksY, escX, escY := r.escalasXY(series)
	r.cabecera(op)
	r.ejes(op, ticksY, escY)
	r.marcasX(ticksX, escX)
	for j, s := range series {
		c := hexColor(colorSerie(j))
		if regresion && len(s.Puntos) >= 2 {
			if pend, inter, _, err := RegresionLineal(s.Puntos); err == nil {
				// segmentos cortos alternos = línea discontinua, solo
				// dentro del área de trazado
				const pasos = 120
				xa, xb := ticksX[0], ticksX[len(ticksX)-1]
				for i := 0; i < pasos; i += 2 {
					x1 := xa + (xb-xa)*float64(i)/pasos
					x2 := xa + (xb-xa)*float64(i+1)/pasos
					px1, py1 := escX.Mapear(x1), escY.Mapear(pend*x1+inter)
					px2, py2 := escX.Mapear(x2), escY.Mapear(pend*x2+inter)
					if py1 >= r.l.arriba-2 && py1 <= r.l.abajo+2 && py2 >= r.l.arriba-2 && py2 <= r.l.abajo+2 {
						r.linea(px1, py1, px2, py2, c, 2)
					}
				}
			}
		}
		for _, p := range s.Puntos {
			r.circulo(escX.Mapear(p.X), escY.Mapear(p.Y), 4, c)
		}
	}
	return r.codificar()
}

// normalizarTexto pasa a mayúsculas sin acentos para la fuente bitmap.
// El SVG conserva el texto original en UTF-8.
func normalizarTexto(s string) string {
	var b strings.Builder
	for _, ch := range strings.ToUpper(s) {
		switch ch {
		case 'Á', 'À', 'Ä':
			ch = 'A'
		case 'É', 'È', 'Ë':
			ch = 'E'
		case 'Í', 'Ì', 'Ï':
			ch = 'I'
		case 'Ó', 'Ò', 'Ö':
			ch = 'O'
		case 'Ú', 'Ù', 'Ü':
			ch = 'U'
		case 'Ñ':
			ch = 'N'
		}
		b.WriteRune(ch)
	}
	return b.String()
}
