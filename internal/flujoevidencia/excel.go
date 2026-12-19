package flujoevidencia

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"sort"
	"strings"
)

// Excel genera un .xlsx mínimo con fórmulas vivas: la hoja Datos
// trae cada registro con su evidencia y la hoja Resumen suma por
// categoría con SUMIF sobre Datos, no valores pegados sin origen.
func (res Resultado) Excel() ([]byte, error) {
	var datos strings.Builder
	datos.WriteString(filaXML(1, []celda{
		texto("documento"), texto("referencia"), texto("categoria"), texto("fecha"),
		texto("vencimiento"), texto("valor"), texto("faltantes"), texto("evidencia_valor"),
	}))
	for i, r := range res.Registros {
		valor := texto("")
		if r.TieneValor {
			valor = numero(r.Valor)
		}
		datos.WriteString(filaXML(i+2, []celda{
			texto(r.DocumentoID), texto(r.Referencia), texto(r.Categoria), texto(r.Fecha),
			texto(r.Vencimiento), valor, texto(strings.Join(r.Faltantes, ", ")),
			texto(r.Evidencia["valor"]),
		}))
	}
	ultima := len(res.Registros) + 1
	if ultima < 2 {
		ultima = 2
	}
	categorias := []string{}
	for _, t := range res.Totales {
		categorias = append(categorias, t.Categoria)
	}
	sort.Strings(categorias)
	var resumen strings.Builder
	resumen.WriteString(filaXML(1, []celda{texto("categoria"), texto("total_formula"), texto("documentos")}))
	porCategoria := map[string]TotalCategoria{}
	for _, t := range res.Totales {
		porCategoria[t.Categoria] = t
	}
	for i, cat := range categorias {
		formula := fmt.Sprintf("SUMIF(Datos!$C$2:$C$%d,$A%d,Datos!$F$2:$F$%d)", ultima, i+2, ultima)
		resumen.WriteString(filaXML(i+2, []celda{
			texto(cat), {formula: formula}, texto(strings.Join(porCategoria[cat].Documentos, ", ")),
		}))
	}
	var difs strings.Builder
	difs.WriteString(filaXML(1, []celda{texto("referencia"), texto("tipo"), texto("detalle"), texto("documentos")}))
	for i, d := range res.Diferencias {
		difs.WriteString(filaXML(i+2, []celda{
			texto(d.Referencia), texto(d.Tipo), texto(d.Detalle), texto(strings.Join(d.Documentos, ", ")),
		}))
	}
	archivos := map[string]string{
		"[Content_Types].xml":        `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/><Override PartName="/xl/worksheets/sheet2.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/><Override PartName="/xl/worksheets/sheet3.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`,
		"_rels/.rels":                `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`,
		"xl/workbook.xml":            `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Datos" sheetId="1" r:id="rId1"/><sheet name="Resumen" sheetId="2" r:id="rId2"/><sheet name="Diferencias" sheetId="3" r:id="rId3"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet2.xml"/><Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet3.xml"/></Relationships>`,
		"xl/worksheets/sheet1.xml":   hojaXML(datos.String()),
		"xl/worksheets/sheet2.xml":   hojaXML(resumen.String()),
		"xl/worksheets/sheet3.xml":   hojaXML(difs.String()),
	}
	nombres := make([]string, 0, len(archivos))
	for n := range archivos {
		nombres = append(nombres, n)
	}
	sort.Strings(nombres)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, n := range nombres {
		w, err := zw.Create(n)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(archivos[n])); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type celda struct {
	valor   string
	esNum   bool
	formula string
}

func texto(s string) celda   { return celda{valor: s} }
func numero(v float64) celda { return celda{valor: fmt.Sprintf("%g", v), esNum: true} }

func escapar(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(Redactar(s)))
	return b.String()
}

func columna(i int) string {
	s := ""
	for i >= 0 {
		s = string(rune('A'+i%26)) + s
		i = i/26 - 1
	}
	return s
}

func filaXML(fila int, celdas []celda) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<row r="%d">`, fila)
	for i, c := range celdas {
		ref := fmt.Sprintf("%s%d", columna(i), fila)
		switch {
		case c.formula != "":
			fmt.Fprintf(&b, `<c r="%s"><f>%s</f></c>`, ref, escapar(c.formula))
		case c.esNum:
			fmt.Fprintf(&b, `<c r="%s"><v>%s</v></c>`, ref, c.valor)
		default:
			fmt.Fprintf(&b, `<c r="%s" t="inlineStr"><is><t>%s</t></is></c>`, ref, escapar(c.valor))
		}
	}
	b.WriteString(`</row>`)
	return b.String()
}

func hojaXML(filas string) string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>` + filas + `</sheetData></worksheet>`
}
