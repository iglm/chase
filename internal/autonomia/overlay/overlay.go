// Package overlay implementa un overlay de polígonos básico y robusto
// acotado, sin pretender ser GEOS:
//
//   - Áreas exactas de intersección, unión y diferencia de polígonos
//     simples (posiblemente cóncavos) por barrido vertical exacto: entre
//     dos x críticas consecutivas (vértices e intersecciones de aristas)
//     la longitud de la sección transversal es lineal en x, así que
//     evaluarla en el punto medio por el ancho es exacto, no numérico.
//   - Geometría de intersección cuando el polígono de recorte es convexo
//     (Sutherland-Hodgman).
//   - Validación de simplicidad (sin autointersecciones), área, centroide,
//     punto en polígono, contención.
//
// Fuera declarado: huecos y multipolígonos como geometría de salida,
// overlay general tipo GEOS con polígonos sucios (eso es plásmido),
// coordenadas geográficas (trabajar en un plano proyectado, p. ej. UTM).
// Límites: <= 2000 vértices por polígono. Solo biblioteca estándar.
package overlay

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

type Punto struct{ X, Y float64 }

// Poligono simple: vértices en orden (horario o antihorario), sin repetir
// el primero al final.
type Poligono []Punto

const MaxVertices = 2000

func (p Poligono) validar() error {
	if len(p) < 3 {
		return errors.New("overlay: polígono con menos de 3 vértices")
	}
	if len(p) > MaxVertices {
		return fmt.Errorf("overlay: %d vértices supera el límite acotado %d", len(p), MaxVertices)
	}
	for _, v := range p {
		if math.IsNaN(v.X) || math.IsNaN(v.Y) || math.IsInf(v.X, 0) || math.IsInf(v.Y, 0) {
			return errors.New("overlay: coordenada NaN/Inf")
		}
	}
	return nil
}

// AreaConSigno: positiva si el orden es antihorario.
func (p Poligono) AreaConSigno() float64 {
	s := 0.0
	for i := range p {
		j := (i + 1) % len(p)
		s += p[i].X*p[j].Y - p[j].X*p[i].Y
	}
	return s / 2
}

func (p Poligono) Area() float64 { return math.Abs(p.AreaConSigno()) }

func (p Poligono) Centroide() Punto {
	a := p.AreaConSigno()
	if math.Abs(a) < 1e-15 {
		// degenerado: promedio de vértices
		var c Punto
		for _, v := range p {
			c.X += v.X
			c.Y += v.Y
		}
		return Punto{c.X / float64(len(p)), c.Y / float64(len(p))}
	}
	var cx, cy float64
	for i := range p {
		j := (i + 1) % len(p)
		cruz := p[i].X*p[j].Y - p[j].X*p[i].Y
		cx += (p[i].X + p[j].X) * cruz
		cy += (p[i].Y + p[j].Y) * cruz
	}
	return Punto{cx / (6 * a), cy / (6 * a)}
}

// EsConvexo: todos los giros con el mismo signo.
func (p Poligono) EsConvexo() bool {
	signo := 0
	n := len(p)
	for i := 0; i < n; i++ {
		a, b, c := p[i], p[(i+1)%n], p[(i+2)%n]
		cruz := (b.X-a.X)*(c.Y-b.Y) - (b.Y-a.Y)*(c.X-b.X)
		if math.Abs(cruz) < 1e-15 {
			continue
		}
		s := 1
		if cruz < 0 {
			s = -1
		}
		if signo == 0 {
			signo = s
		} else if s != signo {
			return false
		}
	}
	return true
}

func orientacion(a, b, c Punto) float64 {
	return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)
}

// interseccionSegmentos devuelve el punto de cruce propio (sin contar
// extremos compartidos) y si existe.
func interseccionSegmentos(p1, p2, p3, p4 Punto) (Punto, bool) {
	d1 := orientacion(p3, p4, p1)
	d2 := orientacion(p3, p4, p2)
	d3 := orientacion(p1, p2, p3)
	d4 := orientacion(p1, p2, p4)
	if ((d1 > 0 && d2 < 0) || (d1 < 0 && d2 > 0)) && ((d3 > 0 && d4 < 0) || (d3 < 0 && d4 > 0)) {
		den := (p2.X-p1.X)*(p4.Y-p3.Y) - (p2.Y-p1.Y)*(p4.X-p3.X)
		if math.Abs(den) < 1e-18 {
			return Punto{}, false
		}
		t := ((p3.X-p1.X)*(p4.Y-p3.Y) - (p3.Y-p1.Y)*(p4.X-p3.X)) / den
		return Punto{p1.X + t*(p2.X-p1.X), p1.Y + t*(p2.Y-p1.Y)}, true
	}
	return Punto{}, false
}

// EsSimple verifica que no haya autointersecciones propias entre aristas
// no adyacentes. O(n^2), acotado por MaxVertices.
func (p Poligono) EsSimple() bool {
	n := len(p)
	for i := 0; i < n; i++ {
		a1, a2 := p[i], p[(i+1)%n]
		for j := i + 2; j < n; j++ {
			if i == 0 && j == n-1 {
				continue // adyacentes por el cierre
			}
			b1, b2 := p[j], p[(j+1)%n]
			if _, ok := interseccionSegmentos(a1, a2, b1, b2); ok {
				return false
			}
		}
	}
	return true
}

// ContienePunto por rayo horizontal; borde cuenta como dentro.
func (p Poligono) ContienePunto(q Punto) bool {
	n := len(p)
	dentro := false
	for i := 0; i < n; i++ {
		a, b := p[i], p[(i+1)%n]
		// ¿sobre el segmento?
		if math.Abs(orientacion(a, b, q)) < 1e-12 &&
			q.X >= math.Min(a.X, b.X)-1e-12 && q.X <= math.Max(a.X, b.X)+1e-12 &&
			q.Y >= math.Min(a.Y, b.Y)-1e-12 && q.Y <= math.Max(a.Y, b.Y)+1e-12 {
			return true
		}
		if (a.Y > q.Y) != (b.Y > q.Y) {
			xCruce := a.X + (q.Y-a.Y)*(b.X-a.X)/(b.Y-a.Y)
			if q.X < xCruce {
				dentro = !dentro
			}
		}
	}
	return dentro
}

// intervalosEnX: intervalos de y donde la vertical x corta el interior.
func intervalosEnX(p Poligono, x float64) [][2]float64 {
	var ys []float64
	n := len(p)
	for i := 0; i < n; i++ {
		a, b := p[i], p[(i+1)%n]
		if (a.X <= x && b.X > x) || (b.X <= x && a.X > x) {
			t := (x - a.X) / (b.X - a.X)
			ys = append(ys, a.Y+t*(b.Y-a.Y))
		}
	}
	sort.Float64s(ys)
	var intervalos [][2]float64
	for i := 0; i+1 < len(ys); i += 2 {
		intervalos = append(intervalos, [2]float64{ys[i], ys[i+1]})
	}
	return intervalos
}

func longitudSolape(a, b [][2]float64) float64 {
	total := 0.0
	for _, ia := range a {
		for _, ib := range b {
			lo := math.Max(ia[0], ib[0])
			hi := math.Min(ia[1], ib[1])
			if hi > lo {
				total += hi - lo
			}
		}
	}
	return total
}

func longitudTotal(a [][2]float64) float64 {
	t := 0.0
	for _, ia := range a {
		t += ia[1] - ia[0]
	}
	return t
}

// areaBarrido calcula el área de la operación booleana entre a y b por
// barrido vertical exacto. op: "interseccion", "union", "diferencia" (a-b).
func areaBarrido(a, b Poligono, op string) (float64, error) {
	if err := a.validar(); err != nil {
		return 0, err
	}
	if err := b.validar(); err != nil {
		return 0, err
	}
	if !a.EsSimple() || !b.EsSimple() {
		return 0, errors.New("overlay: polígono no simple (autointersectado); repárelo antes, GEOS general queda fuera")
	}
	// x críticas: vértices de ambos + intersecciones entre aristas
	xs := []float64{}
	for _, v := range a {
		xs = append(xs, v.X)
	}
	for _, v := range b {
		xs = append(xs, v.X)
	}
	for i := range a {
		a1, a2 := a[i], a[(i+1)%len(a)]
		for j := range b {
			b1, b2 := b[j], b[(j+1)%len(b)]
			if pt, ok := interseccionSegmentos(a1, a2, b1, b2); ok {
				xs = append(xs, pt.X)
			}
		}
	}
	sort.Float64s(xs)
	area := 0.0
	for k := 0; k+1 < len(xs); k++ {
		ancho := xs[k+1] - xs[k]
		if ancho < 1e-15 {
			continue
		}
		xm := (xs[k] + xs[k+1]) / 2
		ia := intervalosEnX(a, xm)
		ib := intervalosEnX(b, xm)
		var longitud float64
		switch op {
		case "interseccion":
			longitud = longitudSolape(ia, ib)
		case "union":
			longitud = longitudTotal(ia) + longitudTotal(ib) - longitudSolape(ia, ib)
		case "diferencia":
			longitud = longitudTotal(ia) - longitudSolape(ia, ib)
		}
		area += longitud * ancho
	}
	if area < 0 && area > -1e-9 {
		area = 0
	}
	return area, nil
}

// AreaInterseccion exacta de dos polígonos simples (cóncavos incluidos).
func AreaInterseccion(a, b Poligono) (float64, error) { return areaBarrido(a, b, "interseccion") }

// AreaUnion exacta.
func AreaUnion(a, b Poligono) (float64, error) { return areaBarrido(a, b, "union") }

// AreaDiferencia exacta de a menos b.
func AreaDiferencia(a, b Poligono) (float64, error) { return areaBarrido(a, b, "diferencia") }

// InterseccionConvexa devuelve la geometría de a ∩ recorte cuando recorte
// es convexo (Sutherland-Hodgman). Si recorte no es convexo devuelve
// error declarado: use AreaInterseccion para el área exacta sin geometría.
func InterseccionConvexa(a, recorte Poligono) (Poligono, error) {
	if err := a.validar(); err != nil {
		return nil, err
	}
	if err := recorte.validar(); err != nil {
		return nil, err
	}
	if !recorte.EsConvexo() {
		return nil, errors.New("overlay: recorte no convexo; geometría general tipo GEOS fuera de alcance, área exacta sí disponible")
	}
	// orientar recorte antihorario: interior a la izquierda de cada arista
	rec := append(Poligono(nil), recorte...)
	if rec.AreaConSigno() < 0 {
		for i, j := 0, len(rec)-1; i < j; i, j = i+1, j-1 {
			rec[i], rec[j] = rec[j], rec[i]
		}
	}
	salida := append(Poligono(nil), a...)
	for i := range rec {
		if len(salida) == 0 {
			break
		}
		p, q := rec[i], rec[(i+1)%len(rec)]
		dentro := func(v Punto) bool { return orientacion(p, q, v) >= -1e-12 }
		cruce := func(u, v Punto) Punto {
			du := orientacion(p, q, u)
			dv := orientacion(p, q, v)
			t := du / (du - dv)
			return Punto{u.X + t*(v.X-u.X), u.Y + t*(v.Y-u.Y)}
		}
		var nueva Poligono
		for j := range salida {
			actual := salida[j]
			anterior := salida[(j+len(salida)-1)%len(salida)]
			switch {
			case dentro(actual) && dentro(anterior):
				nueva = append(nueva, actual)
			case dentro(actual) && !dentro(anterior):
				nueva = append(nueva, cruce(anterior, actual), actual)
			case !dentro(actual) && dentro(anterior):
				nueva = append(nueva, cruce(anterior, actual))
			}
		}
		salida = nueva
	}
	return salida, nil
}

// ContienePoligono: todos los vértices de b dentro de a y sin cruces de
// aristas (suficiente para polígonos simples).
func ContienePoligono(a, b Poligono) (bool, error) {
	if err := a.validar(); err != nil {
		return false, err
	}
	if err := b.validar(); err != nil {
		return false, err
	}
	for _, v := range b {
		if !a.ContienePunto(v) {
			return false, nil
		}
	}
	for i := range a {
		for j := range b {
			if _, ok := interseccionSegmentos(a[i], a[(i+1)%len(a)], b[j], b[(j+1)%len(b)]); ok {
				return false, nil
			}
		}
	}
	return true, nil
}
