package agent

// Poder Excel real (Lucas, 2026-12-19: «si Chase no sabe Excel
// démosle poderes»). Herramienta crear_excel invocable por el
// modelo: genera un .xlsx verdadero con hojas y fórmulas vivas
// (internal/xlsxwrite, Go puro), lo guarda en la carpeta de
// salidas y lo adjunta a la respuesta para que Telegram lo
// entregue como documento. Nada de CSV disfrazado en el texto.
//
// Formato de la consulta (el modelo lo arma con los datos que ya
// tiene o buscó; Go solo escribe el archivo a 0 tokens):
//
//	ARCHIVO: precios-fertilizantes.xlsx
//	TITULO: Precios de fertilizantes en Colombia
//	HOJA: Precios
//	Producto|Precio mínimo COP|Precio máximo COP|Promedio COP
//	Urea 46-0-0|2100000|2700000|=AVERAGE(B2:C2)
//	HOJA: Notas
//	Rangos referenciales; verificar antes de comprar.
//
// Primera fila de cada hoja = encabezado. Celda que empieza con
// «=» es fórmula viva; número colombiano (2.100.000 / 3,5) se
// guarda como número; el resto, texto.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/xlsxwrite"
)

// ReplyFile es un archivo generado en el turno para entregar como
// documento en el canal (Telegram sendDocument; en terminal, la ruta).
type ReplyFile struct {
	Path    string
	Name    string
	Caption string
}

var numeroColRe = regexp.MustCompile(`^-?\d{1,3}(\.\d{3})+(,\d+)?$|^-?\d+(,\d+)?$|^-?\d+\.\d+$`)

func parseCelda(s string) xlsxwrite.Cell {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "=") && len(s) > 1 {
		return xlsxwrite.F(s)
	}
	if numeroColRe.MatchString(s) {
		norm := s
		if strings.Contains(norm, ",") {
			norm = strings.ReplaceAll(strings.ReplaceAll(norm, ".", ""), ",", ".")
		} else if regexp.MustCompile(`^-?\d{1,3}(\.\d{3})+$`).MatchString(norm) {
			norm = strings.ReplaceAll(norm, ".", "")
		}
		if v, err := strconv.ParseFloat(norm, 64); err == nil {
			return xlsxwrite.N(v)
		}
	}
	return xlsxwrite.T(s)
}

func nombreArchivoSeguro(name string) string {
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
		name = "chase-excel"
	}
	if !strings.HasSuffix(strings.ToLower(name), ".xlsx") {
		name += ".xlsx"
	}
	return name
}

// crearExcelAnswer ejecuta la herramienta: parsea la especificación,
// escribe el .xlsx y lo deja adjunto en a.pendingFiles.
func (a *Agent) crearExcelAnswer(spec string) (string, string) {
	archivo := ""
	titulo := ""
	var sheets []xlsxwrite.Sheet
	var cur *xlsxwrite.Sheet
	for _, line := range strings.Split(spec, "\n") {
		line = strings.TrimRight(line, "\r")
		trim := strings.TrimSpace(line)
		if trim == "" {
			continue
		}
		upper := strings.ToUpper(trim)
		switch {
		case strings.HasPrefix(upper, "ARCHIVO:"):
			archivo = nombreArchivoSeguro(strings.TrimSpace(trim[len("ARCHIVO:"):]))
		case strings.HasPrefix(upper, "TITULO:") || strings.HasPrefix(upper, "TÍTULO:"):
			titulo = strings.TrimSpace(trim[strings.Index(trim, ":")+1:])
		case strings.HasPrefix(upper, "HOJA:"):
			sheets = append(sheets, xlsxwrite.Sheet{Name: strings.TrimSpace(trim[len("HOJA:"):]), Header: true})
			cur = &sheets[len(sheets)-1]
		default:
			if cur == nil {
				sheets = append(sheets, xlsxwrite.Sheet{Name: "Datos", Header: true})
				cur = &sheets[len(sheets)-1]
			}
			parts := strings.Split(line, "|")
			row := make([]xlsxwrite.Cell, len(parts))
			for i, p := range parts {
				row[i] = parseCelda(p)
			}
			cur.Rows = append(cur.Rows, row)
		}
	}
	if len(sheets) == 0 {
		return "", "INVALID_ARGS: crear_excel necesita al menos una hoja con filas separadas por |"
	}
	for _, sh := range sheets {
		if len(sh.Rows) == 0 {
			return "", "INVALID_ARGS: la hoja «" + sh.Name + "» quedó sin filas"
		}
	}
	if archivo == "" {
		archivo = "chase-" + time.Now().Format("20060102-150405") + ".xlsx"
	}
	if titulo == "" {
		titulo = strings.TrimSuffix(archivo, ".xlsx")
	}
	data, err := xlsxwrite.Workbook{Sheets: sheets, Title: titulo, Author: "Chase"}.Bytes()
	if err != nil {
		return "", "INVALID_ARGS: " + err.Error()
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
		return "", "TRANSIENT: no pude guardar el Excel: " + err.Error()
	}
	a.pendingFiles = append(a.pendingFiles, ReplyFile{Path: path, Name: archivo, Caption: titulo})
	hojas := make([]string, len(sheets))
	formulas := 0
	for i, sh := range sheets {
		hojas[i] = fmt.Sprintf("%s (%d filas)", sh.Name, len(sh.Rows))
		for _, row := range sh.Rows {
			for _, c := range row {
				if c.Formula != "" {
					formulas++
				}
			}
		}
	}
	return fmt.Sprintf("Excel real creado y adjunto a la respuesta: %s (%d bytes) en %s. Hojas: %s. Fórmulas vivas: %d. Dile al usuario que el archivo va adjunto; no pegues la tabla entera ni un CSV en el texto.", archivo, len(data), path, strings.Join(hojas, ", "), formulas), ""
}
