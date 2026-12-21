// Package vision es medición clásica por color sobre imagen, sin modelo:
// severidad (fracción de tejido lesionado), conteo de componentes conexos
// y cobertura verde. Trabaja sobre image.Image de la stdlib; la foto real
// la aporta el llamador y la clasificación por color es una regla declarada
// y ajustable, no un diagnóstico.
package vision

import (
	"errors"
	"image"
	"image/color"
	"math"
)

// HSV de un color: H en grados [0,360), S y V en [0,1].
func HSV(c color.Color) (h, s, v float64) {
	r, g, b, _ := c.RGBA()
	rf, gf, bf := float64(r)/65535, float64(g)/65535, float64(b)/65535
	max := math.Max(rf, math.Max(gf, bf))
	min := math.Min(rf, math.Min(gf, bf))
	v = max
	if max > 0 {
		s = (max - min) / max
	}
	d := max - min
	if d == 0 {
		return 0, s, v
	}
	switch max {
	case rf:
		h = math.Mod((gf-bf)/d, 6)
	case gf:
		h = (bf-rf)/d + 2
	default:
		h = (rf-gf)/d + 4
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	return h, s, v
}

// ReglaColor clasifica píxeles por rangos HSV dados. Los valores por
// defecto son un punto de partida declarado para hoja verde vs lesión
// amarilla/naranja/marrón; se ajustan con la foto y la luz reales.
type ReglaColor struct {
	VerdeHMin, VerdeHMax   float64 // tono verde sano
	LesionHMin, LesionHMax float64 // tono lesión (amarillo→naranja)
	SMin                   float64 // saturación mínima para contar tejido
	VMin, VMax             float64 // brillo válido (fuera = fondo/sombra)
}

func ReglaDefecto() ReglaColor {
	return ReglaColor{VerdeHMin: 60, VerdeHMax: 170, LesionHMin: 10, LesionHMax: 60,
		SMin: 0.15, VMin: 0.05, VMax: 1.0}
}

type Clase int

const (
	Fondo Clase = iota
	Sano
	Lesion
)

func (r ReglaColor) Clasificar(c color.Color) Clase {
	h, s, v := HSV(c)
	if s < r.SMin || v < r.VMin || v > r.VMax {
		return Fondo
	}
	if h >= r.VerdeHMin && h <= r.VerdeHMax {
		return Sano
	}
	if h >= r.LesionHMin && h < r.LesionHMax {
		return Lesion
	}
	return Fondo
}

type Medicion struct {
	Ancho, Alto   int
	PixelesSanos  int
	PixelesLesion int
	PixelesFondo  int
	// SeveridadPct = lesión / (sano+lesión) * 100. NaN si no hay tejido.
	SeveridadPct float64
	// CoberturaVerdePct = sano / total * 100.
	CoberturaVerdePct float64
}

// Medir recorre la imagen y clasifica cada píxel con la regla dada.
func Medir(img image.Image, regla ReglaColor) (Medicion, error) {
	if img == nil {
		return Medicion{}, errors.New("vision: imagen nula")
	}
	b := img.Bounds()
	m := Medicion{Ancho: b.Dx(), Alto: b.Dy(), SeveridadPct: math.NaN()}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			switch regla.Clasificar(img.At(x, y)) {
			case Sano:
				m.PixelesSanos++
			case Lesion:
				m.PixelesLesion++
			default:
				m.PixelesFondo++
			}
		}
	}
	tejido := m.PixelesSanos + m.PixelesLesion
	if tejido > 0 {
		m.SeveridadPct = float64(m.PixelesLesion) / float64(tejido) * 100
	}
	if total := m.Ancho * m.Alto; total > 0 {
		m.CoberturaVerdePct = float64(m.PixelesSanos) / float64(total) * 100
	}
	return m, nil
}

// Mascara devuelve la máscara booleana de una clase (filas [y][x]).
func Mascara(img image.Image, regla ReglaColor, clase Clase) [][]bool {
	b := img.Bounds()
	out := make([][]bool, b.Dy())
	for y := 0; y < b.Dy(); y++ {
		out[y] = make([]bool, b.Dx())
		for x := 0; x < b.Dx(); x++ {
			out[y][x] = regla.Clasificar(img.At(b.Min.X+x, b.Min.Y+y)) == clase
		}
	}
	return out
}

// Componentes cuenta componentes conexos (4-conectividad) de una máscara
// con tamaño >= minPixeles, y devuelve también los tamaños ordenados de
// mayor a menor. Sirve para contar frutos/mancha separadas en la sintética
// y como base en foto real tras segmentar.
func Componentes(mascara [][]bool, minPixeles int) (conteo int, tamanos []int) {
	if minPixeles < 1 {
		minPixeles = 1
	}
	alto := len(mascara)
	if alto == 0 {
		return 0, nil
	}
	ancho := len(mascara[0])
	visto := make([][]bool, alto)
	for i := range visto {
		visto[i] = make([]bool, ancho)
	}
	for y := 0; y < alto; y++ {
		for x := 0; x < ancho; x++ {
			if !mascara[y][x] || visto[y][x] {
				continue
			}
			// BFS iterativo
			tam := 0
			pila := [][2]int{{x, y}}
			visto[y][x] = true
			for len(pila) > 0 {
				p := pila[len(pila)-1]
				pila = pila[:len(pila)-1]
				tam++
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					nx, ny := p[0]+d[0], p[1]+d[1]
					if nx >= 0 && nx < ancho && ny >= 0 && ny < alto && mascara[ny][nx] && !visto[ny][nx] {
						visto[ny][nx] = true
						pila = append(pila, [2]int{nx, ny})
					}
				}
			}
			if tam >= minPixeles {
				tamanos = append(tamanos, tam)
			}
		}
	}
	// ordenar descendente (inserción simple; pocos componentes)
	for i := 1; i < len(tamanos); i++ {
		for j := i; j > 0 && tamanos[j] > tamanos[j-1]; j-- {
			tamanos[j], tamanos[j-1] = tamanos[j-1], tamanos[j]
		}
	}
	return len(tamanos), tamanos
}

// UmbralOtsu sobre luminancia 0..255: umbral que separa dos clases.
// Devuelve -1 si la imagen es uniforme (nada que separar).
func UmbralOtsu(img image.Image) int {
	var hist [256]int
	b := img.Bounds()
	total := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			lum := int(0.299*float64(r>>8) + 0.587*float64(g>>8) + 0.114*float64(bl>>8))
			if lum > 255 {
				lum = 255
			}
			hist[lum]++
			total++
		}
	}
	if total == 0 {
		return -1
	}
	sumaTotal := 0.0
	for i, n := range hist {
		sumaTotal += float64(i * n)
	}
	sumaFondo, pesoFondo := 0.0, 0
	mejor, mejorVar := -1, -1.0
	for t := 0; t < 256; t++ {
		pesoFondo += hist[t]
		if pesoFondo == 0 {
			continue
		}
		pesoFrente := total - pesoFondo
		if pesoFrente == 0 {
			break
		}
		sumaFondo += float64(t * hist[t])
		mediaFondo := sumaFondo / float64(pesoFondo)
		mediaFrente := (sumaTotal - sumaFondo) / float64(pesoFrente)
		varianza := float64(pesoFondo) * float64(pesoFrente) * (mediaFondo - mediaFrente) * (mediaFondo - mediaFrente)
		if varianza > mejorVar {
			mejorVar, mejor = varianza, t
		}
	}
	return mejor
}
