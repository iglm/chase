package agent

// Poderes Word (.docx) y PowerPoint (.pptx) reales en Go puro (0 tokens,
// cero CGO ni dependencias externas), reutilizando internal/documentos/office.
// Guardan el archivo en la carpeta de salidas y lo adjuntan en a.pendingFiles
// para que Telegram/Desktop/CLI lo entreguen como documento real.
// La directiva GRAFICO: (misma sintaxis que crear_pdf: barras, linea,
// dispersion y velas OHLC) renderiza el gráfico con internal/graficos y
// lo incrusta como PNG en word/media/ o ppt/media/.

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	docoffice "github.com/iglm/chase/internal/documentos/office"
)

func nombreArchivoExtSeguro(name, fallback, ext string) string {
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
		name = fallback
	}
	if !strings.HasSuffix(strings.ToLower(name), ext) {
		name += ext
	}
	return name
}

func (a *Agent) carpetaSalidas() (string, error) {
	dir := os.Getenv("CHASE_OUTPUT_DIR")
	if dir == "" && a.Cerebro != "" {
		dir = filepath.Join(a.Cerebro, "salidas")
	}
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "chase-salidas")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	_ = limpiarSalidasAntiguas(dir, salidasTTLFromEnv())
	return dir, nil
}

// specGraficoOffice extrae la especificación de una línea
// «GRAFICO: barras | titulo=Ventas | Ene=10, Feb=25» (también
// «GRÁFICO:», sin importar mayúsculas).
func specGraficoOffice(trim string) (string, bool) {
	upper := strings.ToUpper(trim)
	if strings.HasPrefix(upper, "GRAFICO:") || strings.HasPrefix(upper, "GRÁFICO:") {
		return strings.TrimSpace(trim[strings.Index(trim, ":")+1:]), true
	}
	return "", false
}

// crearWordAnswer genera un .docx real desde Markdown sencillo y lo adjunta
// en a.pendingFiles.
func (a *Agent) crearWordAnswer(spec string) (string, string) {
	archivo := ""
	titulo := ""
	var contentLines []string

	for _, raw := range strings.Split(spec, "\n") {
		line := strings.TrimRight(raw, "\r")
		trim := strings.TrimSpace(line)
		upper := strings.ToUpper(trim)
		switch {
		case strings.HasPrefix(upper, "ARCHIVO:"):
			archivo = nombreArchivoExtSeguro(strings.TrimSpace(trim[len("ARCHIVO:"):]), "chase-documento", ".docx")
		case strings.HasPrefix(upper, "TITULO:") || strings.HasPrefix(upper, "TÍTULO:"):
			titulo = limpiarMarkdownSimple(trim[strings.Index(trim, ":")+1:])
		default:
			contentLines = append(contentLines, line)
		}
	}

	if archivo == "" {
		archivo = "chase-" + time.Now().Format("20060102-150405") + ".docx"
	}
	if titulo == "" {
		titulo = strings.TrimSuffix(archivo, ".docx")
	}

	doc := docoffice.DocumentoWord{Titulo: titulo}
	var tableRows [][]string
	flushTable := func() {
		if len(tableRows) > 0 {
			doc.Elementos = append(doc.Elementos, docoffice.TablaWord(tableRows))
			tableRows = nil
		}
	}

	for _, raw := range contentLines {
		trim := strings.TrimSpace(raw)
		if trim == "" {
			flushTable()
			continue
		}
		if specGraf, esGrafico := specGraficoOffice(trim); esGrafico {
			flushTable()
			pngBytes, caption, err := renderGraficoPNG(specGraf)
			if err != nil {
				return "", "INVALID_ARGS: crear_word no pudo renderizar el gráfico: " + err.Error()
			}
			doc.Elementos = append(doc.Elementos, docoffice.ImagenWord(pngBytes, caption))
			continue
		}
		if strings.HasPrefix(trim, "|") && strings.Contains(trim[1:], "|") {
			cells := parsearFilaTablaMD(trim)
			if esSeparadorTablaMD(cells) {
				continue
			}
			tableRows = append(tableRows, cells)
			continue
		}
		flushTable()

		switch {
		case strings.HasPrefix(trim, "### "):
			doc.Elementos = append(doc.Elementos, docoffice.TituloWord(3, limpiarMarkdownSimple(trim[4:])))
		case strings.HasPrefix(trim, "## "):
			doc.Elementos = append(doc.Elementos, docoffice.TituloWord(2, limpiarMarkdownSimple(trim[3:])))
		case strings.HasPrefix(trim, "# "):
			doc.Elementos = append(doc.Elementos, docoffice.TituloWord(1, limpiarMarkdownSimple(trim[2:])))
		case strings.HasPrefix(trim, "- ") || strings.HasPrefix(trim, "* ") || strings.HasPrefix(trim, "• "):
			item := strings.TrimPrefix(trim, "- ")
			item = strings.TrimPrefix(item, "* ")
			item = strings.TrimPrefix(item, "• ")
			doc.Elementos = append(doc.Elementos, docoffice.VinetaWord(limpiarMarkdownSimple(item)))
		default:
			doc.Elementos = append(doc.Elementos, docoffice.ParrafoWord(limpiarMarkdownSimple(trim)))
		}
	}
	flushTable()

	if len(doc.Elementos) == 0 {
		return "", "INVALID_ARGS: crear_word necesita contenido (párrafos, encabezados, viñetas, tablas o GRAFICO:)"
	}

	var buf bytes.Buffer
	if err := docoffice.EscribirWord(&buf, doc); err != nil {
		return "", "TRANSIENT: no pude generar el documento Word: " + err.Error()
	}
	dir, err := a.carpetaSalidas()
	if err != nil {
		return "", "TRANSIENT: no pude crear la carpeta de salidas: " + err.Error()
	}
	path := filepath.Join(dir, archivo)
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		return "", "TRANSIENT: no pude guardar el documento Word: " + err.Error()
	}
	a.pendingFiles = append(a.pendingFiles, ReplyFile{Path: path, Name: archivo, Caption: titulo})

	return fmt.Sprintf("Word .docx real creado y adjunto a la respuesta: %s (%d bytes) en %s. Dile al usuario que el archivo va adjunto y resume brevemente los puntos clave sin decir que no puedes crear documentos Word.", archivo, buf.Len(), path), ""
}

// crearPPTXAnswer genera un .pptx 16:9 real desde directivas DIAPOSITIVA:/# y
// viñetas, y lo adjunta en a.pendingFiles.
func (a *Agent) crearPPTXAnswer(spec string) (string, string) {
	archivo := ""
	titulo := ""
	var slides []docoffice.Diapositiva
	var cur *docoffice.Diapositiva

	addSlide := func(t string) {
		slides = append(slides, docoffice.Diapositiva{Titulo: limpiarMarkdownSimple(t)})
		cur = &slides[len(slides)-1]
	}

	for _, raw := range strings.Split(spec, "\n") {
		trim := strings.TrimSpace(strings.TrimRight(raw, "\r"))
		if trim == "" || trim == "---" {
			continue
		}
		upper := strings.ToUpper(trim)
		specGraf, esGrafico := specGraficoOffice(trim)
		switch {
		case strings.HasPrefix(upper, "ARCHIVO:"):
			archivo = nombreArchivoExtSeguro(strings.TrimSpace(trim[len("ARCHIVO:"):]), "chase-presentacion", ".pptx")
		case strings.HasPrefix(upper, "TITULO:") || strings.HasPrefix(upper, "TÍTULO:"):
			titulo = limpiarMarkdownSimple(trim[strings.Index(trim, ":")+1:])
		case strings.HasPrefix(upper, "DIAPOSITIVA:") || strings.HasPrefix(upper, "SLIDE:"):
			addSlide(trim[strings.Index(trim, ":")+1:])
		case strings.HasPrefix(trim, "## "):
			addSlide(trim[3:])
		case strings.HasPrefix(trim, "# "):
			addSlide(trim[2:])
		case esGrafico:
			pngBytes, caption, err := renderGraficoPNG(specGraf)
			if err != nil {
				return "", "INVALID_ARGS: crear_pptx no pudo renderizar el gráfico: " + err.Error()
			}
			if cur == nil {
				nombre := titulo
				if nombre == "" {
					nombre = caption
				}
				addSlide(nombre)
			}
			cur.Imagenes = append(cur.Imagenes, docoffice.ImagenOffice{Datos: pngBytes, Descripcion: caption})
		case strings.HasPrefix(trim, "- ") || strings.HasPrefix(trim, "* ") || strings.HasPrefix(trim, "• "):
			item := strings.TrimPrefix(trim, "- ")
			item = strings.TrimPrefix(item, "* ")
			item = strings.TrimPrefix(item, "• ")
			if cur == nil {
				addSlide(titulo)
			}
			cur.Vinetas = append(cur.Vinetas, limpiarMarkdownSimple(item))
		default:
			if cur == nil {
				addSlide(trim)
			} else {
				cur.Vinetas = append(cur.Vinetas, limpiarMarkdownSimple(trim))
			}
		}
	}

	if len(slides) == 0 {
		return "", "INVALID_ARGS: crear_pptx necesita al menos una diapositiva (DIAPOSITIVA: Título o # Título con viñetas)"
	}
	if archivo == "" {
		archivo = "chase-" + time.Now().Format("20060102-150405") + ".pptx"
	}
	if titulo == "" {
		titulo = strings.TrimSuffix(archivo, ".pptx")
	}

	var buf bytes.Buffer
	if err := docoffice.EscribirPresentacion(&buf, docoffice.Presentacion{Titulo: titulo, Diapositivas: slides}); err != nil {
		return "", "TRANSIENT: no pude generar la presentación PowerPoint: " + err.Error()
	}
	dir, err := a.carpetaSalidas()
	if err != nil {
		return "", "TRANSIENT: no pude crear la carpeta de salidas: " + err.Error()
	}
	path := filepath.Join(dir, archivo)
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		return "", "TRANSIENT: no pude guardar la presentación PowerPoint: " + err.Error()
	}
	a.pendingFiles = append(a.pendingFiles, ReplyFile{Path: path, Name: archivo, Caption: titulo})

	return fmt.Sprintf("Presentación PowerPoint .pptx real creada y adjunta a la respuesta: %s (%d diapositivas, %d bytes) en %s. Dile al usuario que el archivo va adjunto y resume brevemente la estructura sin decir que no puedes crear presentaciones.", archivo, len(slides), buf.Len(), path), ""
}
