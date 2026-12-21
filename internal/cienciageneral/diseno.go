package cienciageneral

import (
	"fmt"
	"sort"
	"strings"
)

// Parcela es una unidad experimental del libro de campo.
type Parcela struct {
	Numero           int    // número de parcela (101, 102, ... por bloque si SerieBloque)
	Bloque           int    // 1..B (0 en diseño completamente al azar)
	Fila             int    // fila en el croquis (0-based)
	Columna          int    // columna en el croquis (0-based)
	Tratamiento      string // etiqueta del tratamiento (o combinación factorial)
	ParcelaPrincipal string // en parcelas divididas: nivel del factor principal
	Subparcela       string // en parcelas divididas: nivel del factor secundario
}

// Diseno es un diseño experimental con su croquis y libro de campo.
type Diseno struct {
	Tipo     string // "DBCA", "DCA", "factorial-DBCA", "parcelas-divididas"
	Parcelas []Parcela
	// Croquis es la rejilla fila x columna con la etiqueta de cada parcela
	// ("" si la celda no existe). En DBCA cada fila es un bloque.
	Croquis [][]string
	Semilla int64
}

func validarEtiquetas(etiquetas []string, nombre string) error {
	if len(etiquetas) == 0 {
		return errf("%s sin niveles", nombre)
	}
	vistos := map[string]bool{}
	for _, e := range etiquetas {
		if strings.TrimSpace(e) == "" {
			return errf("%s con nivel vacío", nombre)
		}
		if vistos[e] {
			return errf("%s con nivel duplicado %q", nombre, e)
		}
		vistos[e] = true
	}
	return nil
}

// DisenoDBCA genera un diseño en bloques completos al azar: cada bloque
// contiene todos los tratamientos en orden aleatorio sembrado. El croquis
// pone cada bloque como una fila. serieBloque numera 101.., 201.. como en
// los libros de campo clásicos; si es false numera 1..N en orden de bloque.
func DisenoDBCA(tratamientos []string, bloques int, semilla int64, serieBloque bool) (*Diseno, error) {
	if err := validarEtiquetas(tratamientos, "tratamientos"); err != nil {
		return nil, err
	}
	if bloques < 1 {
		return nil, errf("bloques debe ser >= 1")
	}
	r := nuevoRNG(semilla)
	d := &Diseno{Tipo: "DBCA", Semilla: semilla}
	t := len(tratamientos)
	for b := 0; b < bloques; b++ {
		orden := make([]int, t)
		for i := range orden {
			orden[i] = i
		}
		r.shuffle(orden)
		fila := make([]string, t)
		for col, ti := range orden {
			num := b*t + col + 1
			if serieBloque {
				num = (b+1)*100 + col + 1
			}
			d.Parcelas = append(d.Parcelas, Parcela{
				Numero: num, Bloque: b + 1, Fila: b, Columna: col,
				Tratamiento: tratamientos[ti],
			})
			fila[col] = tratamientos[ti]
		}
		d.Croquis = append(d.Croquis, fila)
	}
	return d, nil
}

// DisenoDCA genera un diseño completamente al azar con repeticiones por
// tratamiento, dispuesto en filas de `columnas` parcelas (0 = una fila).
func DisenoDCA(tratamientos []string, repeticiones, columnas int, semilla int64) (*Diseno, error) {
	if err := validarEtiquetas(tratamientos, "tratamientos"); err != nil {
		return nil, err
	}
	if repeticiones < 1 {
		return nil, errf("repeticiones debe ser >= 1")
	}
	var lista []string
	for _, tr := range tratamientos {
		for i := 0; i < repeticiones; i++ {
			lista = append(lista, tr)
		}
	}
	r := nuevoRNG(semilla)
	idx := make([]int, len(lista))
	for i := range idx {
		idx[i] = i
	}
	r.shuffle(idx)
	if columnas <= 0 {
		columnas = len(lista)
	}
	d := &Diseno{Tipo: "DCA", Semilla: semilla}
	for pos, ii := range idx {
		fila, col := pos/columnas, pos%columnas
		for len(d.Croquis) <= fila {
			d.Croquis = append(d.Croquis, make([]string, columnas))
		}
		d.Croquis[fila][col] = lista[ii]
		d.Parcelas = append(d.Parcelas, Parcela{
			Numero: pos + 1, Fila: fila, Columna: col, Tratamiento: lista[ii],
		})
	}
	return d, nil
}

// Factor es un factor experimental con sus niveles.
type Factor struct {
	Nombre  string
	Niveles []string
}

// CombinacionesFactorial devuelve todas las combinaciones de niveles en
// orden lexicográfico por factor, etiquetadas "A1B2..." uniendo niveles
// con el separador dado (p. ej. "N100·P50").
func CombinacionesFactorial(factores []Factor, separador string) ([]string, error) {
	if len(factores) == 0 {
		return nil, errf("sin factores")
	}
	combos := []string{""}
	for _, f := range factores {
		if err := validarEtiquetas(f.Niveles, "factor "+f.Nombre); err != nil {
			return nil, err
		}
		var nuevas []string
		for _, c := range combos {
			for _, nivel := range f.Niveles {
				if c == "" {
					nuevas = append(nuevas, nivel)
				} else {
					nuevas = append(nuevas, c+separador+nivel)
				}
			}
		}
		combos = nuevas
	}
	return combos, nil
}

// DisenoFactorialDBCA: factorial completo aleatorizado dentro de cada
// bloque (bloque completo con todas las combinaciones).
func DisenoFactorialDBCA(factores []Factor, bloques int, semilla int64) (*Diseno, error) {
	combos, err := CombinacionesFactorial(factores, "·")
	if err != nil {
		return nil, err
	}
	d, err := DisenoDBCA(combos, bloques, semilla, true)
	if err != nil {
		return nil, err
	}
	d.Tipo = "factorial-DBCA"
	return d, nil
}

// DisenoParcelasDivididas: factor principal aleatorizado a parcelas
// principales dentro de cada bloque; factor secundario aleatorizado a
// subparcelas dentro de cada parcela principal. El croquis pone cada
// bloque como fila y las subparcelas contiguas por parcela principal.
func DisenoParcelasDivididas(principal, secundario Factor, bloques int, semilla int64) (*Diseno, error) {
	if err := validarEtiquetas(principal.Niveles, "factor principal"); err != nil {
		return nil, err
	}
	if err := validarEtiquetas(secundario.Niveles, "factor secundario"); err != nil {
		return nil, err
	}
	if bloques < 1 {
		return nil, errf("bloques debe ser >= 1")
	}
	r := nuevoRNG(semilla)
	d := &Diseno{Tipo: "parcelas-divididas", Semilla: semilla}
	np, ns := len(principal.Niveles), len(secundario.Niveles)
	for b := 0; b < bloques; b++ {
		ordenP := make([]int, np)
		for i := range ordenP {
			ordenP[i] = i
		}
		r.shuffle(ordenP)
		fila := make([]string, 0, np*ns)
		col := 0
		for _, pi := range ordenP {
			ordenS := make([]int, ns)
			for i := range ordenS {
				ordenS[i] = i
			}
			r.shuffle(ordenS)
			for _, si := range ordenS {
				etiqueta := principal.Niveles[pi] + "·" + secundario.Niveles[si]
				d.Parcelas = append(d.Parcelas, Parcela{
					Numero: (b+1)*100 + col + 1, Bloque: b + 1, Fila: b, Columna: col,
					Tratamiento:      etiqueta,
					ParcelaPrincipal: principal.Niveles[pi],
					Subparcela:       secundario.Niveles[si],
				})
				fila = append(fila, etiqueta)
				col++
			}
		}
		d.Croquis = append(d.Croquis, fila)
	}
	return d, nil
}

// LibroCampoCSV devuelve el libro de campo en CSV (parcela, bloque, fila,
// columna, tratamiento y, si aplica, parcela principal y subparcela),
// listo para imprimir o llevar a la finca.
func (d *Diseno) LibroCampoCSV() string {
	var sb strings.Builder
	divididas := d.Tipo == "parcelas-divididas"
	if divididas {
		sb.WriteString("parcela,bloque,fila,columna,parcela_principal,subparcela,tratamiento\n")
	} else {
		sb.WriteString("parcela,bloque,fila,columna,tratamiento\n")
	}
	parcelas := append([]Parcela(nil), d.Parcelas...)
	sort.Slice(parcelas, func(i, j int) bool {
		if parcelas[i].Bloque != parcelas[j].Bloque {
			return parcelas[i].Bloque < parcelas[j].Bloque
		}
		return parcelas[i].Columna < parcelas[j].Columna
	})
	csvEsc := func(s string) string {
		if strings.ContainsAny(s, ",\"\n") {
			return "\"" + strings.ReplaceAll(s, "\"", "\"\"") + "\""
		}
		return s
	}
	for _, p := range parcelas {
		if divididas {
			fmt.Fprintf(&sb, "%d,%d,%d,%d,%s,%s,%s\n", p.Numero, p.Bloque, p.Fila+1, p.Columna+1,
				csvEsc(p.ParcelaPrincipal), csvEsc(p.Subparcela), csvEsc(p.Tratamiento))
		} else {
			fmt.Fprintf(&sb, "%d,%d,%d,%d,%s\n", p.Numero, p.Bloque, p.Fila+1, p.Columna+1, csvEsc(p.Tratamiento))
		}
	}
	return sb.String()
}

// CroquisTexto dibuja el croquis como tabla de texto alineada.
func (d *Diseno) CroquisTexto() string {
	ancho := 0
	for _, fila := range d.Croquis {
		for _, c := range fila {
			if len([]rune(c)) > ancho {
				ancho = len([]rune(c))
			}
		}
	}
	var sb strings.Builder
	for i, fila := range d.Croquis {
		if d.Tipo != "DCA" {
			fmt.Fprintf(&sb, "Bloque %d |", i+1)
		} else {
			sb.WriteString("|")
		}
		for _, c := range fila {
			fmt.Fprintf(&sb, " %-*s |", ancho, c)
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// CroquisSVG dibuja el croquis como SVG con celdas coloreadas por
// tratamiento (paleta categórica propia, determinista).
func (d *Diseno) CroquisSVG(anchoCelda, altoCelda int) string {
	if anchoCelda <= 0 {
		anchoCelda = 90
	}
	if altoCelda <= 0 {
		altoCelda = 44
	}
	cols := 0
	unicos := map[string]int{}
	var orden []string
	for _, fila := range d.Croquis {
		if len(fila) > cols {
			cols = len(fila)
		}
		for _, c := range fila {
			if c == "" {
				continue
			}
			if _, ok := unicos[c]; !ok {
				unicos[c] = len(orden)
				orden = append(orden, c)
			}
		}
	}
	paleta := paletaCategorica()
	W := cols * anchoCelda
	H := len(d.Croquis) * altoCelda
	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`, W, H, W, H)
	sb.WriteString(`<rect width="100%" height="100%" fill="white"/>`)
	for i, fila := range d.Croquis {
		for j, c := range fila {
			if c == "" {
				continue
			}
			color := paleta[unicos[c]%len(paleta)]
			fmt.Fprintf(&sb, `<rect x="%d" y="%d" width="%d" height="%d" fill="%s" stroke="white"/>`,
				j*anchoCelda, i*altoCelda, anchoCelda, altoCelda, color)
			fmt.Fprintf(&sb, `<text x="%d" y="%d" font-family="sans-serif" font-size="12" text-anchor="middle" fill="white">%s</text>`,
				j*anchoCelda+anchoCelda/2, i*altoCelda+altoCelda/2+4, escaparXML(c))
		}
	}
	sb.WriteString("</svg>")
	return sb.String()
}

func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;")
	return r.Replace(s)
}

func paletaCategorica() []string {
	return []string{"#2e7d32", "#1565c0", "#ef6c00", "#6a1b9a", "#00838f",
		"#ad1457", "#558b2f", "#283593", "#d84315", "#00695c",
		"#4527a0", "#9e9d24", "#0277bd", "#c62828", "#37474f"}
}
