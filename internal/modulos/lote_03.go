package modulos

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	// internal/datosgis solo contiene resto_test.go (sin paquete importable).
	"github.com/iglm/chase/internal/datosgis/editorial"
	"github.com/iglm/chase/internal/datosgis/espacios"
	"github.com/iglm/chase/internal/datosgis/georaster"
	"github.com/iglm/chase/internal/datosgis/parquetarrow"
	"github.com/iglm/chase/internal/datosgis/pdftable"
	"github.com/iglm/chase/internal/datosgis/plugins"
	"github.com/iglm/chase/internal/docdata"
	"github.com/iglm/chase/internal/documentos/ocrparse"
	"github.com/iglm/chase/internal/documentos/office"
)

const helpLote03 = "\n- chase modulos editorial-chequear <minPalabras> <texto...>\n" +
	"- chase modulos espacio-demo <nombre> <propietario> <recurso> <contenido>\n" +
	"- chase modulos georaster-ndvi <nir> <rojo>\n" +
	"- chase modulos parquet-info <archivo.parquet>\n" +
	"- chase modulos pdftable-numero <valor>\n" +
	"- chase modulos wasm-analizar <archivo.wasm>\n" +
	"- chase modulos docdata-csv <columna> <archivo.csv>\n" +
	"- chase modulos ocr-tsv <archivo.tsv>\n" +
	"- chase modulos office-leer-xlsx <archivo.xlsx>"

func runLote03(cmd string, rest []string) (string, bool, error) {
	switch cmd {
	case "editorial-chequear":
		if len(rest) < 2 {
			return "", true, fmt.Errorf("uso: chase modulos editorial-chequear <minPalabras> <texto...>")
		}
		minPalabras, err := strconv.Atoi(rest[0])
		if err != nil || minPalabras < 0 {
			return "", true, fmt.Errorf("minPalabras inválido: %q", rest[0])
		}
		texto := strings.Join(rest[1:], " ")
		hallazgos := editorial.ChequeosManuscrito(texto, minPalabras)
		if len(hallazgos) == 0 {
			return "OK: sin hallazgos", true, nil
		}
		var b strings.Builder
		for _, h := range hallazgos {
			fmt.Fprintf(&b, "- [%s] %s\n", h.Regla, h.Detalle)
		}
		return strings.TrimSpace(b.String()), true, nil

	case "espacio-demo":
		if len(rest) < 4 {
			return "", true, fmt.Errorf("uso: chase modulos espacio-demo <nombre> <propietario> <recurso> <contenido>")
		}
		nombre, propietario, recurso := rest[0], rest[1], rest[2]
		contenido := strings.Join(rest[3:], " ")
		sis := espacios.Nuevo()
		esp, err := sis.Crear(nombre, propietario)
		if err != nil {
			return "", true, err
		}
		ahora := time.Now().UTC()
		if err := esp.Escribir(propietario, recurso, contenido, ahora); err != nil {
			return "", true, err
		}
		leido, err := esp.Leer(propietario, recurso, ahora)
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("Espacio: %s\nPropietario: %s (%s)\nRecurso: %s = %s\nAuditoría: %d eventos",
			esp.Nombre, propietario, espacios.Propietario.String(), recurso, leido, len(esp.Auditoria)), true, nil

	case "georaster-ndvi":
		if len(rest) != 2 {
			return "", true, fmt.Errorf("uso: chase modulos georaster-ndvi <nir> <rojo>")
		}
		nirVals, err := parseCSVFloats(rest[0])
		if err != nil {
			return "", true, fmt.Errorf("nir inválido: %w", err)
		}
		rojoVals, err := parseCSVFloats(rest[1])
		if err != nil {
			return "", true, fmt.Errorf("rojo inválido: %w", err)
		}
		if len(nirVals) == 0 || len(nirVals) != len(rojoVals) {
			return "", true, fmt.Errorf("nir y rojo deben tener la misma cantidad de valores (> 0)")
		}
		nir := &georaster.Rejilla{Ancho: len(nirVals), Alto: 1, Celda: 1, Valores: nirVals}
		rojo := &georaster.Rejilla{Ancho: len(rojoVals), Alto: 1, Celda: 1, Valores: rojoVals}
		ndvi, err := georaster.NDVI(nir, rojo)
		if err != nil {
			return "", true, err
		}
		var b strings.Builder
		vals := make([]string, len(ndvi.Valores))
		for i, v := range ndvi.Valores {
			vals[i] = fmt.Sprintf("%.4f", v)
		}
		fmt.Fprintf(&b, "NDVI: %s", strings.Join(vals, ", "))
		clases := georaster.ClasesNDVI(ndvi)
		if len(clases) > 0 {
			fmt.Fprintf(&b, "\nClases: %v", clases)
		}
		return b.String(), true, nil

	case "parquet-info":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos parquet-info <archivo.parquet>")
		}
		data, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		t, err := parquetarrow.LeerParquet(data)
		if err != nil {
			return "", true, err
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Filas: %d\nColumnas: %d\n", t.NumFilas, len(t.Columnas))
		for _, c := range t.Columnas {
			fmt.Fprintf(&b, "- %s (%s)\n", c.Nombre, c.Tipo.String())
		}
		if csv := strings.TrimSpace(t.CSV()); csv != "" {
			fmt.Fprintf(&b, "%s", csv)
		}
		return strings.TrimSpace(b.String()), true, nil

	case "pdftable-numero":
		if len(rest) == 0 {
			return "", true, fmt.Errorf("uso: chase modulos pdftable-numero <valor>")
		}
		raw := strings.Join(rest, " ")
		v, ok := pdftable.NumeroES(raw)
		if !ok {
			return "", true, fmt.Errorf("no es un número válido en formato ES/CO: %q", raw)
		}
		return fmt.Sprintf("%.4f", v), true, nil

	case "wasm-analizar":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos wasm-analizar <archivo.wasm>")
		}
		data, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		info, err := plugins.AnalizarWasm(data)
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("Secciones: %v\nImportaciones: %d\nExportaciones: %d",
			info.Secciones, len(info.Importaciones), len(info.Exportaciones)), true, nil

	case "docdata-csv":
		if len(rest) != 2 {
			return "", true, fmt.Errorf("uso: chase modulos docdata-csv <columna> <archivo.csv>")
		}
		col, err := strconv.Atoi(rest[0])
		if err != nil || col < 0 {
			return "", true, fmt.Errorf("columna inválida: %q", rest[0])
		}
		data, err := os.ReadFile(rest[1])
		if err != nil {
			return "", true, err
		}
		res, err := docdata.ParseColombianCSV(data, col)
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("Suma: %s\nExcluidas: %d\nDialecto: %s",
			docdata.FormatRat(res.Sum), res.Excluded, res.Dialect), true, nil

	case "ocr-tsv":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos ocr-tsv <archivo.tsv>")
		}
		data, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		res, err := ocrparse.ParsearTSV(bytes.NewReader(data))
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("Palabras: %d\nConfianza media: %.1f\n%s",
			len(res.Palabras), res.ConfianzaMedia(), strings.TrimSpace(res.Texto())), true, nil

	case "office-leer-xlsx":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos office-leer-xlsx <archivo.xlsx>")
		}
		data, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		libro, err := office.LeerExcel(data)
		if err != nil {
			return "", true, err
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Hojas: %d\n", len(libro.Hojas))
		for _, h := range libro.Hojas {
			fmt.Fprintf(&b, "- %s (%d filas)\n", h.Nombre, len(h.Filas))
		}
		return strings.TrimSpace(b.String()), true, nil

	default:
		return "", false, nil
	}
}

func parseCSVFloats(raw string) ([]float64, error) {
	parts := strings.Split(raw, ",")
	out := make([]float64, 0, len(parts))
	for _, p := range parts {
		s := strings.TrimSpace(p)
		if s == "" {
			continue
		}
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil, fmt.Errorf("valor inválido %q: %w", s, err)
		}
		out = append(out, v)
	}
	return out, nil
}
