package office

// Pregunta sobre la tabla (frente office/docs 2026-12-17): la hoja
// responde la pregunta, no solo entrega su ficha. Filtro por
// categoría (Lote=Norte), kilos×precio recalculado fila a fila, el
// total cacheado en el archivo (columna Total o fila TOTAL) se
// excluye de los totales y su discrepancia contra lo recalculado
// se declara, y las celdas sucias se nombran por coordenada en vez
// de tragarse en silencio. Todo en streaming sobre TODAS las
// filas, a 0 tokens, con el parser colombiano de ParseNumber.

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// DirtyCell is a non-numeric cell inside a numeric column: named by
// coordinate, excluded from totals, never silently coerced.
type DirtyCell struct {
	Sheet  string
	Row    int // 1-based, header included
	Column int // 1-based
	Ref    string
	Header string
	Value  string
}

// CachedTotal is one cached footer-total value (fila TOTAL) that
// was excluded from the aggregates, with its discrepancy against
// the recomputed column sum.
type CachedTotal struct {
	Sheet       string
	Row         int
	Label       string
	Column      int
	Header      string
	Cached      float64
	Recomputed  float64
	Discrepancy float64 // cached − recomputed
	// Exact es-CO twins (decimalx from cell text); empty when not
	// every contributing cell parsed exactly.
	CachedExact      string
	RecomputedExact  string
	DiscrepancyExact string
}

// ProductTotal is the recomputed cantidad×precio aggregation. The
// cached total column, when present, is excluded as authority and
// only reported through Discrepancy.
type ProductTotal struct {
	Sheet       string
	QtyHeader   string
	PriceHeader string
	TotalHeader string
	Rows        int // rows with both factors numeric
	Recomputed  float64
	Cached      float64
	CachedRows  int
	HasCached   bool
	Discrepancy float64 // cached − recomputed
	// Exact es-CO twins; RecomputedExact is the cantidad×precio
	// total accumulated exactly (0,1×0,1 = 0,01).
	RecomputedExact  string
	CachedExact      string
	DiscrepancyExact string
}

// GroupSum is one verified group-by sum (filtro Lote=Norte), over
// every row read. Rows counts the group's rows; Count the rows
// with a numeric value in this column.
type GroupSum struct {
	Sheet       string
	GroupColumn int
	GroupHeader string
	ValueColumn int
	ValueHeader string
	Key         string
	Sum         float64
	SumExact    string // exact es-CO group total, "" if not fully exact
	Count       int
	Rows        int
}

func colLetters(col int) string { // 0-based -> A, B, …, AA
	s := ""
	for n := col + 1; n > 0; n = (n - 1) / 26 {
		s = string(rune('A'+(n-1)%26)) + s
	}
	return s
}

func headerHas(header string, words ...string) bool {
	h := fold(strings.TrimSpace(header))
	for _, w := range words {
		if h == w || strings.HasPrefix(h, w+" ") || strings.HasSuffix(h, " "+w) || strings.Contains(h, w) {
			return true
		}
	}
	return false
}

func isQtyHeader(h string) bool {
	return headerHas(h, "kilos", "kilogramos", "kg", "cantidad", "peso", "unidades", "volumen", "litros", "arrobas", "cargas")
}

func isPriceHeader(h string) bool {
	return headerHas(h, "precio", "tarifa", "valor unitario", "costo unitario")
}

func isTotalHeader(h string) bool {
	return headerHas(h, "total", "importe", "monto", "subtotal", "valor total")
}

func isNumericHintHeader(h string) bool {
	return isQtyHeader(h) || isPriceHeader(h) || isTotalHeader(h) ||
		headerHas(h, "ventas", "ingreso", "costo", "saldo", "deuda", "hectareas", "area", "distancia", "valor")
}

func isCategoryHeader(h string) bool {
	return headerHas(h, "lote", "finca", "parcela", "sector", "bloque", "ciudad",
		"producto", "categoria", "cliente", "proveedor", "distrito", "vereda",
		"municipio", "departamento", "zona", "region", "tipo", "estado", "nombre", "codigo")
}

func isErrorLiteral(v string) bool {
	v = strings.TrimSpace(v)
	return strings.HasPrefix(v, "#") && len(v) > 1
}

// detectProductCols finds cantidad/precio/total columns by header.
func (agg *sheetAgg) detectProductCols() {
	agg.qtyCol, agg.priceCol, agg.totalCol, agg.virtualCol = -1, -1, -1, -1
	if !agg.isHeader {
		return
	}
	valorCol := -1
	for i, h := range agg.header {
		switch {
		case agg.qtyCol < 0 && isQtyHeader(h):
			agg.qtyCol = i
		case agg.priceCol < 0 && isPriceHeader(h):
			agg.priceCol = i
		case agg.totalCol < 0 && isTotalHeader(h):
			agg.totalCol = i
		case valorCol < 0 && headerHas(h, "valor"):
			valorCol = i
		}
	}
	if valorCol >= 0 && valorCol != agg.qtyCol {
		if agg.priceCol < 0 {
			agg.priceCol = valorCol
		} else if agg.totalCol < 0 {
			agg.totalCol = valorCol
		}
	}
	if agg.qtyCol >= 0 && agg.priceCol >= 0 && agg.qtyCol != agg.priceCol {
		agg.virtualCol = len(agg.header)
	} else {
		agg.qtyCol, agg.priceCol = -1, -1
	}
}

// cachedTotalRow reports whether row is a footer TOTAL/SUBTOTAL row
// carrying cached sums: a total label plus only numeric/empty
// cells after it, after at least one real data row.
func (agg *sheetAgg) cachedTotalRow(row []string) (label string, ok bool) {
	if agg.dataRows < 1 {
		return "", false
	}
	labelIdx := -1
	for i, cell := range row {
		if strings.TrimSpace(cell) != "" {
			labelIdx = i
			label = strings.TrimSpace(cell)
			break
		}
	}
	if labelIdx < 0 {
		return "", false
	}
	f := fold(label)
	f = strings.Trim(f, " :.-")
	if f != "total" && f != "totales" && f != "gran total" && f != "suma total" &&
		f != "total general" && f != "subtotal" && !strings.HasPrefix(f, "total ") &&
		!strings.HasPrefix(f, "subtotal ") {
		return "", false
	}
	numeric := 0
	for i, cell := range row {
		if i == labelIdx || strings.TrimSpace(cell) == "" {
			continue
		}
		if _, isNum := ParseNumber(cell); isNum {
			numeric++
		} else {
			return "", false
		}
	}
	return label, numeric > 0
}

func (agg *sheetAgg) recordDirty(sheet string, rowNum, col int, value string) {
	if agg.dirty == nil {
		agg.dirty = map[int][]DirtyCell{}
		agg.dirtyCount = map[int]int{}
	}
	agg.dirtyCount[col]++
	if len(agg.dirty[col]) >= 100 {
		return
	}
	header := ""
	if agg.isHeader && col < len(agg.header) {
		header = strings.TrimSpace(agg.header[col])
	}
	agg.dirty[col] = append(agg.dirty[col], DirtyCell{
		Sheet: sheet, Row: rowNum, Column: col + 1,
		Ref: colLetters(col) + strconv.Itoa(rowNum), Header: header,
		Value: strings.TrimSpace(value),
	})
}

func discrepancyTol(recomputed float64) float64 {
	return math.Max(0.01, math.Abs(recomputed)*0.001)
}

// finishAnalysis folds dirty cells, cached totals, product totals
// and group sums into Info, with honest notes. Called by finish().
func (b *builder) finishAnalysis() {
	for i, sheet := range b.sheets {
		agg := b.aggs[i]
		// Dirty cells: numeric-majority or numeric-hinted columns,
		// plus spreadsheet error literals anywhere.
		cols := make([]int, 0, len(agg.dirty))
		for col := range agg.dirty {
			cols = append(cols, col)
		}
		sort.Ints(cols)
		for _, col := range cols {
			st := agg.stats[col]
			majority := st != nil && agg.dataRows > 0 && st.Count*2 >= agg.dataRows
			hinted := st != nil && st.Count > 0 && agg.isHeader && col < len(agg.header) && isNumericHintHeader(agg.header[col])
			for _, dc := range agg.dirty[col] {
				if majority || hinted || isErrorLiteral(dc.Value) {
					if len(b.info.DirtyCells) < 100 {
						b.info.DirtyCells = append(b.info.DirtyCells, dc)
					}
					b.info.DirtyCount++
				}
			}
		}
		// Product total with cached-column discrepancy.
		if agg.virtualCol >= 0 {
			p := ProductTotal{
				Sheet: sheet.Name, Rows: agg.prodRows, Recomputed: agg.prodSum,
				Cached: agg.cachedSum, CachedRows: agg.cachedRows,
				HasCached: agg.totalCol >= 0 && agg.cachedRows > 0,
			}
			if agg.qtyCol < len(agg.header) {
				p.QtyHeader = strings.TrimSpace(agg.header[agg.qtyCol])
			}
			if agg.priceCol < len(agg.header) {
				p.PriceHeader = strings.TrimSpace(agg.header[agg.priceCol])
			}
			if agg.totalCol >= 0 && agg.totalCol < len(agg.header) {
				p.TotalHeader = strings.TrimSpace(agg.header[agg.totalCol])
			}
			if p.HasCached {
				p.Discrepancy = p.Cached - p.Recomputed
			}
			if agg.prodExactRows == agg.prodRows && agg.prodRows > 0 {
				p.RecomputedExact = agg.prodExact.FormatES()
			}
			if p.HasCached && agg.cachedExactRows == agg.cachedRows && agg.cachedRows > 0 {
				p.CachedExact = agg.cachedExact.FormatES()
				if p.RecomputedExact != "" {
					p.DiscrepancyExact = agg.cachedExact.Sub(agg.prodExact).FormatES()
				}
			}
			b.info.Products = append(b.info.Products, p)
			if p.HasCached && math.Abs(p.Discrepancy) > discrepancyTol(p.Recomputed) {
				b.note("total cacheado en la columna %s (%s) excluido como autoridad: %s × %s recalculado suma %s; discrepancia %s (cacheado − recalculado)",
					p.TotalHeader, exactOr(p.CachedExact, p.Cached), p.QtyHeader, p.PriceHeader,
					exactOr(p.RecomputedExact, p.Recomputed), exactOr(p.DiscrepancyExact, p.Discrepancy))
			}
		}
		// Cached footer rows, excluded, discrepancy per column.
		for _, ct := range agg.cachedFooter {
			for col, cached := range ct.values {
				recomputed := 0.0
				if col == agg.totalCol && agg.virtualCol >= 0 {
					recomputed = agg.prodSum
				} else if st := agg.stats[col]; st != nil {
					recomputed = st.Sum
				}
				header := ""
				if agg.isHeader && col < len(agg.header) {
					header = strings.TrimSpace(agg.header[col])
				}
				rec := CachedTotal{
					Sheet: sheet.Name, Row: ct.row, Label: ct.label, Column: col + 1,
					Header: header, Cached: cached, Recomputed: recomputed,
					Discrepancy: cached - recomputed,
				}
				if d, ok := ct.valuesExact[col]; ok {
					rec.CachedExact = d.FormatES()
					// Recomputed exact: product column or column total,
					// only when fully exact.
					if col == agg.totalCol && agg.virtualCol >= 0 {
						if agg.prodExactRows == agg.prodRows && agg.prodRows > 0 {
							rec.RecomputedExact = agg.prodExact.FormatES()
							rec.DiscrepancyExact = d.Sub(agg.prodExact).FormatES()
						}
					} else if st := agg.stats[col]; st != nil && agg.exactCounts[col] == st.Count {
						if rd, ok := agg.exactStats[col]; ok {
							rec.RecomputedExact = rd.FormatES()
							rec.DiscrepancyExact = d.Sub(rd).FormatES()
						}
					}
				}
				b.info.CachedTotals = append(b.info.CachedTotals, rec)
				if math.Abs(rec.Discrepancy) > discrepancyTol(recomputed) {
					b.note("fila %s cacheada (fila %d) excluida de los totales: %s cacheado %s vs recalculado %s; discrepancia %s",
						ct.label, ct.row, leaderLabel(header, col+1),
						exactOr(rec.CachedExact, cached), exactOr(rec.RecomputedExact, recomputed),
						exactOr(rec.DiscrepancyExact, rec.Discrepancy))
				}
			}
		}
		// Group sums for filter questions (bounded).
		b.appendGroupSums(i, sheet.Name, agg)
	}
	if b.info.DirtyCount > 0 {
		var named []string
		for i, dc := range b.info.DirtyCells {
			if i >= 10 {
				break
			}
			named = append(named, fmt.Sprintf("%s (%s)=«%s»", dc.Ref, leaderLabel(dc.Header, dc.Column), dc.Value))
		}
		extra := ""
		if b.info.DirtyCount > len(named) {
			extra = fmt.Sprintf(" y %d más", b.info.DirtyCount-len(named))
		}
		b.note("celdas sucias excluidas de los totales (%d): %s%s",
			b.info.DirtyCount, strings.Join(named, "; "), extra)
	}
	// Per-Lote product sums in the notes when the group count is
	// small, so even a plain ficha answers «¿y el lote Norte?».
	for _, p := range b.info.Products {
		byKey := map[string]GroupSum{}
		var keys []string
		groupHeader := ""
		for _, gs := range b.info.GroupSums {
			if gs.Sheet == p.Sheet && strings.Contains(gs.ValueHeader, "recalculado") &&
				headerHas(gs.GroupHeader, "lote", "finca", "parcela", "sector", "bloque") {
				if _, seen := byKey[gs.Key]; !seen {
					keys = append(keys, gs.Key)
				}
				byKey[gs.Key] = gs
				groupHeader = gs.GroupHeader
			}
		}
		if len(keys) == 0 || len(keys) > 12 {
			continue
		}
		sort.Strings(keys)
		var parts []string
		for _, k := range keys {
			gs := byKey[k]
			parts = append(parts, fmt.Sprintf("%s=%s (%d filas)", k, exactOr(gs.SumExact, gs.Sum), gs.Rows))
		}
		b.note("suma de %s × %s (recalculado) por %s: %s",
			p.QtyHeader, p.PriceHeader, groupHeader, strings.Join(parts, "; "))
	}
}

func (b *builder) appendGroupSums(sheetIdx int, sheetName string, agg *sheetAgg) {
	var groupCols []int
	for col := range b.groups[sheetIdx] {
		groupCols = append(groupCols, col)
	}
	sort.Ints(groupCols)
	for _, gc := range groupCols {
		if b.groupOverflow[sheetIdx][gc] {
			continue
		}
		byKey := b.groups[sheetIdx][gc]
		keys := make([]string, 0, len(byKey))
		for k := range byKey {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			ga := byKey[k]
			var valueCols []int
			for vc := range ga.sums {
				if vc == agg.totalCol && agg.virtualCol >= 0 {
					continue // cached total: excluded, discrepancy only
				}
				valueCols = append(valueCols, vc)
			}
			sort.Ints(valueCols)
			for _, vc := range valueCols {
				if len(b.info.GroupSums) >= 4000 {
					return
				}
				gs := GroupSum{
					Sheet: sheetName, GroupColumn: gc + 1, ValueColumn: vc + 1,
					Key: k, Sum: ga.sums[vc], Count: ga.counts[vc], Rows: ga.count,
				}
				if ga.countsExact[vc] == ga.counts[vc] && ga.counts[vc] > 0 {
					gs.SumExact = ga.sumsExact[vc].FormatES()
				}
				if gs.Count == 0 {
					gs.Count = ga.count
				}
				if agg.isHeader {
					if gc < len(agg.header) {
						gs.GroupHeader = strings.TrimSpace(agg.header[gc])
					}
					if vc == agg.virtualCol {
						gs.ValueHeader = strings.TrimSpace(agg.header[agg.qtyCol]) + " × " +
							strings.TrimSpace(agg.header[agg.priceCol]) + " (recalculado)"
					} else if vc < len(agg.header) {
						gs.ValueHeader = strings.TrimSpace(agg.header[vc])
					}
				}
				b.info.GroupSums = append(b.info.GroupSums, gs)
			}
		}
	}
}

// AnswerQuestion answers an analytical question over the extracted
// table at 0 tokens: filter by a mentioned category value
// (Lote=Norte), cantidad×precio recomputed, cached total excluded
// with its discrepancy, dirty cells named. ok=false when the file
// carries nothing that can answer it — the caller falls back to
// fragments/model instead of inventing.
func (d Document) AnswerQuestion(question string) (string, bool) {
	q := fold(question)
	if len(d.Info.Sheets) == 0 {
		return "", false
	}
	// Líder por agrupación: se responde desde los líderes
	// verificados en streaming, o se declara no verificable —
	// nunca se deja la pregunta sin cifra ni se inventa un ganador.
	if leaderAsk(q) {
		return d.answerLeader(q), true
	}
	if len(d.Info.GroupSums) == 0 && len(d.Info.Products) == 0 {
		return "", false
	}
	// Filter: longest mentioned category value wins; a mentioned
	// group header (lote) breaks ties toward that column.
	type filter struct {
		header, key, sheet string
		rows               int
		sums               []GroupSum
	}
	byFilter := map[string]*filter{}
	var filters []*filter
	for _, gs := range d.Info.GroupSums {
		id := gs.Sheet + "\x00" + gs.GroupHeader + "\x00" + gs.Key
		f := byFilter[id]
		if f == nil {
			f = &filter{header: gs.GroupHeader, key: gs.Key, sheet: gs.Sheet, rows: gs.Rows}
			byFilter[id] = f
			filters = append(filters, f)
		}
		f.sums = append(f.sums, gs)
	}
	var best *filter
	bestScore := -1
	for _, f := range filters {
		key := fold(f.key)
		if len([]rune(key)) < 2 || !containsWord(q, key) {
			continue
		}
		score := len([]rune(key))
		if f.header != "" && containsWord(q, fold(f.header)) {
			score += 100
		}
		if score > bestScore {
			best, bestScore = f, score
		}
	}

	var b strings.Builder
	answered := false
	if best != nil {
		answered = true
		fmt.Fprintf(&b, "Filtro %s=%s en %s: %d filas.", leaderLabel(best.header, 0), best.key, d.Info.Name, best.rows)
		// Product first, then the plain numeric columns.
		sort.SliceStable(best.sums, func(i, j int) bool {
			return strings.Contains(best.sums[i].ValueHeader, "recalculado") &&
				!strings.Contains(best.sums[j].ValueHeader, "recalculado")
		})
		for _, gs := range best.sums {
			if isPriceHeader(gs.ValueHeader) && !strings.Contains(gs.ValueHeader, "recalculado") && gs.Count > 0 {
				fmt.Fprintf(&b, "\n- %s: promedio %s (%d valores)", gs.ValueHeader, formatES(gs.Sum/float64(gs.Count), -1), gs.Count)
			} else {
				fmt.Fprintf(&b, "\n- %s: suma %s (%d valores)", leaderLabel(gs.ValueHeader, gs.ValueColumn), exactOr(gs.SumExact, gs.Sum), gs.Count)
			}
		}
	} else if len(d.Info.Products) > 0 &&
		(strings.Contains(q, "total") || strings.Contains(q, "suma") || strings.Contains(q, "cuanto") ||
			strings.Contains(q, "precio") || strings.Contains(q, "kilos") || strings.Contains(q, "cantidad")) {
		answered = true
		for _, p := range d.Info.Products {
			fmt.Fprintf(&b, "%s × %s recalculado en %s: suma %s (%d filas con ambos factores, %d filas de datos sin contar encabezado).",
				p.QtyHeader, p.PriceHeader, d.Info.Name, exactOr(p.RecomputedExact, p.Recomputed), p.Rows, d.Info.DataRows)
		}
	} else {
		// Header + absent value («lote Tunja» que no existe): 0
		// filas declaradas, nunca un hueco inventado.
		seenHeader := map[string]bool{}
		for _, f := range filters {
			if f.header == "" || seenHeader[f.header] {
				continue
			}
			seenHeader[f.header] = true
			re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(fold(f.header)) + `\s*[:=]?\s+([a-z0-9][a-z0-9-]*)`)
			m := re.FindStringSubmatch(q)
			if m == nil {
				continue
			}
			switch m[1] {
			case "que", "de", "del", "en", "y", "con", "por", "para", "suma", "total":
				continue
			}
			fmt.Fprintf(&b, "Filtro %s=%s en %s: 0 filas (valor ausente en el archivo); suma 0.",
				f.header, m[1], d.Info.Name)
			answered = true
			break
		}
	}
	if !answered {
		return "", false
	}
	for _, p := range d.Info.Products {
		if p.HasCached && math.Abs(p.Discrepancy) > discrepancyTol(p.Recomputed) {
			fmt.Fprintf(&b, "\nTotal cacheado en la columna %s (%s) excluido como autoridad; discrepancia %s contra lo recalculado (%s).",
				p.TotalHeader, exactOr(p.CachedExact, p.Cached), exactOr(p.DiscrepancyExact, p.Discrepancy), exactOr(p.RecomputedExact, p.Recomputed))
		}
	}
	for _, ct := range d.Info.CachedTotals {
		if math.Abs(ct.Discrepancy) > discrepancyTol(ct.Recomputed) {
			fmt.Fprintf(&b, "\nFila %s cacheada (fila %d) excluida de los totales: %s cacheado %s vs recalculado %s; discrepancia %s.",
				ct.Label, ct.Row, leaderLabel(ct.Header, ct.Column),
				exactOr(ct.CachedExact, ct.Cached), exactOr(ct.RecomputedExact, ct.Recomputed), exactOr(ct.DiscrepancyExact, ct.Discrepancy))
		}
	}
	if d.Info.DirtyCount > 0 {
		var named []string
		for i, dc := range d.Info.DirtyCells {
			if i >= 10 {
				break
			}
			named = append(named, fmt.Sprintf("%s (%s)=«%s»", dc.Ref, leaderLabel(dc.Header, dc.Column), dc.Value))
		}
		extra := ""
		if d.Info.DirtyCount > len(named) {
			extra = fmt.Sprintf(" y %d más", d.Info.DirtyCount-len(named))
		}
		fmt.Fprintf(&b, "\nCeldas sucias excluidas de los totales (%d): %s%s.",
			d.Info.DirtyCount, strings.Join(named, "; "), extra)
	}
	return b.String(), true
}

// leaderAsk reports an explicit group-leader question.
func leaderAsk(q string) bool {
	for _, w := range []string{"lider", "ganador", "mayor suma", "mas suma",
		"suma mas", "suma mayor", "grupo mayor", "categoria mayor"} {
		if strings.Contains(q, w) {
			return true
		}
	}
	return false
}

// answerLeader answers «¿cuál es el líder en kilos por ciudad?»
// from the verified streaming leaders, narrowing to the grouping /
// value columns the question names. When no leader is verifiable
// for what was asked, it says so with the data-row count instead
// of guessing.
func (d Document) answerLeader(q string) string {
	var named, all []GroupLeader
	for _, l := range d.Info.Leaders {
		all = append(all, l)
		groupNamed := l.GroupHeader != "" && containsWord(q, fold(l.GroupHeader))
		valueNamed := l.ValueHeader != "" && containsWord(q, fold(strings.Split(l.ValueHeader, " ×")[0]))
		if groupNamed || valueNamed {
			named = append(named, l)
		}
	}
	pick := named
	if len(pick) == 0 {
		// Nombraron una agrupación sin líder verificable: no se
		// sustituye por otro líder cualquiera.
		for _, s := range d.Info.Sheets {
			for _, h := range s.Header {
				if h != "" && containsWord(q, fold(h)) {
					return fmt.Sprintf("Líder por %s en %s: no verificable con los datos leídos (%d filas de datos sin contar encabezado); no afirmo un ganador sin verificarlo sobre todas las filas.",
						h, d.Info.Name, d.Info.DataRows)
				}
			}
		}
		pick = all
	}
	if len(pick) == 0 {
		return fmt.Sprintf("Líder por agrupación en %s: no verificable — no hay una columna de categorías con sumas numéricas verificables (%d filas de datos sin contar encabezado); no te invento un líder.",
			d.Info.Name, d.Info.DataRows)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Líder por agrupación en %s (%d filas de datos sin contar encabezado, verificado sobre todas las filas):",
		d.Info.Name, d.Info.DataRows)
	for _, l := range pick {
		fmt.Fprintf(&b, "\n- Líder en %s por %s: %s con %s (%d filas, %d grupos)",
			leaderLabel(l.ValueHeader, l.ValueColumn), leaderLabel(l.GroupHeader, l.GroupColumn),
			l.Leader, exactOr(l.LeaderSumExact, l.LeaderSum), l.LeaderCount, l.Groups)
		if l.Tied > 0 {
			fmt.Fprintf(&b, " — empate con %d grupo(s) más", l.Tied)
		}
	}
	return b.String()
}

func containsWord(haystack, needle string) bool {
	idx := strings.Index(haystack, needle)
	for idx >= 0 {
		beforeOK := idx == 0 || !isWordRune(rune(haystack[idx-1]))
		end := idx + len(needle)
		afterOK := end >= len(haystack) || !isWordRune(rune(haystack[end]))
		if beforeOK && afterOK {
			return true
		}
		next := strings.Index(haystack[idx+1:], needle)
		if next < 0 {
			return false
		}
		idx = idx + 1 + next
	}
	return false
}

func isWordRune(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= '0' && r <= '9'
}
