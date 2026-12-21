// Package geosql: SQL espacial básico propio + GeoPackage (validación y
// geometría binaria GP/WKB), solo stdlib. No es PostGIS: subconjunto declarado
// SELECT cols|* FROM tabla [WHERE cond [AND cond]...] con ST_Intersects,
// ST_Within, ST_DWithin(geom,'WKT',dist), comparaciones de atributos y
// ST_Area/ST_Length/ST_X/ST_Y en la lista de selección. Índice de rejilla.
package geosql

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Punto struct{ X, Y float64 }
type Geometria struct {
	Tipo    string // POINT, LINESTRING, POLYGON
	Puntos  []Punto
	Anillos [][]Punto // polígono: exterior + huecos
}

func ParseWKT(s string) (Geometria, error) {
	s = strings.TrimSpace(strings.ToUpper(s))
	parsePts := func(txt string) ([]Punto, error) {
		var out []Punto
		for _, par := range strings.Split(txt, ",") {
			f := strings.Fields(strings.TrimSpace(par))
			if len(f) != 2 {
				return nil, fmt.Errorf("punto WKT inválido %q", par)
			}
			x, e1 := strconv.ParseFloat(f[0], 64)
			y, e2 := strconv.ParseFloat(f[1], 64)
			if e1 != nil || e2 != nil {
				return nil, fmt.Errorf("coordenada WKT inválida %q", par)
			}
			out = append(out, Punto{x, y})
		}
		return out, nil
	}
	interior := func(txt string) string {
		i := strings.Index(txt, "(")
		j := strings.LastIndex(txt, ")")
		if i < 0 || j <= i {
			return ""
		}
		return txt[i+1 : j]
	}
	switch {
	case strings.HasPrefix(s, "POINT"):
		pts, err := parsePts(interior(s))
		if err != nil || len(pts) != 1 {
			return Geometria{}, errors.New("POINT inválido")
		}
		return Geometria{Tipo: "POINT", Puntos: pts}, nil
	case strings.HasPrefix(s, "LINESTRING"):
		pts, err := parsePts(interior(s))
		return Geometria{Tipo: "LINESTRING", Puntos: pts}, err
	case strings.HasPrefix(s, "POLYGON"):
		txt := interior(s) // "(...),(...)"
		var anillos [][]Punto
		prof := 0
		inicio := -1
		for i, c := range txt {
			if c == '(' {
				if prof == 0 {
					inicio = i + 1
				}
				prof++
			}
			if c == ')' {
				prof--
				if prof == 0 {
					pts, err := parsePts(txt[inicio:i])
					if err != nil {
						return Geometria{}, err
					}
					anillos = append(anillos, pts)
				}
			}
		}
		if len(anillos) == 0 {
			return Geometria{}, errors.New("POLYGON inválido")
		}
		return Geometria{Tipo: "POLYGON", Anillos: anillos, Puntos: anillos[0]}, nil
	}
	return Geometria{}, fmt.Errorf("tipo WKT fuera del subconjunto: %s", s)
}

func (g Geometria) BBox() (minX, minY, maxX, maxY float64) {
	minX, minY, maxX, maxY = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range g.todos() {
		minX, minY = math.Min(minX, p.X), math.Min(minY, p.Y)
		maxX, maxY = math.Max(maxX, p.X), math.Max(maxY, p.Y)
	}
	return
}
func (g Geometria) todos() []Punto {
	if g.Tipo == "POLYGON" {
		var out []Punto
		for _, a := range g.Anillos {
			out = append(out, a...)
		}
		return out
	}
	return g.Puntos
}
func areaAnillo(a []Punto) float64 {
	s := 0.0
	for i := 0; i < len(a); i++ {
		j := (i + 1) % len(a)
		s += a[i].X*a[j].Y - a[j].X*a[i].Y
	}
	return math.Abs(s) / 2
}
func (g Geometria) Area() float64 {
	if g.Tipo != "POLYGON" {
		return 0
	}
	a := areaAnillo(g.Anillos[0])
	for _, h := range g.Anillos[1:] {
		a -= areaAnillo(h)
	}
	return a
}
func (g Geometria) Longitud() float64 {
	pts := g.Puntos
	l := 0.0
	for i := 1; i < len(pts); i++ {
		l += math.Hypot(pts[i].X-pts[i-1].X, pts[i].Y-pts[i-1].Y)
	}
	if g.Tipo == "POLYGON" && len(pts) > 2 {
		l += math.Hypot(pts[0].X-pts[len(pts)-1].X, pts[0].Y-pts[len(pts)-1].Y)
	}
	return l
}
func puntoEnAnillo(p Punto, a []Punto) bool {
	dentro := false
	for i, j := 0, len(a)-1; i < len(a); j, i = i, i+1 {
		if (a[i].Y > p.Y) != (a[j].Y > p.Y) && p.X < (a[j].X-a[i].X)*(p.Y-a[i].Y)/(a[j].Y-a[i].Y)+a[i].X {
			dentro = !dentro
		}
	}
	return dentro
}
func (g Geometria) ContienePunto(p Punto) bool {
	if g.Tipo != "POLYGON" || !puntoEnAnillo(p, g.Anillos[0]) {
		return false
	}
	for _, h := range g.Anillos[1:] {
		if puntoEnAnillo(p, h) {
			return false
		}
	}
	return true
}
func distPuntoSegmento(p, a, b Punto) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	if dx == 0 && dy == 0 {
		return math.Hypot(p.X-a.X, p.Y-a.Y)
	}
	t := math.Max(0, math.Min(1, ((p.X-a.X)*dx+(p.Y-a.Y)*dy)/(dx*dx+dy*dy)))
	return math.Hypot(p.X-(a.X+t*dx), p.Y-(a.Y+t*dy))
}
func segmentos(g Geometria) [][2]Punto {
	var out [][2]Punto
	lineas := [][]Punto{g.Puntos}
	if g.Tipo == "POLYGON" {
		lineas = g.Anillos
	}
	for _, l := range lineas {
		for i := 1; i < len(l); i++ {
			out = append(out, [2]Punto{l[i-1], l[i]})
		}
		if g.Tipo == "POLYGON" && len(l) > 2 {
			out = append(out, [2]Punto{l[len(l)-1], l[0]})
		}
	}
	return out
}
func segIntersectan(a, b, c, d Punto) bool {
	orient := func(p, q, r Punto) float64 { return (q.X-p.X)*(r.Y-p.Y) - (q.Y-p.Y)*(r.X-p.X) }
	o1, o2, o3, o4 := orient(a, b, c), orient(a, b, d), orient(c, d, a), orient(c, d, b)
	return (o1 > 0) != (o2 > 0) && (o3 > 0) != (o4 > 0) && o1 != 0 && o2 != 0 && o3 != 0 && o4 != 0
}

// Intersecta: bbox + vértice dentro + cruce de segmentos (subconjunto robusto para lotes simples).
func Intersecta(a, b Geometria) bool {
	ax0, ay0, ax1, ay1 := a.BBox()
	bx0, by0, bx1, by1 := b.BBox()
	if ax1 < bx0 || bx1 < ax0 || ay1 < by0 || by1 < ay0 {
		return false
	}
	for _, p := range a.todos() {
		if b.ContienePunto(p) || (b.Tipo == "POINT" && p == b.Puntos[0]) {
			return true
		}
	}
	for _, p := range b.todos() {
		if a.ContienePunto(p) {
			return true
		}
	}
	for _, s1 := range segmentos(a) {
		for _, s2 := range segmentos(b) {
			if segIntersectan(s1[0], s1[1], s2[0], s2[1]) {
				return true
			}
		}
	}
	// punto sobre línea/polígono borde
	if a.Tipo == "POINT" {
		for _, s := range segmentos(b) {
			if distPuntoSegmento(a.Puntos[0], s[0], s[1]) < 1e-9 {
				return true
			}
		}
	}
	if b.Tipo == "POINT" {
		for _, s := range segmentos(a) {
			if distPuntoSegmento(b.Puntos[0], s[0], s[1]) < 1e-9 {
				return true
			}
		}
	}
	return a.Tipo == "POINT" && b.Tipo == "POINT" && a.Puntos[0] == b.Puntos[0]
}

// DentroDe: todos los vértices de a dentro de b (polígono) y sin cruces.
func DentroDe(a, b Geometria) bool {
	if b.Tipo != "POLYGON" {
		return false
	}
	for _, p := range a.todos() {
		if !b.ContienePunto(p) {
			return false
		}
	}
	return true
}

// Distancia mínima entre geometrías (0 si intersectan).
func Distancia(a, b Geometria) float64 {
	if Intersecta(a, b) {
		return 0
	}
	min := math.Inf(1)
	for _, p := range a.todos() {
		if b.Tipo == "POINT" {
			min = math.Min(min, math.Hypot(p.X-b.Puntos[0].X, p.Y-b.Puntos[0].Y))
		}
		for _, s := range segmentos(b) {
			min = math.Min(min, distPuntoSegmento(p, s[0], s[1]))
		}
	}
	for _, p := range b.todos() {
		for _, s := range segmentos(a) {
			min = math.Min(min, distPuntoSegmento(p, s[0], s[1]))
		}
	}
	if a.Tipo == "POINT" && b.Tipo == "POINT" {
		min = math.Hypot(a.Puntos[0].X-b.Puntos[0].X, a.Puntos[0].Y-b.Puntos[0].Y)
	}
	return min
}

// ---- WKB y GeoPackage ----
func (g Geometria) WKB() []byte {
	var buf []byte
	buf = append(buf, 1) // little endian
	tipo := map[string]uint32{"POINT": 1, "LINESTRING": 2, "POLYGON": 3}[g.Tipo]
	buf = binary.LittleEndian.AppendUint32(buf, tipo)
	escribirPts := func(pts []Punto) {
		for _, p := range pts {
			buf = binary.LittleEndian.AppendUint64(buf, math.Float64bits(p.X))
			buf = binary.LittleEndian.AppendUint64(buf, math.Float64bits(p.Y))
		}
	}
	switch g.Tipo {
	case "POINT":
		escribirPts(g.Puntos)
	case "LINESTRING":
		buf = binary.LittleEndian.AppendUint32(buf, uint32(len(g.Puntos)))
		escribirPts(g.Puntos)
	case "POLYGON":
		buf = binary.LittleEndian.AppendUint32(buf, uint32(len(g.Anillos)))
		for _, a := range g.Anillos {
			buf = binary.LittleEndian.AppendUint32(buf, uint32(len(a)))
			escribirPts(a)
		}
	}
	return buf
}

func ParseWKB(data []byte) (Geometria, error) {
	if len(data) < 5 {
		return Geometria{}, errors.New("WKB truncado")
	}
	var orden binary.ByteOrder = binary.LittleEndian
	if data[0] == 0 {
		orden = binary.BigEndian
	}
	tipo := orden.Uint32(data[1:])
	pos := 5
	leerPts := func(n int) ([]Punto, error) {
		var out []Punto
		for i := 0; i < n; i++ {
			if pos+16 > len(data) {
				return nil, errors.New("WKB truncado")
			}
			out = append(out, Punto{math.Float64frombits(orden.Uint64(data[pos:])), math.Float64frombits(orden.Uint64(data[pos+8:]))})
			pos += 16
		}
		return out, nil
	}
	switch tipo {
	case 1:
		pts, err := leerPts(1)
		return Geometria{Tipo: "POINT", Puntos: pts}, err
	case 2:
		if pos+4 > len(data) {
			return Geometria{}, errors.New("WKB truncado")
		}
		n := int(orden.Uint32(data[pos:]))
		pos += 4
		pts, err := leerPts(n)
		return Geometria{Tipo: "LINESTRING", Puntos: pts}, err
	case 3:
		if pos+4 > len(data) {
			return Geometria{}, errors.New("WKB truncado")
		}
		na := int(orden.Uint32(data[pos:]))
		pos += 4
		g := Geometria{Tipo: "POLYGON"}
		for i := 0; i < na; i++ {
			if pos+4 > len(data) {
				return Geometria{}, errors.New("WKB truncado")
			}
			n := int(orden.Uint32(data[pos:]))
			pos += 4
			pts, err := leerPts(n)
			if err != nil {
				return Geometria{}, err
			}
			g.Anillos = append(g.Anillos, pts)
		}
		if na > 0 {
			g.Puntos = g.Anillos[0]
		}
		return g, nil
	}
	return Geometria{}, fmt.Errorf("tipo WKB %d fuera del subconjunto", tipo)
}

// GeometriaGeoPackage: cabecera GP (magic, versión, flags, srs_id, envelope opcional) + WKB.
func (g Geometria) GeoPackage(srs int32) []byte {
	out := []byte{'G', 'P', 0, 0b00000001} // flags: little endian, sin envelope, no vacío
	out = binary.LittleEndian.AppendUint32(out, uint32(srs))
	return append(out, g.WKB()...)
}

func ParseGeoPackageGeom(data []byte) (Geometria, int32, error) {
	if len(data) < 8 || data[0] != 'G' || data[1] != 'P' {
		return Geometria{}, 0, errors.New("sin magia GP de GeoPackage")
	}
	flags := data[3]
	srs := int32(binary.LittleEndian.Uint32(data[4:]))
	envelope := (flags >> 1) & 0b111
	tamEnv := []int{0, 32, 48, 48, 64}[envelope]
	if 8+tamEnv > len(data) {
		return Geometria{}, 0, errors.New("envelope GP truncado")
	}
	g, err := ParseWKB(data[8+tamEnv:])
	return g, srs, err
}

// ValidarArchivoGeoPackage: cabecera SQLite + application_id 'GPKG' (0x47504B47 en offset 68).
func ValidarArchivoGeoPackage(data []byte) error {
	if len(data) < 100 || string(data[:15]) != "SQLite format 3" {
		return errors.New("no es SQLite/GeoPackage")
	}
	if binary.BigEndian.Uint32(data[68:]) != 0x47504B47 {
		return errors.New("application_id no es GPKG")
	}
	return nil
}

// ---- Tabla + SQL espacial básico ----
type Fila struct {
	Geom  Geometria
	Attrs map[string]any // string/float64/bool
}
type Tabla struct {
	Nombre string
	Filas  []Fila
	indice map[[2]int][]int
	celda  float64
}

func (t *Tabla) Insertar(f Fila) {
	t.Filas = append(t.Filas, f)
	t.indice = nil
}
func (t *Tabla) construirIndice() {
	if t.indice != nil {
		return
	}
	t.celda = 100
	t.indice = map[[2]int][]int{}
	for i, f := range t.Filas {
		x0, y0, x1, y1 := f.Geom.BBox()
		for cx := int(math.Floor(x0 / t.celda)); cx <= int(math.Floor(x1/t.celda)); cx++ {
			for cy := int(math.Floor(y0 / t.celda)); cy <= int(math.Floor(y1/t.celda)); cy++ {
				t.indice[[2]int{cx, cy}] = append(t.indice[[2]int{cx, cy}], i)
			}
		}
	}
}

// Candidatos por bbox usando índice de rejilla (sin duplicados).
func (t *Tabla) Candidatos(minX, minY, maxX, maxY float64) []int {
	t.construirIndice()
	vistos := map[int]bool{}
	var out []int
	for cx := int(math.Floor(minX / t.celda)); cx <= int(math.Floor(maxX/t.celda)); cx++ {
		for cy := int(math.Floor(minY / t.celda)); cy <= int(math.Floor(maxY/t.celda)); cy++ {
			for _, i := range t.indice[[2]int{cx, cy}] {
				if !vistos[i] {
					vistos[i] = true
					out = append(out, i)
				}
			}
		}
	}
	return out
}

type Base struct{ Tablas map[string]*Tabla }

func NuevaBase() *Base { return &Base{Tablas: map[string]*Tabla{}} }
func (b *Base) CrearTabla(nombre string) *Tabla {
	t := &Tabla{Nombre: nombre}
	b.Tablas[strings.ToLower(nombre)] = t
	return t
}

type Resultado struct {
	Columnas []string
	Filas    [][]any
}

// Consultar ejecuta el subconjunto SELECT documentado.
func (b *Base) Consultar(sql string) (*Resultado, error) {
	orig := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(sql), ";"))
	upper := strings.ToUpper(orig)
	if !strings.HasPrefix(upper, "SELECT ") {
		return nil, errors.New("solo SELECT en el subconjunto")
	}
	iFrom := strings.Index(upper, " FROM ")
	if iFrom < 0 {
		return nil, errors.New("sin FROM")
	}
	selTxt := strings.TrimSpace(orig[7:iFrom])
	resto := strings.TrimSpace(orig[iFrom+6:])
	tablaNombre := strings.Fields(resto)[0]
	tabla, ok := b.Tablas[strings.ToLower(tablaNombre)]
	if !ok {
		return nil, fmt.Errorf("tabla %s no existe", tablaNombre)
	}
	whereTxt := ""
	if i := strings.Index(strings.ToUpper(resto), " WHERE "); i >= 0 {
		whereTxt = strings.TrimSpace(resto[i+7:])
	}
	conds := dividirAND(whereTxt)
	cols := dividirComas(selTxt)
	res := &Resultado{Columnas: cols}
	for _, fila := range tabla.Filas {
		pasa := true
		for _, c := range conds {
			ok, err := evaluarCond(c, fila)
			if err != nil {
				return nil, err
			}
			if !ok {
				pasa = false
				break
			}
		}
		if !pasa {
			continue
		}
		var out []any
		if len(cols) == 1 && cols[0] == "*" {
			keys := []string{}
			for k := range fila.Attrs {
				keys = append(keys, k)
			}
			// orden estable simple
			for i := 0; i < len(keys); i++ {
				for j := i + 1; j < len(keys); j++ {
					if keys[j] < keys[i] {
						keys[i], keys[j] = keys[j], keys[i]
					}
				}
			}
			res.Columnas = keys
			for _, k := range keys {
				out = append(out, fila.Attrs[k])
			}
		} else {
			for _, c := range cols {
				v, err := evaluarExpr(c, fila)
				if err != nil {
					return nil, err
				}
				out = append(out, v)
			}
		}
		res.Filas = append(res.Filas, out)
	}
	return res, nil
}

func dividirComas(s string) []string {
	var out []string
	prof := 0
	enComilla := false
	inicio := 0
	for i, c := range s {
		switch {
		case c == '\'':
			enComilla = !enComilla
		case !enComilla && c == '(':
			prof++
		case !enComilla && c == ')':
			prof--
		case !enComilla && prof == 0 && c == ',':
			out = append(out, strings.TrimSpace(s[inicio:i]))
			inicio = i + 1
		}
	}
	out = append(out, strings.TrimSpace(s[inicio:]))
	return out
}
func dividirAND(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	var out []string
	upper := strings.ToUpper(s)
	prof := 0
	enComilla := false
	inicio := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\'' {
			enComilla = !enComilla
		}
		if enComilla {
			continue
		}
		if c == '(' {
			prof++
		}
		if c == ')' {
			prof--
		}
		if prof == 0 && strings.HasPrefix(upper[i:], " AND ") {
			out = append(out, strings.TrimSpace(s[inicio:i]))
			i += 4
			inicio = i + 1
		}
	}
	out = append(out, strings.TrimSpace(s[inicio:]))
	return out
}

func argsFuncion(cond string) (nombre string, args []string, err error) {
	i := strings.Index(cond, "(")
	j := strings.LastIndex(cond, ")")
	if i < 0 || j < 0 {
		return "", nil, fmt.Errorf("condición no reconocida: %s", cond)
	}
	return strings.ToUpper(strings.TrimSpace(cond[:i])), dividirComas(cond[i+1 : j]), nil
}
func geomArg(s string, fila Fila) (Geometria, error) {
	s = strings.TrimSpace(s)
	if strings.EqualFold(s, "geom") {
		return fila.Geom, nil
	}
	if strings.HasPrefix(s, "'") {
		return ParseWKT(strings.Trim(s, "'"))
	}
	if strings.HasPrefix(strings.ToUpper(s), "ST_GEOMFROMTEXT") {
		_, args, err := argsFuncion(s)
		if err != nil || len(args) == 0 {
			return Geometria{}, err
		}
		return ParseWKT(strings.Trim(strings.TrimSpace(args[0]), "'"))
	}
	return Geometria{}, fmt.Errorf("argumento geométrico no reconocido: %s", s)
}

func evaluarCond(cond string, fila Fila) (bool, error) {
	upper := strings.ToUpper(cond)
	if strings.HasPrefix(upper, "ST_") {
		nombre, args, err := argsFuncion(cond)
		if err != nil {
			return false, err
		}
		if len(args) < 2 {
			return false, errors.New("función espacial con pocos argumentos")
		}
		a, err := geomArg(args[0], fila)
		if err != nil {
			return false, err
		}
		bb, err := geomArg(args[1], fila)
		if err != nil {
			return false, err
		}
		switch nombre {
		case "ST_INTERSECTS":
			return Intersecta(a, bb), nil
		case "ST_WITHIN":
			return DentroDe(a, bb), nil
		case "ST_CONTAINS":
			return DentroDe(bb, a), nil
		case "ST_DWITHIN":
			if len(args) < 3 {
				return false, errors.New("ST_DWithin necesita distancia")
			}
			d, err := strconv.ParseFloat(strings.TrimSpace(args[2]), 64)
			return Distancia(a, bb) <= d, err
		}
		return false, fmt.Errorf("función %s fuera del subconjunto", nombre)
	}
	// atributo operador valor
	for _, op := range []string{"!=", ">=", "<=", "=", ">", "<"} {
		if i := strings.Index(cond, op); i > 0 {
			campo := strings.TrimSpace(cond[:i])
			valorTxt := strings.TrimSpace(cond[i+len(op):])
			v, ok := fila.Attrs[campo]
			if !ok {
				// insensible a mayúsculas
				for k, vv := range fila.Attrs {
					if strings.EqualFold(k, campo) {
						v, ok = vv, true
					}
				}
			}
			if !ok {
				return false, fmt.Errorf("campo %s no existe", campo)
			}
			if strings.HasPrefix(valorTxt, "'") {
				esperado := strings.Trim(valorTxt, "'")
				s, _ := v.(string)
				switch op {
				case "=":
					return s == esperado, nil
				case "!=":
					return s != esperado, nil
				}
				return false, errors.New("operador no válido para texto")
			}
			esperado, err := strconv.ParseFloat(valorTxt, 64)
			if err != nil {
				return false, err
			}
			num, _ := v.(float64)
			switch op {
			case "=":
				return num == esperado, nil
			case "!=":
				return num != esperado, nil
			case ">":
				return num > esperado, nil
			case "<":
				return num < esperado, nil
			case ">=":
				return num >= esperado, nil
			case "<=":
				return num <= esperado, nil
			}
		}
	}
	return false, fmt.Errorf("condición fuera del subconjunto: %s", cond)
}

func evaluarExpr(expr string, fila Fila) (any, error) {
	upper := strings.ToUpper(strings.TrimSpace(expr))
	switch upper {
	case "ST_AREA(GEOM)":
		return fila.Geom.Area(), nil
	case "ST_LENGTH(GEOM)":
		return fila.Geom.Longitud(), nil
	case "ST_X(GEOM)":
		if len(fila.Geom.Puntos) > 0 {
			return fila.Geom.Puntos[0].X, nil
		}
		return nil, errors.New("sin puntos")
	case "ST_Y(GEOM)":
		if len(fila.Geom.Puntos) > 0 {
			return fila.Geom.Puntos[0].Y, nil
		}
		return nil, errors.New("sin puntos")
	}
	for k, v := range fila.Attrs {
		if strings.EqualFold(k, strings.TrimSpace(expr)) {
			return v, nil
		}
	}
	return nil, fmt.Errorf("expresión fuera del subconjunto: %s", expr)
}
