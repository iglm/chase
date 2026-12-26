package agent

// Poder PDF real (Go puro, 0 tokens, sin CGO ni dependencias externas):
// herramienta crear_pdf invocable por el modelo. Reutiliza
// internal/documentos/pdf (A4, Helvetica/WinAnsi, encabezados, párrafos,
// viñetas, tablas con encabezado repetido y pie «Página X de Y»),
// guarda el archivo en la carpeta de salidas y lo adjunta en
// a.pendingFiles para que Telegram/Desktop/CLI lo entreguen como documento.
//
// Formato de la consulta (Markdown sencillo, más directivas opcionales):
//
//	ARCHIVO: comparacion-celulares.pdf
//	TITULO: Poco X8 Pro Max vs Oppo Reno 7
//	## Poco X8 Pro Max — ventajas
//	- Procesador más reciente y potente
//	## Comparación rápida
//	| Criterio | Poco X8 Pro Max | Oppo Reno 7 |
//	|---|---|---|
//	| Rendimiento | Mejor | Correcto |
//	## Veredicto
//	Compraría el Poco X8 Pro Max por rendimiento y batería.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	docpdf "github.com/iglm/chase/internal/documentos/pdf"
)

func nombreArchivoPDFSeguro(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	name = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			return r
		case r == '-' || r == '_' || r == '.':
			return r
		default:
			return '-'
		}
	}, name)
	name = strings.Trim(name, "-.")
	if name == "" {
		name = "chase-informe"
	}
	if !strings.HasSuffix(strings.ToLower(name), ".pdf") {
		name += ".pdf"
	}
	return name
}

func limpiarMarkdownSimple(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "__", "")
	s = strings.ReplaceAll(s, "`", "")
	return s
}

func esSeparadorTablaMD(cells []string) bool {
	if len(cells) == 0 {
		return false
	}
	for _, c := range cells {
		t := strings.TrimSpace(c)
		if t == "" {
			return false
		}
		clean := strings.Trim(t, "-: ")
		if clean != "" {
			return false
		}
	}
	return true
}

func parsearFilaTablaMD(line string) []string {
	t := strings.TrimSpace(line)
	t = strings.TrimPrefix(t, "|")
	t = strings.TrimSuffix(t, "|")
	parts := strings.Split(t, "|")
	cells := make([]string, len(parts))
	for i, p := range parts {
		cells[i] = limpiarMarkdownSimple(p)
	}
	return cells
}

// crearPDFAnswer ejecuta la herramienta crear_pdf: parsea Markdown sencillo,
// genera el PDF real con internal/documentos/pdf y lo deja adjunto en
// a.pendingFiles.
func (a *Agent) crearPDFAnswer(spec string) (string, string) {
	if ok, reason := CheckAttachableText(spec); !ok {
		return "", "PERMISSION_DENIED: " + reason
	}
	archivo := ""
	titulo := ""
	var contentLines []string

	for _, raw := range strings.Split(spec, "\n") {
		line := strings.TrimRight(raw, "\r")
		trim := strings.TrimSpace(line)
		upper := strings.ToUpper(trim)
		switch {
		case strings.HasPrefix(upper, "ARCHIVO:"):
			archivo = nombreArchivoPDFSeguro(strings.TrimSpace(trim[len("ARCHIVO:"):]))
		case strings.HasPrefix(upper, "TITULO:") || strings.HasPrefix(upper, "TÍTULO:"):
			titulo = limpiarMarkdownSimple(trim[strings.Index(trim, ":")+1:])
		default:
			contentLines = append(contentLines, line)
		}
	}

	if archivo == "" {
		archivo = "chase-" + time.Now().Format("20060102-150405") + ".pdf"
	}
	if titulo == "" {
		titulo = strings.TrimSuffix(archivo, ".pdf")
	}

	doc := docpdf.NuevoDocumento(titulo, "Chase")
	elems := 0
	var tableHeader []string
	var tableRows [][]string

	flushTable := func() {
		if len(tableHeader) > 0 {
			doc.Tabla(tableHeader, tableRows, nil)
			elems++
			tableHeader = nil
			tableRows = nil
		}
	}

	for _, raw := range contentLines {
		trim := strings.TrimSpace(raw)
		if trim == "" {
			flushTable()
			continue
		}
		if strings.HasPrefix(trim, "|") && strings.Contains(trim[1:], "|") {
			cells := parsearFilaTablaMD(trim)
			if esSeparadorTablaMD(cells) {
				continue
			}
			if len(tableHeader) == 0 {
				tableHeader = cells
			} else {
				tableRows = append(tableRows, cells)
			}
			continue
		}
		flushTable()

		switch {
		case trim == "---" || trim == "***":
			doc.SaltoPagina()
		case strings.HasPrefix(trim, "### "):
			doc.Encabezado(3, limpiarMarkdownSimple(trim[4:]))
			elems++
		case strings.HasPrefix(trim, "## "):
			doc.Encabezado(2, limpiarMarkdownSimple(trim[3:]))
			elems++
		case strings.HasPrefix(trim, "# "):
			doc.Encabezado(1, limpiarMarkdownSimple(trim[2:]))
			elems++
		case strings.HasPrefix(trim, "- ") || strings.HasPrefix(trim, "* ") || strings.HasPrefix(trim, "• "):
			item := strings.TrimPrefix(trim, "- ")
			item = strings.TrimPrefix(item, "* ")
			item = strings.TrimPrefix(item, "• ")
			doc.Vineta(limpiarMarkdownSimple(item))
			elems++
		case strings.HasPrefix(strings.ToUpper(trim), "GRAFICO:") || strings.HasPrefix(strings.ToUpper(trim), "GRÁFICO:"):
			specGraf := strings.TrimSpace(trim[strings.Index(trim, ":")+1:])
			jpgBytes, caption, err := renderGraficoJPEGForPDF(specGraf)
			if err != nil {
				doc.Parrafo(fmt.Sprintf("[No se pudo renderizar gráfico: %v]", err))
			} else {
				doc.ImagenJPEG(jpgBytes, 440, caption)
			}
			elems++
		default:
			doc.Parrafo(limpiarMarkdownSimple(trim))
			elems++
		}
	}
	flushTable()

	if elems == 0 {
		return "", "INVALID_ARGS: crear_pdf necesita contenido (párrafos, encabezados, viñetas o tablas)"
	}

	data, err := doc.Render()
	if err != nil {
		return "", "TRANSIENT: no pude renderizar el PDF: " + err.Error()
	}

	dir := os.Getenv("CHASE_OUTPUT_DIR")
	if dir == "" && a.Cerebro != "" {
		dir = filepath.Join(a.Cerebro, "salidas")
	}
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "chase-salidas")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "TRANSIENT: no pude crear la carpeta de salidas: " + err.Error()
	}
	path := filepath.Join(dir, archivo)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", "TRANSIENT: no pude guardar el PDF: " + err.Error()
	}
	a.pendingFiles = append(a.pendingFiles, ReplyFile{Path: path, Name: archivo, Caption: titulo})

	return fmt.Sprintf("PDF real creado y adjunto a la respuesta: %s (%d bytes) en %s. Dile al usuario que el archivo PDF va adjunto y resume brevemente el veredicto o puntos clave sin decir que no puedes crear PDFs.", archivo, len(data), path), ""
}
