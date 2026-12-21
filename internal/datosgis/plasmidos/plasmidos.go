// Package plasmidos: contratos de plásmido firmado para Typst, Graphviz y qpdf,
// con generación mínima propia donde aplica (DOT + SVG por capas, PDF de texto
// válido, inspección de PDF). El motor pesado (typst/graphviz/qpdf reales) NO
// viene dentro: entra como activo firmado verificado (hash + firma ed25519 +
// no revocado) en servidor/desktop; sin activo verificado, error declarado.
package plasmidos

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
)

type Contrato struct {
	Nombre    string // typst | graphviz | qpdf
	Version   string
	SHA256    string // hex del activo
	Firma     []byte // ed25519 sobre Nombre|Version|SHA256
	Permisos  []string
	Puerta    string // servidor | desktop | wasm
	Capacidad string
}

func mensaje(c Contrato) []byte {
	return []byte(c.Nombre + "|" + c.Version + "|" + c.SHA256)
}

func Firmar(c Contrato, clave ed25519.PrivateKey) Contrato {
	c.Firma = ed25519.Sign(clave, mensaje(c))
	return c
}

var ErrNoVerificado = errors.New("plásmido sin activo verificado: motor fuera, declarado")

// Verificar comprueba hash del activo, firma y revocación. Sin esto no se ejecuta nada.
func Verificar(c Contrato, activo []byte, publica ed25519.PublicKey, revocados map[string]bool) error {
	if revocados[c.Nombre+"@"+c.Version] || revocados[c.SHA256] {
		return fmt.Errorf("%w: %s %s revocado", ErrNoVerificado, c.Nombre, c.Version)
	}
	h := sha256.Sum256(activo)
	if hex.EncodeToString(h[:]) != strings.ToLower(c.SHA256) {
		return fmt.Errorf("%w: hash no coincide", ErrNoVerificado)
	}
	if !ed25519.Verify(publica, mensaje(c), c.Firma) {
		return fmt.Errorf("%w: firma inválida", ErrNoVerificado)
	}
	return nil
}

// Contratos conocidos de la oleada 8 (sin activo: puerta declarada).
func ContratosConocidos() []Contrato {
	return []Contrato{
		{Nombre: "typst", Puerta: "desktop/servidor", Capacidad: "composición editorial PDF de calidad"},
		{Nombre: "graphviz", Puerta: "wasm/desktop", Capacidad: "diagramas DOT con layout completo"},
		{Nombre: "qpdf", Puerta: "wasm/servidor", Capacidad: "reparar/linealizar/cifrar PDF antes de Zenodo"},
	}
}

// ---- Graphviz: generación DOT propia + SVG por capas propio (subconjunto) ----
type Grafo struct {
	Nodos   []string
	Aristas [][2]string
}

func (g Grafo) DOT(titulo string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "digraph %q {\n  rankdir=TB;\n", titulo)
	for _, n := range g.Nodos {
		fmt.Fprintf(&b, "  %q;\n", n)
	}
	for _, a := range g.Aristas {
		fmt.Fprintf(&b, "  %q -> %q;\n", a[0], a[1])
	}
	b.WriteString("}\n")
	return b.String()
}

// SVGporCapas: layout topológico por capas (Kahn); ciclos = error declarado.
func (g Grafo) SVGporCapas() (string, error) {
	nivel := map[string]int{}
	grado := map[string]int{}
	hijos := map[string][]string{}
	for _, n := range g.Nodos {
		nivel[n] = 0
	}
	for _, a := range g.Aristas {
		hijos[a[0]] = append(hijos[a[0]], a[1])
		grado[a[1]]++
	}
	cola := []string{}
	for _, n := range g.Nodos {
		if grado[n] == 0 {
			cola = append(cola, n)
		}
	}
	procesados := 0
	for len(cola) > 0 {
		n := cola[0]
		cola = cola[1:]
		procesados++
		for _, h := range hijos[n] {
			if nivel[h] < nivel[n]+1 {
				nivel[h] = nivel[n] + 1
			}
			grado[h]--
			if grado[h] == 0 {
				cola = append(cola, h)
			}
		}
	}
	if procesados != len(g.Nodos) {
		return "", errors.New("grafo con ciclo: layout por capas no aplica (puerta graphviz)")
	}
	porNivel := map[int][]string{}
	maxNivel := 0
	for _, n := range g.Nodos {
		porNivel[nivel[n]] = append(porNivel[nivel[n]], n)
		if nivel[n] > maxNivel {
			maxNivel = nivel[n]
		}
	}
	pos := map[string][2]int{}
	maxAncho := 0
	for lv := 0; lv <= maxNivel; lv++ {
		sort.Strings(porNivel[lv])
		if len(porNivel[lv]) > maxAncho {
			maxAncho = len(porNivel[lv])
		}
		for i, n := range porNivel[lv] {
			pos[n] = [2]int{80 + i*180, 50 + lv*110}
		}
	}
	ancho := 160 + maxAncho*180
	alto := 110 + (maxNivel+1)*110
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d">`, ancho, alto)
	for _, a := range g.Aristas {
		p, q := pos[a[0]], pos[a[1]]
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#555"/>`, p[0], p[1]+18, q[0], q[1]-18)
	}
	for _, n := range g.Nodos {
		p := pos[n]
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="150" height="36" rx="6" fill="#eef" stroke="#335"/><text x="%d" y="%d" text-anchor="middle" font-size="13">%s</text>`,
			p[0]-75, p[1]-18, p[0], p[1]+5, escaparXML(n))
	}
	b.WriteString("</svg>")
	return b.String(), nil
}
func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

// ---- Typst: generación de fuente propia; compilación = plásmido ----
func FuenteTypst(titulo, autor string, parrafos []string) string {
	var b strings.Builder
	b.WriteString("#set page(paper: \"a4\", margin: 2.2cm)\n#set text(lang: \"es\", size: 11pt)\n")
	fmt.Fprintf(&b, "= %s\n\n#align(center)[%s]\n\n", titulo, autor)
	for _, p := range parrafos {
		b.WriteString(p + "\n\n")
	}
	return b.String()
}

// ---- PDF mínimo propio (qpdf/Typst reales quedan en puerta) ----
// PDFTexto genera un PDF 1.4 válido de una o más páginas con texto (Helvetica).
func PDFTexto(titulo string, lineas []string) []byte {
	const porPagina = 42
	var paginas [][]string
	actual := []string{titulo, ""}
	for _, l := range lineas {
		if len(actual) >= porPagina {
			paginas = append(paginas, actual)
			actual = nil
		}
		actual = append(actual, l)
	}
	paginas = append(paginas, actual)
	// objetos: 1 catálogo, 2 páginas, 3 fuente, luego página+contenido por página
	nObj := 3 + 2*len(paginas)
	objetos := make([]string, nObj+1)
	kids := ""
	for i := range paginas {
		kids += fmt.Sprintf("%d 0 R ", 4+2*i)
	}
	objetos[1] = "<< /Type /Catalog /Pages 2 0 R >>"
	objetos[2] = fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids, len(paginas))
	objetos[3] = "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>"
	for i, pag := range paginas {
		var contenido strings.Builder
		contenido.WriteString("BT /F1 12 Tf 56 780 Td 16 TL\n")
		for _, l := range pag {
			fmt.Fprintf(&contenido, "(%s) Tj T*\n", escaparPDF(l))
		}
		contenido.WriteString("ET")
		objetos[4+2*i] = fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents %d 0 R /Resources << /Font << /F1 3 0 R >> >> >>", 5+2*i)
		objetos[5+2*i] = fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", contenido.Len(), contenido.String())
	}
	var out strings.Builder
	out.WriteString("%PDF-1.4\n")
	offsets := make([]int, nObj+1)
	for i := 1; i <= nObj; i++ {
		offsets[i] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", i, objetos[i])
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", nObj+1)
	for i := 1; i <= nObj; i++ {
		fmt.Fprintf(&out, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", nObj+1, xref)
	return []byte(out.String())
}
func escaparPDF(s string) string {
	// WinAnsi aproximado: se conservan ASCII y se transliteran acentos comunes
	r := strings.NewReplacer("\\", `\\`, "(", `\(`, ")", `\)`,
		"á", "\\341", "é", "\\351", "í", "\\355", "ó", "\\363", "ú", "\\372", "ñ", "\\361",
		"Á", "\\301", "É", "\\311", "Í", "\\315", "Ó", "\\323", "Ú", "\\332", "Ñ", "\\321")
	return r.Replace(s)
}

type InfoPDF struct {
	Version string
	Paginas int
	Cifrado bool
}

// InspeccionarPDF: conteo de páginas y cifrado por marcadores (sin qpdf).
func InspeccionarPDF(data []byte) (InfoPDF, error) {
	s := string(data)
	if !strings.HasPrefix(s, "%PDF-") {
		return InfoPDF{}, errors.New("no es PDF")
	}
	info := InfoPDF{Version: s[5:8], Cifrado: strings.Contains(s, "/Encrypt")}
	info.Paginas = strings.Count(s, "/Type /Page") - strings.Count(s, "/Type /Pages")
	if info.Paginas < 0 {
		info.Paginas = 0
	}
	return info, nil
}
