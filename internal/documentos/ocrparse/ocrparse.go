// Paquete ocrparse: parseo de la salida de un motor OCR externo
// (capacidad 9): TSV de Tesseract y hOCR. No incluye motor OCR:
// eso sigue siendo externo (Tesseract u otro), como declara la
// evaluación. Solo biblioteca estándar.
package ocrparse

import (
	"bufio"
	"fmt"
	"html"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Palabra reconocida con su caja y confianza (0-100; -1 si el
// motor no la reporta).
type Palabra struct {
	Texto     string
	Confianza float64
	X0, Y0    int
	X1, Y1    int
	Pagina    int
	Bloque    int
	Parrafo   int
	Linea     int
}

type Resultado struct {
	AnchoPagina int
	AltoPagina  int
	Palabras    []Palabra
}

// Texto reconstruye líneas: agrupa por (página, bloque, párrafo,
// línea) en TSV; en hOCR la línea se infiere por solape vertical.
func (r *Resultado) Texto() string {
	type clave struct{ pag, blo, par, lin int }
	grupos := map[clave][]Palabra{}
	var orden []clave
	for _, p := range r.Palabras {
		k := clave{p.Pagina, p.Bloque, p.Parrafo, p.Linea}
		if _, ok := grupos[k]; !ok {
			orden = append(orden, k)
		}
		grupos[k] = append(grupos[k], p)
	}
	sort.Slice(orden, func(i, j int) bool {
		a, b := orden[i], orden[j]
		if a.pag != b.pag {
			return a.pag < b.pag
		}
		if a.blo != b.blo {
			return a.blo < b.blo
		}
		if a.par != b.par {
			return a.par < b.par
		}
		return a.lin < b.lin
	})
	var lineas []string
	for _, k := range orden {
		palabras := grupos[k]
		sort.SliceStable(palabras, func(i, j int) bool { return palabras[i].X0 < palabras[j].X0 })
		var textos []string
		for _, p := range palabras {
			textos = append(textos, p.Texto)
		}
		lineas = append(lineas, strings.Join(textos, " "))
	}
	return strings.Join(lineas, "\n")
}

// FiltrarConfianza devuelve una copia solo con palabras de
// confianza >= minima (las de confianza -1 quedan fuera si
// minima > -1).
func (r *Resultado) FiltrarConfianza(minima float64) *Resultado {
	salida := &Resultado{AnchoPagina: r.AnchoPagina, AltoPagina: r.AltoPagina}
	for _, p := range r.Palabras {
		if p.Confianza >= minima {
			salida.Palabras = append(salida.Palabras, p)
		}
	}
	return salida
}

// ConfianzaMedia promedia las confianzas reportadas (>= 0).
func (r *Resultado) ConfianzaMedia() float64 {
	suma, n := 0.0, 0
	for _, p := range r.Palabras {
		if p.Confianza >= 0 {
			suma += p.Confianza
			n++
		}
	}
	if n == 0 {
		return -1
	}
	return suma / float64(n)
}

// ParsearTSV lee la salida `tesseract ... tsv`: cabecera con
// level, page_num, block_num, par_num, line_num, word_num, left,
// top, width, height, conf, text. Se conservan las palabras
// (level 5) con texto; el tamaño de página sale del level 1.
func ParsearTSV(r io.Reader) (*Resultado, error) {
	esc := bufio.NewScanner(r)
	esc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	if !esc.Scan() {
		return nil, fmt.Errorf("ocrparse: TSV vacío")
	}
	cabecera := strings.Split(strings.TrimRight(esc.Text(), "\r"), "\t")
	col := map[string]int{}
	for i, nombre := range cabecera {
		col[strings.TrimSpace(nombre)] = i
	}
	for _, necesaria := range []string{"level", "left", "top", "width", "height", "conf", "text"} {
		if _, ok := col[necesaria]; !ok {
			return nil, fmt.Errorf("ocrparse: TSV sin columna %s", necesaria)
		}
	}
	res := &Resultado{}
	entero := func(campos []string, nombre string) int {
		if i, ok := col[nombre]; ok && i < len(campos) {
			n, _ := strconv.Atoi(strings.TrimSpace(campos[i]))
			return n
		}
		return 0
	}
	for esc.Scan() {
		linea := strings.TrimRight(esc.Text(), "\r")
		if linea == "" {
			continue
		}
		campos := strings.Split(linea, "\t")
		nivel := entero(campos, "level")
		if nivel == 1 {
			res.AnchoPagina = entero(campos, "width")
			res.AltoPagina = entero(campos, "height")
			continue
		}
		if nivel != 5 {
			continue
		}
		texto := ""
		if i := col["text"]; i < len(campos) {
			texto = strings.Join(campos[i:], "\t")
		}
		texto = strings.TrimSpace(texto)
		if texto == "" {
			continue
		}
		conf, _ := strconv.ParseFloat(strings.TrimSpace(campos[col["conf"]]), 64)
		x, y := entero(campos, "left"), entero(campos, "top")
		res.Palabras = append(res.Palabras, Palabra{
			Texto: texto, Confianza: conf,
			X0: x, Y0: y,
			X1: x + entero(campos, "width"), Y1: y + entero(campos, "height"),
			Pagina: entero(campos, "page_num"), Bloque: entero(campos, "block_num"),
			Parrafo: entero(campos, "par_num"), Linea: entero(campos, "line_num"),
		})
	}
	if err := esc.Err(); err != nil {
		return nil, err
	}
	return res, nil
}

var (
	rePaginaHOCR  = regexp.MustCompile(`(?s)class=['"]ocr_page['"][^>]*title=(?:'([^']*)'|"([^"]*)")`)
	rePalabraHOCR = regexp.MustCompile(`(?s)<span[^>]*class=['"]ocrx_word['"][^>]*title=(?:'([^']*)'|"([^"]*)")[^>]*>(.*?)</span>`)
	reBbox        = regexp.MustCompile(`bbox\s+(\d+)\s+(\d+)\s+(\d+)\s+(\d+)`)
	reConf        = regexp.MustCompile(`x_wconf\s+([0-9]+(?:\.[0-9]+)?)`)
	reEtiqueta    = regexp.MustCompile(`<[^>]+>`)
)

// ParsearHOCR lee hOCR (salida `tesseract ... hocr`): elementos
// ocr_page y ocrx_word con bbox y x_wconf en el atributo title.
// La línea se infiere agrupando por solape vertical.
func ParsearHOCR(r io.Reader) (*Resultado, error) {
	datos, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	texto := string(datos)
	res := &Resultado{}
	if m := rePaginaHOCR.FindStringSubmatch(texto); m != nil {
		if b := reBbox.FindStringSubmatch(m[1] + m[2]); b != nil {
			res.AnchoPagina, _ = strconv.Atoi(b[3])
			res.AltoPagina, _ = strconv.Atoi(b[4])
		}
	}
	for _, m := range rePalabraHOCR.FindAllStringSubmatch(texto, -1) {
		titulo, interior := m[1]+m[2], m[3]
		palabra := strings.TrimSpace(html.UnescapeString(reEtiqueta.ReplaceAllString(interior, "")))
		if palabra == "" {
			continue
		}
		p := Palabra{Texto: palabra, Confianza: -1, Pagina: 1}
		if b := reBbox.FindStringSubmatch(titulo); b != nil {
			p.X0, _ = strconv.Atoi(b[1])
			p.Y0, _ = strconv.Atoi(b[2])
			p.X1, _ = strconv.Atoi(b[3])
			p.Y1, _ = strconv.Atoi(b[4])
		}
		if c := reConf.FindStringSubmatch(titulo); c != nil {
			p.Confianza, _ = strconv.ParseFloat(c[1], 64)
		}
		res.Palabras = append(res.Palabras, p)
	}
	if len(res.Palabras) == 0 && !strings.Contains(texto, "ocr") {
		return nil, fmt.Errorf("ocrparse: no parece hOCR")
	}
	asignarLineas(res.Palabras)
	return res, nil
}

// asignarLineas numera líneas por solape vertical (centro dentro
// del rango de la línea), en orden de lectura.
func asignarLineas(palabras []Palabra) {
	orden := make([]int, len(palabras))
	for i := range orden {
		orden[i] = i
	}
	sort.SliceStable(orden, func(a, b int) bool {
		pa, pb := palabras[orden[a]], palabras[orden[b]]
		if pa.Y0 != pb.Y0 {
			return pa.Y0 < pb.Y0
		}
		return pa.X0 < pb.X0
	})
	linea := 0
	y0Linea, y1Linea := -1, -1
	for _, i := range orden {
		p := &palabras[i]
		centro := (p.Y0 + p.Y1) / 2
		if y0Linea < 0 || centro < y0Linea || centro > y1Linea {
			linea++
			y0Linea, y1Linea = p.Y0, p.Y1
		} else {
			if p.Y0 < y0Linea {
				y0Linea = p.Y0
			}
			if p.Y1 > y1Linea {
				y1Linea = p.Y1
			}
		}
		p.Linea = linea
		p.Bloque = 1
		p.Parrafo = 1
	}
}
