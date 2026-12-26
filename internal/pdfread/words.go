package pdfread

// Palabras con coordenadas (ítem 5) y orden de lectura en doble
// columna (ítem 6), estilo pdfplumber ligero: el flujo de contenido
// se interpreta siguiendo el estado de texto (Tf, Tm, Td/TD, T*, TL,
// Tc, Tw, Tz, Ts) y la matriz de transformación (q/Q/cm), y cada
// palabra sale con su caja (x0, y0, x1, y1) en puntos PDF con
// origen abajo a la izquierda: y0 es el borde inferior aproximado
// (línea base − 0,2·tamaño) e y1 el superior (línea base +
// 0,8·tamaño). El avance horizontal usa los anchos reales de la
// fuente cuando el PDF los trae (/Widths en fuentes simples, /W y
// /DW en CID) y una estimación AFM genérica cuando no (Helvetica
// base sin incrustar): en ese caso x1 es aproximado, declarado aquí
// y no disfrazado de medición exacta.

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

// Word es una palabra extraída con su caja en puntos PDF.
type Word struct {
	Text     string
	Page     int     // 1-basada
	X0, Y0   float64 // esquina inferior izquierda
	X1, Y1   float64 // esquina superior derecha
	FontSize float64
	// Column: 0 = columna única o izquierda, 1 = columna derecha,
	// -1 = línea a todo ancho (título o separador entre columnas).
	Column int
}

// PageWords devuelve las palabras de una página (1-basada) en orden
// de lectura: en doble columna, primero la columna izquierda
// completa y luego la derecha, con los títulos a todo ancho en su
// sitio vertical.
func (d *Document) PageWords(page int) ([]Word, error) {
	if page < 1 || page > len(d.pages) {
		return nil, errPageRange(page, len(d.pages))
	}
	out := make([]Word, len(d.words[page-1]))
	copy(out, d.words[page-1])
	return out, nil
}

// Words devuelve todas las palabras del documento en orden de
// lectura, cada una con su página.
func (d *Document) Words() []Word {
	var out []Word
	for _, ws := range d.words {
		out = append(out, ws...)
	}
	return out
}

// PageTexts devuelve el texto por página tal cual quedó extraído
// (las páginas escaneadas o sin texto quedan como cadena vacía),
// sin el error honesto de ExtractText: es la vista cruda que usa
// documentos/pdf para conservar su semántica histórica.
func (d *Document) PageTexts() []string {
	out := make([]string, len(d.pages))
	copy(out, d.pages)
	return out
}

type placedWord struct {
	Word
	line     int
	baseline float64
}

type textLine struct {
	id       int
	words    []placedWord
	x0, x1   float64
	baseline float64
	size     float64
	column   int
}

func (l *textLine) text() string {
	parts := make([]string, len(l.words))
	for i, w := range l.words {
		parts[i] = w.Text
	}
	return strings.Join(parts, " ")
}

// layoutPage interpreta los flujos de contenido de una página y
// devuelve su texto en orden de lectura y sus palabras con caja.
// wordCap acota las palabras retenidas (anti-DoS); capped declara
// que se alcanzó el tope y el texto quedó recortado por ello.
func layoutPage(contents [][]byte, fonts map[string]*fontInfo, pageNum, wordCap int) (text string, words []Word, capped bool) {
	var placed []placedWord
	lineID := 0
	for _, data := range contents {
		st := &textState{fonts: fonts, line: lineID}
		st.run(data)
		placed = append(placed, st.words...)
		lineID = st.line + 1
		if len(placed) > wordCap {
			placed = placed[:wordCap]
			capped = true
			break
		}
	}
	lines := groupLines(placed)
	ordered := orderLines(lines)
	var texts []string
	for _, l := range ordered {
		t := normalizeText(l.text())
		if t == "" {
			continue
		}
		texts = append(texts, t)
		for _, w := range l.words {
			ww := w.Word
			ww.Page = pageNum
			ww.Column = l.column
			words = append(words, ww)
		}
	}
	return strings.Join(texts, "\n"), words, capped
}

// groupLines agrupa palabras por línea lógica (la que marcan los
// operadores de posición), ordena cada línea por x y fusiona
// fragmentos partidos por formato cuando el hueco es menor que
// 0,18·tamaño (p. ej. negrita a mitad de palabra en LibreOffice).
func groupLines(placed []placedWord) []*textLine {
	byID := map[int]*textLine{}
	var order []*textLine
	for _, w := range placed {
		l, ok := byID[w.line]
		if !ok {
			l = &textLine{id: w.line, baseline: w.baseline, size: w.FontSize, x0: w.X0, x1: w.X1}
			byID[w.line] = l
			order = append(order, l)
		}
		l.words = append(l.words, w)
		if w.X0 < l.x0 {
			l.x0 = w.X0
		}
		if w.X1 > l.x1 {
			l.x1 = w.X1
		}
		if w.FontSize > l.size {
			l.size = w.FontSize
		}
	}
	for _, l := range order {
		sort.SliceStable(l.words, func(i, j int) bool { return l.words[i].X0 < l.words[j].X0 })
		merged := l.words[:0]
		for _, w := range l.words {
			if n := len(merged); n > 0 {
				prev := &merged[n-1]
				gap := w.X0 - prev.X1
				if gap < 0.18*prev.FontSize && math.Abs(w.baseline-prev.baseline) <= 2 {
					prev.Text += w.Text
					if w.X1 > prev.X1 {
						prev.X1 = w.X1
					}
					if w.Y0 < prev.Y0 {
						prev.Y0 = w.Y0
					}
					if w.Y1 > prev.Y1 {
						prev.Y1 = w.Y1
					}
					continue
				}
			}
			merged = append(merged, w)
		}
		l.words = merged
	}
	return order
}

// orderLines decide el orden de lectura. Sin canalón central claro
// es una sola columna: de arriba abajo (y descendente), con las
// líneas a igual altura en el orden del flujo. Con canalón, las
// líneas a todo ancho parten la página en bandas y dentro de cada
// banda va primero la columna izquierda completa y luego la
// derecha: así un artículo a doble columna dibujado línea a línea
// alternando columnas se lee columna a columna, no entrelazado.
func orderLines(lines []*textLine) []*textLine {
	if len(lines) == 0 {
		return lines
	}
	byY := func(ls []*textLine) {
		sort.SliceStable(ls, func(i, j int) bool {
			// Cubetas de 4 pt: líneas a la misma altura conservan
			// el orden del flujo (T* sin interlineado, etc.).
			bi, bj := int(ls[i].baseline/4), int(ls[j].baseline/4)
			if bi != bj {
				return bi > bj
			}
			return ls[i].id < ls[j].id
		})
	}
	gutter, ok := findGutter(lines)
	if !ok {
		byY(lines)
		return lines
	}
	var crossing, left, right []*textLine
	for _, l := range lines {
		switch {
		case l.x0 < gutter-6 && l.x1 > gutter+6:
			l.column = -1
			crossing = append(crossing, l)
		case l.x1 <= gutter+6:
			l.column = 0
			left = append(left, l)
		default:
			l.column = 1
			right = append(right, l)
		}
	}
	byY(crossing)
	// Bandas entre líneas a todo ancho, de arriba abajo.
	var out []*textLine
	emitBand := func(top, bottom float64) {
		var bandL, bandR []*textLine
		for _, l := range left {
			if l.baseline < top && l.baseline > bottom {
				bandL = append(bandL, l)
			}
		}
		for _, l := range right {
			if l.baseline < top && l.baseline > bottom {
				bandR = append(bandR, l)
			}
		}
		byY(bandL)
		byY(bandR)
		out = append(out, bandL...)
		out = append(out, bandR...)
	}
	top := math.Inf(1)
	for _, c := range crossing {
		emitBand(top, c.baseline)
		out = append(out, c)
		top = c.baseline
	}
	emitBand(top, math.Inf(-1))
	return out
}

// findGutter busca un canalón vertical en la zona central del texto
// que casi ninguna línea cruce, con al menos dos líneas a cada lado,
// hueco real de al menos 14 pt entre columnas y rangos verticales
// que se solapen (columnas lado a lado, no bloques apilados).
func findGutter(lines []*textLine) (float64, bool) {
	if len(lines) < 4 {
		return 0, false
	}
	minX, maxX := math.Inf(1), math.Inf(-1)
	for _, l := range lines {
		minX = math.Min(minX, l.x0)
		maxX = math.Max(maxX, l.x1)
	}
	extent := maxX - minX
	if extent < 200 {
		return 0, false
	}
	bestScore := -1.0
	bestX := 0.0
	for x := minX + 0.30*extent; x <= minX+0.70*extent; x += 2 {
		var nLeft, nRight, nCross int
		leftEdge, rightEdge := math.Inf(-1), math.Inf(1)
		var lTop, lBot, rTop, rBot float64
		lTop, rTop = math.Inf(-1), math.Inf(-1)
		lBot, rBot = math.Inf(1), math.Inf(1)
		for _, l := range lines {
			switch {
			case l.x0 < x-6 && l.x1 > x+6:
				nCross++
			case l.x1 <= x+6:
				nLeft++
				leftEdge = math.Max(leftEdge, l.x1)
				lTop = math.Max(lTop, l.baseline)
				lBot = math.Min(lBot, l.baseline)
			default:
				nRight++
				rightEdge = math.Min(rightEdge, l.x0)
				rTop = math.Max(rTop, l.baseline)
				rBot = math.Min(rBot, l.baseline)
			}
		}
		if nLeft < 2 || nRight < 2 || nCross > 2 || nCross >= nLeft+nRight {
			continue
		}
		gap := rightEdge - leftEdge
		if gap < 14 {
			continue
		}
		overlap := math.Min(lTop, rTop) - math.Max(lBot, rBot)
		minRange := math.Min(lTop-lBot, rTop-rBot)
		if minRange > 0 && overlap < 0.4*minRange {
			continue
		}
		// Menos cruces manda; luego canalón más ancho y columnas
		// más equilibradas.
		score := gap + float64(min(nLeft, nRight))*4 - float64(nCross)*40
		if score > bestScore {
			bestScore, bestX = score, (leftEdge+rightEdge)/2
		}
	}
	return bestX, bestScore >= 0
}

// --- estado de texto del flujo de contenido ---

type matrix struct{ a, b, c, d, e, f float64 }

func (m matrix) point(x, y float64) (float64, float64) {
	return m.a*x + m.c*y + m.e, m.b*x + m.d*y + m.f
}

// concat devuelve m ∘ n (primero n, luego m), como el cm de PDF.
func (m matrix) concat(n matrix) matrix {
	return matrix{
		a: m.a*n.a + m.c*n.b,
		b: m.b*n.a + m.d*n.b,
		c: m.a*n.c + m.c*n.d,
		d: m.b*n.c + m.d*n.d,
		e: m.a*n.e + m.c*n.f + m.e,
		f: m.b*n.e + m.d*n.f + m.f,
	}
}

type textState struct {
	fonts   map[string]*fontInfo
	font    string
	size    float64
	x, y    float64 // posición actual en espacio de texto
	lineX   float64 // inicio de la línea actual
	leading float64
	tc, tw  float64 // espaciado de carácter y de palabra
	tz      float64 // escala horizontal %
	rise    float64
	ctm     matrix
	stack   []matrix
	line    int
	words   []placedWord
	shown   bool // ya se mostró texto en la línea actual
}

func (st *textState) newLine() {
	if st.shown {
		st.line++
		st.shown = false
	}
}

// show decodifica una cadena mostrada y la parte en palabras con
// caja, avanzando x según anchos de glifo, Tc, Tw y Tz. Un hueco
// TJ grande (número ≤ −100) también parte palabra.
func (st *textState) show(items []arrItem) {
	fi := st.fonts[st.font]
	size := st.size
	if size <= 0 {
		size = 12
	}
	hscale := 1.0
	if st.tz > 0 {
		hscale = st.tz / 100
	}
	var cur strings.Builder
	curX := st.x
	flush := func() {
		if cur.Len() == 0 {
			return
		}
		st.emit(cur.String(), curX, st.x, size)
		cur.Reset()
	}
	for _, it := range items {
		if it.isNum {
			if it.num <= -100 {
				flush() // antes de avanzar: la caja no incluye el hueco
			}
			st.x += -it.num / 1000 * size * hscale
			if it.num <= -100 {
				curX = st.x
			}
			continue
		}
		for _, g := range decodeGlyphs(it.raw, fi, st.fonts) {
			if g.text == " " || g.text == "\t" || g.text == "\n" || g.text == "\r" {
				flush()
				st.x += (g.width/1000*size + st.tc + st.tw) * hscale
				curX = st.x
				continue
			}
			if cur.Len() == 0 {
				curX = st.x
			}
			cur.WriteString(g.text)
			st.x += (g.width/1000*size + st.tc) * hscale
		}
	}
	flush()
	st.shown = true
}

// emit registra una palabra transformando su caja por la CTM.
func (st *textState) emit(text string, x0, x1, size float64) {
	yBase := st.y + st.rise
	corners := [][2]float64{
		{x0, yBase - 0.2*size}, {x1, yBase - 0.2*size},
		{x0, yBase + 0.8*size}, {x1, yBase + 0.8*size},
	}
	w := Word{Text: text, X0: math.Inf(1), Y0: math.Inf(1), X1: math.Inf(-1), Y1: math.Inf(-1)}
	for _, c := range corners {
		px, py := st.ctm.point(c[0], c[1])
		w.X0 = math.Min(w.X0, px)
		w.X1 = math.Max(w.X1, px)
		w.Y0 = math.Min(w.Y0, py)
		w.Y1 = math.Max(w.Y1, py)
	}
	scaleY := math.Hypot(st.ctm.c, st.ctm.d)
	if scaleY == 0 {
		scaleY = 1
	}
	w.FontSize = size * scaleY
	_, baseY := st.ctm.point(x0, yBase)
	st.words = append(st.words, placedWord{Word: w, line: st.line, baseline: baseY})
}

func numsOf(stack []operand) []float64 {
	var out []float64
	for _, o := range stack {
		if o.isNum {
			out = append(out, o.num)
		}
	}
	return out
}

// run interpreta un flujo de contenido. Solo los operadores de
// mostrar texto producen palabras; el resto mueve el estado o se
// ignora, así una página escaneada produce cero palabras, nunca
// texto inventado.
func (st *textState) run(data []byte) {
	if st.ctm == (matrix{}) {
		st.ctm = matrix{a: 1, d: 1}
	}
	if st.tz == 0 {
		st.tz = 100
	}
	var stack []operand
	i := 0
	for i < len(data) {
		c := data[i]
		switch {
		case isWS(c):
			i++
		case c == '%':
			for i < len(data) && data[i] != '\n' && data[i] != '\r' {
				i++
			}
		case c == '(':
			s, next, ok := parseLiteralRaw(data, i)
			if !ok {
				return
			}
			stack = append(stack, operand{raw: s})
			i = next
		case c == '<' && i+1 < len(data) && data[i+1] == '<':
			depth := 0
			for i+1 < len(data) {
				if data[i] == '<' && data[i+1] == '<' {
					depth++
					i += 2
				} else if data[i] == '>' && data[i+1] == '>' {
					depth--
					i += 2
					if depth == 0 {
						break
					}
				} else {
					i++
				}
			}
		case c == '<':
			s, next, ok := parseHexRaw(data, i)
			if !ok {
				i++
				continue
			}
			stack = append(stack, operand{raw: s})
			i = next
		case c == '[':
			arr, next := parseArray(data, i)
			stack = append(stack, operand{arr: arr, isArr: true})
			i = next
		case c == '/':
			i++
			start := i
			for i < len(data) && !isWS(data[i]) && !strings.ContainsRune("()<>[]{}/%", rune(data[i])) {
				i++
			}
			stack = append(stack, operand{name: decodeName(string(data[start:i]))})
		case c == ']':
			i++
		case isNumberStart(data, i):
			j := i
			for j < len(data) && (data[j] >= '0' && data[j] <= '9' || data[j] == '.' || data[j] == '+' || data[j] == '-') {
				j++
			}
			if n, err := parsePDFNumber(string(data[i:j])); err == nil {
				stack = append(stack, operand{num: n, isNum: true})
			}
			i = j
		default:
			j := i
			for j < len(data) && (isNameChar(data[j]) || data[j] == '\'' || data[j] == '"' || data[j] == '*') {
				j++
			}
			if j == i {
				i++
				continue
			}
			op := string(data[i:j])
			i = j
			st.apply(op, stack)
			stack = stack[:0]
		}
	}
}

func (st *textState) apply(op string, stack []operand) {
	nums := numsOf(stack)
	lastString := func() []arrItem {
		for k := len(stack) - 1; k >= 0; k-- {
			if !stack[k].isNum && !stack[k].isArr && stack[k].name == "" {
				return []arrItem{{raw: stack[k].raw}}
			}
		}
		return nil
	}
	switch op {
	case "BT":
		st.x, st.y, st.lineX = 0, 0, 0
	case "ET":
		st.newLine()
	case "Tf":
		for k := len(stack) - 1; k >= 0; k-- {
			if stack[k].name != "" {
				st.font = stack[k].name
				break
			}
		}
		if len(nums) > 0 {
			st.size = nums[len(nums)-1]
		}
	case "Td", "TD":
		if len(nums) >= 2 {
			tx, ty := nums[len(nums)-2], nums[len(nums)-1]
			if op == "TD" {
				st.leading = -ty
			}
			st.lineX += tx
			st.y += ty
			st.x = st.lineX
			if math.Abs(ty) > 2 {
				st.newLine()
			}
		}
	case "Tm":
		if len(nums) >= 6 {
			n := nums[len(nums)-6:]
			newX, newY := n[4], n[5]
			// Línea nueva si cambia la altura o si x salta hacia
			// atrás a la misma altura (otra columna o celda).
			if st.shown && (math.Abs(newY-st.y) > 2 || newX < st.lineX-2) {
				st.newLine()
			}
			st.x, st.y, st.lineX = newX, newY, newX
		}
	case "TL":
		if len(nums) > 0 {
			st.leading = nums[len(nums)-1]
		}
	case "T*":
		st.y -= st.leading
		st.x = st.lineX
		st.newLine()
	case "Tc":
		if len(nums) > 0 {
			st.tc = nums[len(nums)-1]
		}
	case "Tw":
		if len(nums) > 0 {
			st.tw = nums[len(nums)-1]
		}
	case "Tz":
		if len(nums) > 0 {
			st.tz = nums[len(nums)-1]
		}
	case "Ts":
		if len(nums) > 0 {
			st.rise = nums[len(nums)-1]
		}
	case "Tj":
		st.show(lastString())
	case "'":
		st.y -= st.leading
		st.x = st.lineX
		st.newLine()
		st.show(lastString())
	case "\"":
		if len(nums) >= 2 {
			st.tw, st.tc = nums[len(nums)-2], nums[len(nums)-1]
		}
		st.y -= st.leading
		st.x = st.lineX
		st.newLine()
		st.show(lastString())
	case "TJ":
		for k := len(stack) - 1; k >= 0; k-- {
			if stack[k].isArr {
				st.show(stack[k].arr)
				break
			}
		}
	case "q":
		st.stack = append(st.stack, st.ctm)
	case "Q":
		if n := len(st.stack); n > 0 {
			st.ctm = st.stack[n-1]
			st.stack = st.stack[:n-1]
		}
	case "cm":
		if len(nums) >= 6 {
			n := nums[len(nums)-6:]
			st.ctm = st.ctm.concat(matrix{n[0], n[1], n[2], n[3], n[4], n[5]})
		}
	}
}

func parsePDFNumber(s string) (float64, error) {
	return strconv.ParseFloat(s, 64)
}
