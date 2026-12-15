package tools

// Suite avanzada Excel/PDF/repos: 14 herramientas deterministas en Go
// (biblioteca estándar + paquetes internos pdfread/office ya existentes),
// 0 tokens, sin shell y sin red. Despacho solo por nombre explícito
// «nombre: datos» para no secuestrar conversación normal. Las rutas solo
// se leen dentro de la raíz autorizada (ResolveSafePath: Clean +
// EvalSymlinks); sin raíz, las herramientas de archivo deniegan.

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/iglm/chase/internal/office"
)

func AdvancedCatalog() []UniversalToolMeta {
	return []UniversalToolMeta{
		{"auditor-hojas-calculo", "Audita una tabla CSV/TSV pegada o un archivo XLSX/ODS/CSV en la raíz autorizada: encabezados duplicados/vacíos, filas irregulares, errores de fórmula (#DIV/0!…), fórmulas, vacíos y sumas por columna numérica (1.234,56 y 1,234.56)", "auditor-hojas-calculo:\nproducto;cantidad;precio\ncafé;2;1.234,56"},
		{"diff-planillas", "Compara dos tablas por clave (clave=columna, o primera columna): filas agregadas, retiradas y celdas cambiadas con variación numérica exacta", "diff-planillas: clave=id\nid;precio\n1;100\n---\nid;precio\n1;120"},
		{"consolidador-tablas", "Une varias tablas separadas por --- con unión de encabezados y deduplicación exacta; devuelve CSV consolidado", "consolidador-tablas:\nid;precio\n1;100\n---\nid;cantidad\n2;5"},
		{"costos-desde-tabla", "Total de costos desde una tabla (cantidad × precio, columnas autodetectadas), subtotal por grupo e IVA opcional (iva=19%)", "costos-desde-tabla: iva=19%\nproducto;cantidad;precio\ncafé;2;1.234,56"},
		{"buscar-en-pdf", "Busca un término en un PDF de la raíz autorizada y cita página y fragmento; si no está, lo declara sin inventar", "buscar-en-pdf: fertilización | libros/cafe.pdf"},
		{"diagnostico-pdf", "Ficha y diagnóstico de un PDF: páginas, título, texto extraíble o escaneado/cifrado declarado, sin OCR inventado", "diagnostico-pdf: libros/cafe.pdf"},
		{"tablas-pdf", "Extrae filas tabulares heurísticas de un PDF (líneas con varias columnas numéricas) declarando que es heurística, no maquetación garantizada", "tablas-pdf: libros/cafe.pdf"},
		{"mapa-repo", "Mapa acotado de un repositorio en la raíz autorizada: archivos, extensiones, carpetas principales y archivos clave, sin seguir enlaces que escapen", "mapa-repo: ."},
		{"extraer-reglas-repo", "Extrae reglas declaradas (debe/nunca/siempre/prohibido/must/never) de AGENTS/README/CONTRIBUTING/docs con cita archivo:línea", "extraer-reglas-repo: ."},
		{"idea-a-plan-repo", "Convierte una idea en plan determinista S/M/L con pasos, archivos probables, pruebas, riesgos y criterio de cierre, a 0 tokens", "idea-a-plan-repo: agregar exportar CSV a la tabla de costos"},
		{"impacto-aplicacion", "Clasifica archivos cambiados por área, riesgo y pruebas sugeridas antes de aplicar un cambio", "impacto-aplicacion:\ninternal/tools/tools.go\ndocs/herramientas-locales.md"},
		{"auditor-readme-secretos", "Audita README (par bilingüe, secciones, licencia) y busca patrones de secretos sin mostrar jamás el valor, solo archivo:línea y tipo", "auditor-readme-secretos: ."},
		{"auditor-cerebros-sync", "Audita sincronía documental por metadatos: pares .md/.en.md huérfanos, tamaños y fecha más reciente, sin leer contenido sensible", "auditor-cerebros-sync: docs"},
		{"selector-stack-ubuntu", "Recomienda lenguaje/stack en Ubuntu según requisitos (binario, offline, datos, web, Android…) con puntaje y razones deterministas", "selector-stack-ubuntu: binario único offline, Android y CLI rápida"},
	}
}

var advancedNames = func() map[string]bool {
	m := map[string]bool{}
	for _, t := range AdvancedCatalog() {
		m[t.Name] = true
	}
	return m
}()

// TryAdvancedSuite despacha solo por nombre explícito «nombre: datos»
// o «suite avanzada» para listar. Nunca reclama conversación normal.
func TryAdvancedSuite(input, allowedRoot string) (string, bool) {
	if utf8.RuneCountInString(input) > MaxUniversalInputRunes {
		return fmt.Sprintf("Entrada excede el límite seguro de %d caracteres.", MaxUniversalInputRunes), true
	}
	trimmed := strings.TrimSpace(input)
	low := fold(trimmed)
	if low == "suite avanzada" || low == "herramientas avanzadas" {
		var b strings.Builder
		b.WriteString("Suite avanzada Excel/PDF/repos (14 herramientas, 0 tokens, despacho «nombre: datos»):\n")
		for i, t := range AdvancedCatalog() {
			fmt.Fprintf(&b, "%d. %s — %s\n", i+1, t.Name, t.Description)
		}
		return strings.TrimRight(b.String(), "\n"), true
	}
	idx := strings.Index(trimmed, ":")
	if idx <= 0 {
		return "", false
	}
	name := fold(strings.TrimSpace(trimmed[:idx]))
	if !advancedNames[name] {
		return "", false
	}
	payload := strings.TrimSpace(trimmed[idx+1:])
	out, err := runAdvanced(name, payload, allowedRoot)
	if err != nil {
		return fmt.Sprintf("Error en `%s`: %s", name, err.Error()), true
	}
	return out, true
}

func runAdvanced(name, payload, root string) (string, error) {
	switch name {
	case "auditor-hojas-calculo":
		return advAuditSheet(payload, root)
	case "diff-planillas":
		return advDiffTables(payload)
	case "consolidador-tablas":
		return advConsolidate(payload)
	case "costos-desde-tabla":
		return advCosts(payload)
	case "buscar-en-pdf":
		return advSearchPDF(payload, root)
	case "diagnostico-pdf":
		return advDiagnosePDF(payload, root)
	case "tablas-pdf":
		return advTablesPDF(payload, root)
	case "mapa-repo":
		return advRepoMap(payload, root)
	case "extraer-reglas-repo":
		return advRepoRules(payload, root)
	case "idea-a-plan-repo":
		return advIdeaPlan(payload), nil
	case "impacto-aplicacion":
		return advImpact(payload), nil
	case "auditor-readme-secretos":
		return advReadmeSecrets(payload, root)
	case "auditor-cerebros-sync":
		return advBrainsSync(payload, root)
	case "selector-stack-ubuntu":
		return advStack(payload), nil
	}
	return "", fmt.Errorf("herramienta desconocida")
}

// --- tablas ---------------------------------------------------------------

// splitParams separa líneas iniciales clave=valor (clave, iva, grupo)
// del cuerpo tabular.
func splitParams(payload string) (map[string]string, string) {
	params := map[string]string{}
	lines := strings.Split(payload, "\n")
	i := 0
	for i < len(lines) {
		l := strings.TrimSpace(lines[i])
		eq := strings.Index(l, "=")
		if eq <= 0 || strings.ContainsAny(l, ";,\t") {
			break
		}
		k := fold(strings.TrimSpace(l[:eq]))
		if k != "clave" && k != "iva" && k != "grupo" {
			break
		}
		params[k] = strings.TrimSpace(l[eq+1:])
		i++
	}
	return params, strings.TrimSpace(strings.Join(lines[i:], "\n"))
}

func splitTables(body string) []string {
	var parts []string
	var cur []string
	for _, l := range strings.Split(body, "\n") {
		if strings.TrimSpace(l) == "---" {
			parts = append(parts, strings.Join(cur, "\n"))
			cur = nil
			continue
		}
		cur = append(cur, l)
	}
	parts = append(parts, strings.Join(cur, "\n"))
	out := parts[:0]
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			out = append(out, strings.TrimSpace(p))
		}
	}
	return out
}

var formulaErrors = []string{"#DIV/0!", "#VALUE!", "#REF!", "#NAME?", "#N/A", "#NUM!", "#NULL!", "#¡DIV/0!", "#¡VALOR!", "#¡REF!", "#¿NOMBRE?"}

func auditSimpleTable(t SimpleTable, label string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Resultado — Auditoría de hoja «%s»: %d filas × %d columnas.\n", label, len(t.Rows), len(t.Headers))
	seen := map[string]int{}
	for i, h := range t.Headers {
		hh := strings.TrimSpace(h)
		if hh == "" {
			fmt.Fprintf(&b, "• Advertencia: encabezado vacío en columna %d.\n", i+1)
		} else if seen[fold(hh)] > 0 {
			fmt.Fprintf(&b, "• Advertencia: encabezado duplicado «%s».\n", hh)
		}
		seen[fold(hh)]++
	}
	ragged, empties, formulas := 0, 0, 0
	errCells := map[string]int{}
	for _, r := range t.Rows {
		if len(r) != len(t.Headers) {
			ragged++
		}
		for _, c := range r {
			cc := strings.TrimSpace(c)
			if cc == "" {
				empties++
			}
			if strings.HasPrefix(cc, "=") {
				formulas++
			}
			for _, fe := range formulaErrors {
				if strings.EqualFold(cc, fe) {
					errCells[fe]++
				}
			}
		}
	}
	if ragged > 0 {
		fmt.Fprintf(&b, "• Filas con ancho distinto al encabezado: %d.\n", ragged)
	}
	fmt.Fprintf(&b, "• Celdas vacías: %d · fórmulas (=…): %d.\n", empties, formulas)
	if len(errCells) > 0 {
		keys := make([]string, 0, len(errCells))
		for k := range errCells {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(&b, "• Error de fórmula %s: %d celda(s).\n", k, errCells[k])
		}
	} else {
		b.WriteString("• Sin errores de fórmula conocidos.\n")
	}
	for ci, h := range t.Headers {
		sum, n, nonNum := 0.0, 0, 0
		for _, r := range t.Rows {
			if ci >= len(r) || strings.TrimSpace(r[ci]) == "" {
				continue
			}
			if v, err := ParseFlexibleNumber(strings.TrimSpace(r[ci])); err == nil {
				sum += v
				n++
			} else {
				nonNum++
			}
		}
		if n > 0 {
			fmt.Fprintf(&b, "• Columna «%s»: %d numéricos, suma %s", strings.TrimSpace(h), n, FormatFloatClean(sum, 2))
			if nonNum > 0 {
				fmt.Fprintf(&b, ", %d no numéricos (tipo mixto)", nonNum)
			}
			b.WriteString(".\n")
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func advAuditSheet(payload, root string) (string, error) {
	payload = strings.TrimSpace(payload)
	if payload == "" {
		return "", fmt.Errorf("pega la tabla CSV/TSV o indica un archivo .xlsx/.ods/.csv de la raíz autorizada")
	}
	if !strings.Contains(payload, "\n") && isSheetPath(payload) {
		safe, err := safePath(root, payload)
		if err != nil {
			return "", err
		}
		doc, err := office.Extract(safe)
		if err != nil {
			return "", err
		}
		if len(doc.Sheets) == 0 {
			return "", fmt.Errorf("el archivo no trae hojas/tablas extraíbles")
		}
		var parts []string
		for _, sh := range doc.Sheets {
			if len(sh.Rows) < 1 {
				continue
			}
			t := SimpleTable{Headers: sh.Rows[0]}
			if len(sh.Rows) > 1 {
				t.Rows = sh.Rows[1:]
			}
			parts = append(parts, auditSimpleTable(t, sh.Name))
		}
		return strings.Join(parts, "\n\n"), nil
	}
	_, body := splitParams(payload)
	t, err := ParseCSVTable(body)
	if err != nil {
		return "", err
	}
	return auditSimpleTable(t, "tabla pegada"), nil
}

func isSheetPath(p string) bool {
	low := strings.ToLower(p)
	for _, ext := range []string{".xlsx", ".ods", ".csv", ".tsv"} {
		if strings.HasSuffix(low, ext) {
			return true
		}
	}
	return false
}

func advDiffTables(payload string) (string, error) {
	params, body := splitParams(payload)
	parts := splitTables(body)
	if len(parts) != 2 {
		return "", fmt.Errorf("pega exactamente dos tablas separadas por una línea --- (opcional primera línea clave=columna)")
	}
	a, err := ParseCSVTable(parts[0])
	if err != nil {
		return "", fmt.Errorf("tabla A: %w", err)
	}
	bt, err := ParseCSVTable(parts[1])
	if err != nil {
		return "", fmt.Errorf("tabla B: %w", err)
	}
	key := params["clave"]
	if key == "" {
		key = a.Headers[0]
	}
	ka, kb := a.ColIndex(key), bt.ColIndex(key)
	if ka < 0 || kb < 0 {
		return "", fmt.Errorf("columna clave %q no está en ambas tablas (A: %v · B: %v)", key, a.Headers, bt.Headers)
	}
	index := func(t SimpleTable, ki int) map[string][]string {
		m := map[string][]string{}
		for _, r := range t.Rows {
			if ki < len(r) {
				m[strings.TrimSpace(r[ki])] = r
			}
		}
		return m
	}
	ma, mb := index(a, ka), index(bt, kb)
	var added, removed, changed []string
	for k := range mb {
		if _, ok := ma[k]; !ok {
			added = append(added, k)
		}
	}
	for k, ra := range ma {
		rb, ok := mb[k]
		if !ok {
			removed = append(removed, k)
			continue
		}
		for ci, h := range a.Headers {
			if ci == ka {
				continue
			}
			cj := bt.ColIndex(h)
			if cj < 0 || ci >= len(ra) || cj >= len(rb) {
				continue
			}
			va, vb := strings.TrimSpace(ra[ci]), strings.TrimSpace(rb[cj])
			if va == vb {
				continue
			}
			na, ea := ParseFlexibleNumber(va)
			nb, eb := ParseFlexibleNumber(vb)
			if ea == nil && eb == nil {
				if math.Abs(na-nb) < 1e-9 {
					continue
				}
				changed = append(changed, fmt.Sprintf("%s · %s: %s → %s (Δ %s)", k, h, va, vb, FormatFloatClean(nb-na, 2)))
			} else {
				changed = append(changed, fmt.Sprintf("%s · %s: %q → %q", k, h, va, vb))
			}
		}
	}
	sort.Strings(added)
	sort.Strings(removed)
	sort.Strings(changed)
	var b strings.Builder
	fmt.Fprintf(&b, "Resultado — Diff de planillas por clave «%s»: A=%d filas, B=%d filas.\n", key, len(a.Rows), len(bt.Rows))
	fmt.Fprintf(&b, "• Agregadas en B (%d): %s\n", len(added), joinOrNone(capList(added, 20)))
	fmt.Fprintf(&b, "• Retiradas de A (%d): %s\n", len(removed), joinOrNone(capList(removed, 20)))
	fmt.Fprintf(&b, "• Celdas cambiadas (%d):\n", len(changed))
	for _, c := range capList(changed, 40) {
		fmt.Fprintf(&b, "  - %s\n", c)
	}
	if len(added) == 0 && len(removed) == 0 && len(changed) == 0 {
		b.WriteString("• Sin diferencias.\n")
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

func advConsolidate(payload string) (string, error) {
	_, body := splitParams(payload)
	parts := splitTables(body)
	if len(parts) < 2 {
		return "", fmt.Errorf("pega al menos dos tablas separadas por una línea ---")
	}
	tables := make([]SimpleTable, 0, len(parts))
	var headers []string
	hIdx := map[string]int{}
	for pi, part := range parts {
		t, err := ParseCSVTable(part)
		if err != nil {
			return "", fmt.Errorf("tabla %d: %w", pi+1, err)
		}
		tables = append(tables, t)
		for _, h := range t.Headers {
			hh := strings.TrimSpace(h)
			if _, ok := hIdx[fold(hh)]; !ok {
				hIdx[fold(hh)] = len(headers)
				headers = append(headers, hh)
			}
		}
	}
	var rows [][]string
	seen := map[string]bool{}
	dupes := 0
	for _, t := range tables {
		for _, r := range t.Rows {
			out := make([]string, len(headers))
			for ci, h := range t.Headers {
				if ci < len(r) {
					out[hIdx[fold(strings.TrimSpace(h))]] = strings.TrimSpace(r[ci])
				}
			}
			k := strings.Join(out, "\x00")
			if seen[k] {
				dupes++
				continue
			}
			seen[k] = true
			rows = append(rows, out)
		}
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write(headers)
	shown := rows
	trunc := ""
	if len(shown) > 50 {
		shown = shown[:50]
		trunc = fmt.Sprintf("\n(Se muestran 50 de %d filas; el conteo total es exacto.)", len(rows))
	}
	for _, r := range shown {
		_ = w.Write(r)
	}
	w.Flush()
	return fmt.Sprintf("Resultado \u2014 Consolidado de %d tablas: %d filas \u00fanicas \u00d7 %d columnas, %d duplicadas exactas retiradas.\n%s%s",
		len(parts), len(rows), len(headers), dupes, strings.TrimRight(buf.String(), "\n"), trunc), nil
}

func findCol(t SimpleTable, needles ...string) int {
	for i, h := range t.Headers {
		fh := fold(strings.TrimSpace(h))
		for _, n := range needles {
			if strings.Contains(fh, n) {
				return i
			}
		}
	}
	return -1
}

func advCosts(payload string) (string, error) {
	params, body := splitParams(payload)
	t, err := ParseCSVTable(body)
	if err != nil {
		return "", err
	}
	priceIdx := findCol(t, "precio", "valor unitario", "costo unitario", "valor", "costo")
	if priceIdx < 0 {
		return "", fmt.Errorf("no encontré columna de precio/valor/costo (encabezados: %v)", t.Headers)
	}
	qtyIdx := findCol(t, "cantidad", "cant", "unidades", "qty")
	groupIdx := -1
	if g := params["grupo"]; g != "" {
		groupIdx = t.ColIndex(g)
		if groupIdx < 0 {
			return "", fmt.Errorf("columna de grupo %q no encontrada (encabezados: %v)", g, t.Headers)
		}
	} else {
		groupIdx = findCol(t, "grupo", "categoria", "concepto", "producto", "item", "descripcion")
	}
	total := 0.0
	groups := map[string]float64{}
	bad := 0
	for _, r := range t.Rows {
		if priceIdx >= len(r) {
			bad++
			continue
		}
		price, err := ParseFlexibleNumber(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(r[priceIdx]), "$")))
		if err != nil {
			bad++
			continue
		}
		qty := 1.0
		if qtyIdx >= 0 && qtyIdx < len(r) && strings.TrimSpace(r[qtyIdx]) != "" {
			q, err := ParseFlexibleNumber(strings.TrimSpace(r[qtyIdx]))
			if err != nil {
				bad++
				continue
			}
			qty = q
		}
		line := qty * price
		total += line
		if groupIdx >= 0 && groupIdx < len(r) {
			groups[strings.TrimSpace(r[groupIdx])] += line
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Resultado — Costos desde tabla: subtotal %s (%d filas", FormatFloatClean(total, 2), len(t.Rows))
	if qtyIdx >= 0 {
		fmt.Fprintf(&b, ", cantidad «%s» × precio «%s»", t.Headers[qtyIdx], t.Headers[priceIdx])
	} else {
		fmt.Fprintf(&b, ", precio «%s» sin columna de cantidad: cantidad=1", t.Headers[priceIdx])
	}
	b.WriteString(").\n")
	if len(groups) > 0 {
		keys := make([]string, 0, len(groups))
		for k := range groups {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return groups[keys[i]] > groups[keys[j]] })
		for _, k := range capList(keys, 30) {
			fmt.Fprintf(&b, "• %s: %s\n", k, FormatFloatClean(groups[k], 2))
		}
	}
	if iva := params["iva"]; iva != "" {
		pct, err := ParseFlexibleNumber(strings.TrimSuffix(strings.TrimSpace(iva), "%"))
		if err != nil {
			return "", fmt.Errorf("iva inválido %q (ejemplo: iva=19%%)", iva)
		}
		fmt.Fprintf(&b, "• IVA %s%%: %s · Total con IVA: %s\n", FormatFloatClean(pct, 2),
			FormatFloatClean(total*pct/100, 2), FormatFloatClean(total*(1+pct/100), 2))
	}
	if bad > 0 {
		fmt.Fprintf(&b, "• Advertencia: %d fila(s) sin precio/cantidad numéricos quedaron fuera; no inventé valores.\n", bad)
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

func capList(in []string, n int) []string {
	if len(in) <= n {
		return in
	}
	out := append([]string(nil), in[:n]...)
	return append(out, fmt.Sprintf("… y %d más", len(in)-n))
}
