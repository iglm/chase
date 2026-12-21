package pdf

import (
	"bytes"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Unir fusiona varios PDF en uno, en el orden dado. Copia los objetos
// alcanzables desde las páginas (contenido, fuentes, imágenes,
// anotaciones) renumerándolos; los flujos se copian tal cual, sin
// recomprimir. Fuera de alcance: marcadores (outlines), formularios
// AcroForm y metadatos del documento origen no se trasladan.
func Unir(pdfs ...[]byte) ([]byte, error) {
	if len(pdfs) == 0 {
		return nil, fmt.Errorf("pdf: nada que unir")
	}
	var partes []parte
	for _, datos := range pdfs {
		d, err := analizar(datos)
		if err != nil {
			return nil, err
		}
		partes = append(partes, parte{doc: d, paginas: todasLasPaginas(d)})
	}
	return reconstruir(partes)
}

// ExtraerPaginas devuelve un PDF nuevo solo con las páginas pedidas
// (1-basadas, en el orden pedido; se permiten repetidas).
func ExtraerPaginas(datos []byte, paginas []int) ([]byte, error) {
	d, err := analizar(datos)
	if err != nil {
		return nil, err
	}
	if len(paginas) == 0 {
		return nil, fmt.Errorf("pdf: ninguna página pedida")
	}
	var sel []*pagina
	for _, n := range paginas {
		if n < 1 || n > len(d.paginas) {
			return nil, fmt.Errorf("pdf: página %d fuera de rango 1..%d", n, len(d.paginas))
		}
		sel = append(sel, d.paginas[n-1])
	}
	return reconstruir([]parte{{doc: d, paginas: sel}})
}

// Dividir devuelve un PDF por página, en orden.
func Dividir(datos []byte) ([][]byte, error) {
	d, err := analizar(datos)
	if err != nil {
		return nil, err
	}
	salida := make([][]byte, len(d.paginas))
	for i, p := range d.paginas {
		b, err := reconstruir([]parte{{doc: d, paginas: []*pagina{p}}})
		if err != nil {
			return nil, err
		}
		salida[i] = b
	}
	return salida, nil
}

func todasLasPaginas(d *documento) []*pagina { return d.paginas }

type parte struct {
	doc     *documento
	paginas []*pagina
}

func reconstruir(partes []parte) ([]byte, error) {
	// 1 = catálogo, 2 = árbol de páginas; el resto se asigna al copiar.
	siguiente := 3
	type copia struct {
		origen *objeto
		dict   string
		flujo  []byte
		flujoH bool
	}
	copias := map[int]*copia{}
	var ordenPaginas []int

	for _, parte := range partes {
		// Alcanzables desde las páginas elegidas (sin seguir /Parent).
		alcanzables := map[int]bool{}
		var visitar func(num int)
		visitar = func(num int) {
			if alcanzables[num] {
				return
			}
			o, ok := parte.doc.objetos[num]
			if !ok {
				return
			}
			alcanzables[num] = true
			for _, m := range reRef.FindAllStringSubmatch(sinParent(o.dict), -1) {
				var n int
				fmt.Sscanf(m[1], "%d", &n)
				visitar(n)
			}
		}
		for _, p := range parte.paginas {
			visitar(p.num)
			// Recursos heredados pueden apuntar a objetos no citados
			// en el diccionario de la página.
			for _, val := range p.heredados {
				for _, m := range reRef.FindAllStringSubmatch(val, -1) {
					var n int
					fmt.Sscanf(m[1], "%d", &n)
					visitar(n)
				}
			}
		}
		// Renumerar en orden estable.
		var nums []int
		for n := range alcanzables {
			o := parte.doc.objetos[n]
			tipo := tipoDe(o.dict)
			if tipo == "Catalog" || tipo == "Pages" || tipo == "XRef" || strings.Contains(o.dict, "/ObjStm") {
				continue
			}
			nums = append(nums, n)
		}
		sort.Ints(nums)
		renum := map[int]int{}
		for _, n := range nums {
			renum[n] = siguiente
			siguiente++
		}
		remapa := func(s string) string {
			return reRef.ReplaceAllStringFunc(s, func(m string) string {
				sub := reRef.FindStringSubmatch(m)
				var n int
				fmt.Sscanf(sub[1], "%d", &n)
				if nuevo, ok := renum[n]; ok {
					return fmt.Sprintf("%d 0 R", nuevo)
				}
				return "null"
			})
		}
		esPagina := map[int]*pagina{}
		for _, p := range parte.paginas {
			esPagina[p.num] = p
		}
		for _, n := range nums {
			o := parte.doc.objetos[n]
			dict := sinParent(o.dict)
			if p, es := esPagina[n]; es {
				// Inyectar heredados que la página no declare.
				var extra strings.Builder
				for _, clave := range []string{"Resources", "MediaBox", "CropBox", "Rotate"} {
					if _, tiene := valorEnDict(dict, clave); !tiene {
						if val, ok := p.heredados[clave]; ok {
							fmt.Fprintf(&extra, " /%s %s", clave, val)
						}
					}
				}
				dict = insertarEnDict(dict, extra.String()+" /Parent @@PAGINAS@@")
				// ordenPaginas se rellena abajo en orden pedido.
			}
			dict = remapa(dict)
			dict = strings.Replace(dict, "@@PAGINAS@@", "2 0 R", 1)
			copias[renum[n]] = &copia{origen: o, dict: strings.TrimSpace(dict), flujo: o.flujo, flujoH: o.hayFlujo}
		}
		for _, p := range parte.paginas {
			ordenPaginas = append(ordenPaginas, renum[p.num])
		}
	}

	var kids strings.Builder
	for _, n := range ordenPaginas {
		fmt.Fprintf(&kids, "%d 0 R ", n)
	}
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.7\n%\xe2\xe3\xcf\xd3\n")
	desplazamientos := map[int]int{}
	escribir := func(num int, cuerpo string, flujo []byte, hayFlujo bool) {
		desplazamientos[num] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\n", num, cuerpo)
		if hayFlujo {
			buf.WriteString("stream\n")
			buf.Write(flujo)
			buf.WriteString("\nendstream\n")
		}
		buf.WriteString("endobj\n")
	}
	escribir(1, "<< /Type /Catalog /Pages 2 0 R >>", nil, false)
	escribir(2, fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids.String(), len(ordenPaginas)), nil, false)
	var nums []int
	for n := range copias {
		nums = append(nums, n)
	}
	sort.Ints(nums)
	for _, n := range nums {
		c := copias[n]
		dict := c.dict
		if c.flujoH {
			dict = fijarLength(dict, len(c.flujo))
		}
		escribir(n, dict, c.flujo, c.flujoH)
	}
	total := siguiente
	inicioXref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", total)
	for i := 1; i < total; i++ {
		fmt.Fprintf(&buf, "%010d 00000 n \n", desplazamientos[i])
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", total, inicioXref)
	return buf.Bytes(), nil
}

var reParent = regexp.MustCompile(`/Parent\s+\d+\s+\d+\s+R\b`)

func sinParent(dict string) string {
	return reParent.ReplaceAllString(dict, "")
}

func insertarEnDict(dict, extra string) string {
	if strings.TrimSpace(extra) == "" {
		return dict
	}
	if idx := strings.LastIndex(dict, ">>"); idx >= 0 {
		return dict[:idx] + extra + " " + dict[idx:]
	}
	return dict + extra
}

var reLength = regexp.MustCompile(`/Length\s+\d+(?:\s+\d+\s+R\b)?`)

func fijarLength(dict string, largo int) string {
	if reLength.MatchString(dict) {
		return reLength.ReplaceAllString(dict, fmt.Sprintf("/Length %d", largo))
	}
	return insertarEnDict(dict, fmt.Sprintf(" /Length %d", largo))
}
