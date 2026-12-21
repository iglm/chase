package nlp

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Entity es una entidad detectada por reglas. Start/End son offsets en
// bytes sobre el texto original. Value es el valor numérico principal
// (dosis) y ValueMax el extremo superior si era un rango.
type Entity struct {
	Type     string // "dosis", "fecha" o "producto"
	Text     string
	Start    int
	End      int
	Value    float64
	ValueMax float64
	Unit     string
}

var (
	reFechaISO   = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}\b`)
	reFechaDMY   = regexp.MustCompile(`\b\d{1,2}/\d{1,2}/\d{2,4}\b`)
	reFechaLarga = regexp.MustCompile(`(?i)\b\d{1,2}\s+de\s+(enero|febrero|marzo|abril|mayo|junio|julio|agosto|septiembre|setiembre|octubre|noviembre|diciembre)(\s+de\s+\d{4})?\b`)
	// Número (coma o punto decimal), rango opcional y unidad agronómica.
	reDosis = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)(?:\s*[-–a]\s*(\d+(?:[.,]\d+)?))?\s*(kg/ha|g/ha|t/ha|l/ha|plantas/ha|sacos/ha|bultos/ha|ml/l|cc/l|g/l|mg/l|mg/kg|g/kg|kg|mg|ml|cc|ppm|%|g|l)`)
)

// ProductosAgro es el diccionario por defecto de productos e insumos
// que ExtractEntities reconoce (insensible a mayúsculas y acentos en
// la comparación de bordes; el texto devuelto es el original).
var ProductosAgro = []string{
	"urea", "DAP", "KCl", "Basacote", "glifosato", "paraquat",
	"mancozeb", "clorpirifos", "cipermetrina", "imidacloprid",
	"cal calcítica", "cal dolomítica", "yeso agrícola", "leonardita",
	"ácidos húmicos", "sulfato de amonio", "nitrato de amonio",
	"fosfato diamónico", "cloruro de potasio", "superfosfato triple",
	"roca fosfórica", "gallinaza", "compost", "lombricompost",
	"Beauveria bassiana", "Trichoderma", "Bacillus thuringiensis",
	"aceite mineral", "jabón potásico", "caldo bordelés",
	"oxicloruro de cobre", "azufre", "bórax", "sulfato de zinc",
	"sulfato de magnesio", "quelato de hierro",
}

func bordeOK(text string, start, end int) bool {
	if start > 0 {
		r, _ := lastRune(text[:start])
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return false
		}
	}
	if end < len(text) {
		r, _ := firstRune(text[end:])
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func firstRune(s string) (rune, int) {
	for _, r := range s {
		return r, len(string(r))
	}
	return 0, 0
}

func lastRune(s string) (rune, int) {
	var last rune
	for _, r := range s {
		last = r
	}
	return last, len(string(last))
}

func parseNumero(s string) float64 {
	v, _ := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
	return v
}

// ExtractEntities detecta dosis, fechas y productos del diccionario
// por defecto.
func ExtractEntities(text string) []Entity {
	return ExtractEntitiesWithProducts(text, ProductosAgro)
}

// ExtractEntitiesWithProducts igual, con diccionario de productos
// propio (nil = sin productos). Los solapes se resuelven quedándose
// con la coincidencia más larga que empieza antes; la salida va en
// orden de aparición.
func ExtractEntitiesWithProducts(text string, productos []string) []Entity {
	var todas []Entity
	for _, re := range []*regexp.Regexp{reFechaISO, reFechaDMY, reFechaLarga} {
		for _, m := range re.FindAllStringIndex(text, -1) {
			todas = append(todas, Entity{
				Type: "fecha", Text: text[m[0]:m[1]], Start: m[0], End: m[1],
			})
		}
	}
	for _, m := range reDosis.FindAllStringSubmatchIndex(text, -1) {
		if !bordeOK(text, m[0], m[1]) {
			continue
		}
		e := Entity{
			Type: "dosis", Text: text[m[0]:m[1]], Start: m[0], End: m[1],
			Value: parseNumero(text[m[2]:m[3]]),
			Unit:  text[m[6]:m[7]],
		}
		if m[4] >= 0 {
			e.ValueMax = parseNumero(text[m[4]:m[5]])
		}
		todas = append(todas, e)
	}
	plegado := Fold(text)
	for _, prod := range productos {
		busca := Fold(prod)
		if busca == "" {
			continue
		}
		desde := 0
		for {
			idx := strings.Index(plegado[desde:], busca)
			if idx < 0 {
				break
			}
			start := desde + idx
			end := start + len(busca)
			// Fold conserva el número de runas pero no de bytes si había
			// acentos: se remapea por runas.
			rs, re := byteOffsetsPorRunas(text, plegado, start, end)
			if rs >= 0 && bordeOK(text, rs, re) {
				todas = append(todas, Entity{
					Type: "producto", Text: text[rs:re], Start: rs, End: re,
				})
			}
			desde = start + 1
		}
	}
	// Resolución de solapes: antes primero, más larga primero.
	sort.Slice(todas, func(a, b int) bool {
		if todas[a].Start != todas[b].Start {
			return todas[a].Start < todas[b].Start
		}
		return todas[a].End > todas[b].End
	})
	var out []Entity
	finOcupado := -1
	for _, e := range todas {
		if e.Start < finOcupado {
			continue
		}
		out = append(out, e)
		finOcupado = e.End
	}
	return out
}

// byteOffsetsPorRunas convierte offsets en bytes sobre el texto
// plegado a offsets en bytes sobre el original, contando runas
// (Fold mapea runa a runa).
func byteOffsetsPorRunas(original, plegado string, start, end int) (int, int) {
	runaStart := len([]rune(plegado[:start]))
	runaEnd := runaStart + len([]rune(plegado[start:end]))
	offsets := []int{}
	for i := range original {
		offsets = append(offsets, i)
	}
	offsets = append(offsets, len(original))
	if runaEnd > len(offsets)-1 {
		return -1, -1
	}
	return offsets[runaStart], offsets[runaEnd]
}
