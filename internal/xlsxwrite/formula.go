package xlsxwrite

import (
	"math"
	"strconv"
	"strings"
)

// Mini-evaluador de fórmulas para poblar el valor cacheado <v> al
// escribir el .xlsx: lectores que no recalculan (incluido el
// internal/office de la casa) muestran el resultado en vez de la
// fórmula cruda. Excel/LibreOffice igual recalculan al abrir
// (fullCalcOnLoad="1"), así que el caché nunca manda sobre ellos.
//
// Alcance deliberado y honesto: SUM, AVERAGE, MIN, MAX y COUNT
// (anidados), referencias simples, rangos, rangos con hoja
// (Datos!A1:B2, 'Hoja 1'!A1, Datos:Resumen!A1 3D), columna/fila
// completa (A:A, 1:1), literales numéricos y de texto, TRUE/FALSE,
// paréntesis y menos unario. Todo lo demás (B3*C3, VLOOKUP, nombres
// definidos) NO se inventa: la celda queda sin <v> y el lector que
// recalcula hace su trabajo. Errores que sí se cachean como t="e":
// #DIV/0! (AVERAGE sin números), #VALUE! (argumento de texto
// directo, fórmula soportada mal formada), #REF! (hoja inexistente
// o referencia fuera de la grilla) y #NUM! (resultado no finito).
// Un ciclo (A1=SUM(B1), B1=SUM(A1)) se detecta y queda sin <v>:
// OOXML no tiene código de error de circularidad y Excel avisa al
// recalcular; cachear un número falso sería peor.
//
// Semántica Excel en rangos/referencias: texto y vacíos se ignoran
// en las cinco funciones; COUNT cuenta solo números; MIN/MAX sin
// números dan 0; un error en una celda referenciada se propaga.

// evalOutcome es el resultado de evaluar una fórmula: o un número
// cacheable, o un código de error cacheable, o nada (ok=false:
// no soportada o ciclo, la celda va sin <v>).
type evalOutcome struct {
	value   float64
	errCode string
	ok      bool
}

type cellKey struct {
	sheet, row, col int // 0-based
}

// evaluator resuelve referencias entre todas las hojas del libro,
// con memoización por celda y detección de ciclos por pila.
type evaluator struct {
	sheets   []Sheet
	byName   map[string]int // nombre en minúsculas -> índice
	cache    map[cellKey]evalOutcome
	visiting map[cellKey]bool
	depth    int
	// depthHits cuenta choques con maxEvalDepth: un resultado sin
	// caché por profundidad no se memoriza, porque evaluado desde
	// más cerca sí podría resolverse.
	depthHits int
}

const maxEvalDepth = 200

// newEvaluator indexa las hojas por su nombre ya limpio y, si el
// nombre original difiere (caracteres reemplazados, duplicado con
// sufijo), también por el original: la fórmula del usuario nombra
// la hoja como él la escribió.
func newEvaluator(cleaned []Sheet, originalNames []string) *evaluator {
	ev := &evaluator{
		sheets:   cleaned,
		byName:   map[string]int{},
		cache:    map[cellKey]evalOutcome{},
		visiting: map[cellKey]bool{},
	}
	for i, sh := range cleaned {
		ev.byName[strings.ToLower(sh.Name)] = i
	}
	for i, name := range originalNames {
		key := strings.ToLower(strings.TrimSpace(name))
		if key != "" {
			if _, taken := ev.byName[key]; !taken {
				ev.byName[key] = i
			}
		}
	}
	return ev
}

// formulaOutcome evalúa la fórmula de una celda concreta.
func (ev *evaluator) formulaOutcome(sheet, row, col int) evalOutcome {
	key := cellKey{sheet, row, col}
	if out, hit := ev.cache[key]; hit {
		return out
	}
	if ev.visiting[key] {
		return evalOutcome{} // ciclo
	}
	if ev.depth >= maxEvalDepth {
		ev.depthHits++
		return evalOutcome{} // cadena absurdamente larga
	}
	cell := ev.sheets[sheet].Rows[row][col]
	ev.visiting[key] = true
	ev.depth++
	hitsBefore := ev.depthHits
	out := ev.evalFormula(sheet, cell.Formula)
	ev.depth--
	delete(ev.visiting, key)
	if ev.depthHits == hitsBefore {
		ev.cache[key] = out
	}
	return out
}

// evalFormula parsea y evalúa una fórmula suelta en el contexto de
// una hoja (las referencias sin hoja apuntan a esa hoja).
func (ev *evaluator) evalFormula(sheet int, formula string) evalOutcome {
	f := strings.TrimSpace(formula)
	f = strings.TrimPrefix(f, "=")
	f = strings.TrimSpace(f)
	if f == "" {
		return evalOutcome{errCode: "#VALUE!", ok: true}
	}
	p := &formulaParser{ev: ev, sheet: sheet, src: f}
	node, perr := p.parseExpr()
	if perr == errUnsupported {
		return evalOutcome{}
	}
	if perr != nil {
		return evalOutcome{errCode: "#VALUE!", ok: true}
	}
	p.skipSpaces()
	if p.pos < len(p.src) {
		// Sobró fórmula: un operador binario (A1+B1, B3*C3) es
		// Excel válido que no evaluamos; cualquier otra cosa es
		// una fórmula mal formada.
		if strings.ContainsRune("+-*/^&%<>=", rune(p.src[p.pos])) {
			return evalOutcome{}
		}
		return evalOutcome{errCode: "#VALUE!", ok: true}
	}
	return ev.evalNode(node)
}

// --- AST mínimo ---

type nodeKind int

const (
	nodeNumber nodeKind = iota
	nodeText
	nodeBool
	nodeRef   // una celda (o error #REF! si refErr != "")
	nodeRange // rectángulo, posiblemente 3D entre hojas
	nodeCall
	nodeNeg
)

type node struct {
	kind    nodeKind
	num     float64
	text    string
	sheet   int // hoja inicial (ref/rango)
	sheetTo int // hoja final del rango 3D; = sheet si no es 3D
	row     int // 0-based; -1 = fila completa
	col     int // 0-based; -1 = columna completa
	rowTo   int
	colTo   int
	refErr  string
	fn      string
	args    []*node
	child   *node
}

// --- Parser ---

type parseError int

const (
	errMalformed parseError = iota + 1
	errUnsupported
)

func (e parseError) Error() string {
	if e == errUnsupported {
		return "xlsxwrite: fórmula no soportada por el mini-evaluador"
	}
	return "xlsxwrite: fórmula mal formada"
}

type formulaParser struct {
	ev    *evaluator
	sheet int
	src   string
	pos   int
}

func (p *formulaParser) skipSpaces() {
	for p.pos < len(p.src) && (p.src[p.pos] == ' ' || p.src[p.pos] == '\t') {
		p.pos++
	}
}

func (p *formulaParser) peek() byte {
	p.skipSpaces()
	if p.pos >= len(p.src) {
		return 0
	}
	return p.src[p.pos]
}

// parseExpr parsea un operando: literal, referencia/rango, llamada
// soportada, paréntesis o menos unario. Los operadores binarios no
// se consumen: quien llama decide (no soportado, sin <v>).
func (p *formulaParser) parseExpr() (*node, error) {
	c := p.peek()
	switch {
	case c == 0:
		return nil, errMalformed
	case c == '(':
		p.pos++
		inner, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if p.peek() != ')' {
			return nil, errMalformed
		}
		p.pos++
		return inner, nil
	case c == '-' || c == '+':
		p.pos++
		inner, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if c == '+' {
			return inner, nil
		}
		return &node{kind: nodeNeg, child: inner}, nil
	case c == '"':
		return p.parseString()
	case c >= '0' && c <= '9' || c == '.':
		return p.parseNumber()
	case c == '\'':
		return p.parseQuotedSheetRef()
	case c == '$' || isLetter(c) || c == '_':
		return p.parseNameOrRef()
	default:
		return nil, errMalformed
	}
}

func isLetter(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
}

func (p *formulaParser) parseString() (*node, error) {
	p.pos++ // comilla inicial
	var b strings.Builder
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if c == '"' {
			if p.pos+1 < len(p.src) && p.src[p.pos+1] == '"' {
				b.WriteByte('"')
				p.pos += 2
				continue
			}
			p.pos++
			return &node{kind: nodeText, text: b.String()}, nil
		}
		b.WriteByte(c)
		p.pos++
	}
	return nil, errMalformed
}

func (p *formulaParser) parseNumber() (*node, error) {
	start := p.pos
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if c >= '0' && c <= '9' || c == '.' {
			p.pos++
			continue
		}
		if c == 'e' || c == 'E' {
			// Exponente solo si sigue dígito o signo+dígito; si no,
			// la e es de otra cosa (p. ej. referencia mal puesta).
			j := p.pos + 1
			if j < len(p.src) && (p.src[j] == '+' || p.src[j] == '-') {
				j++
			}
			if j < len(p.src) && p.src[j] >= '0' && p.src[j] <= '9' {
				p.pos = j
				for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
					p.pos++
				}
			}
			break
		}
		break
	}
	text := p.src[start:p.pos]
	if isRowShape(text) && p.peek() == ':' {
		// Fila completa: SUM(1:1).
		return p.parseRangeTail(p.sheet, p.sheet, text)
	}
	v, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return nil, errMalformed
	}
	n := &node{kind: nodeNumber, num: v}
	if p.peek() == '%' {
		p.pos++
		n.num = v / 100
	}
	return n, nil
}

// parseQuotedSheetRef parsea 'Nombre de hoja'!A1[:B2] y también el
// 3D 'Hoja 1':'Hoja 3'!A1.
func (p *formulaParser) parseQuotedSheetRef() (*node, error) {
	name, err := p.parseQuotedName()
	if err != nil {
		return nil, err
	}
	if p.peek() == ':' {
		p.pos++
		var nameTo string
		if p.peek() == '\'' {
			var err error
			nameTo, err = p.parseQuotedName()
			if err != nil {
				return nil, err
			}
		} else {
			// 3D mixto: 'Hoja 1':Hoja3!A1.
			start := p.pos
			for p.pos < len(p.src) {
				c := p.src[p.pos]
				if isLetter(c) || c >= '0' && c <= '9' || c == '_' || c == '.' {
					p.pos++
					continue
				}
				break
			}
			if p.pos == start {
				return nil, errMalformed
			}
			nameTo = p.src[start:p.pos]
		}
		if p.peek() != '!' {
			return nil, errMalformed
		}
		p.pos++
		return p.parseRefTail(name, nameTo)
	}
	if p.peek() != '!' {
		return nil, errUnsupported // texto entre comillas simples suelto
	}
	p.pos++
	return p.parseRefTail(name, "")
}

func (p *formulaParser) parseQuotedName() (string, error) {
	p.pos++ // comilla inicial
	var b strings.Builder
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if c == '\'' {
			if p.pos+1 < len(p.src) && p.src[p.pos+1] == '\'' {
				b.WriteByte('\'')
				p.pos += 2
				continue
			}
			p.pos++
			return b.String(), nil
		}
		b.WriteByte(c)
		p.pos++
	}
	return "", errMalformed
}

// parseNameOrRef distingue llamada a función, TRUE/FALSE,
// referencia con o sin hoja, rango y nombre definido.
func (p *formulaParser) parseNameOrRef() (*node, error) {
	start := p.pos
	// Identificador amplio: letras, dígitos, _, ., $ (hojas sin
	// comillas y referencias $A$1 comparten alfabeto).
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if isLetter(c) || c >= '0' && c <= '9' || c == '_' || c == '.' || c == '$' {
			p.pos++
			continue
		}
		break
	}
	ident := p.src[start:p.pos]
	switch p.peek() {
	case '(':
		return p.parseCall(ident)
	case '!':
		p.pos++
		return p.parseRefTail(ident, "")
	case ':':
		// Puede ser rango A1:B2, columna A:A, fila 1:1 (la fila
		// entra por parseNumber, no aquí) o 3D Hoja1:Hoja3!A1.
		save := p.pos
		p.pos++
		if p.peek() == '\'' {
			nameTo, err := p.parseQuotedName()
			if err != nil {
				return nil, err
			}
			if p.peek() != '!' {
				return nil, errMalformed
			}
			p.pos++
			return p.parseRefTail(ident, nameTo)
		}
		// 3D sin comillas: segundo identificador seguido de '!'.
		// Si no hay '!', era un rango y se reinterpreta.
		secondStart := p.pos
		for p.pos < len(p.src) {
			c := p.src[p.pos]
			if isLetter(c) || c >= '0' && c <= '9' || c == '_' || c == '.' || c == '$' {
				p.pos++
				continue
			}
			break
		}
		if p.peek() == '!' && secondStart < p.pos {
			nameTo := p.src[secondStart:p.pos]
			p.pos++
			return p.parseRefTail(ident, nameTo)
		}
		p.pos = save
		return p.parseRangeTail(p.sheet, p.sheet, ident)
	}
	switch strings.ToUpper(ident) {
	case "TRUE":
		return &node{kind: nodeBool, num: 1}, nil
	case "FALSE":
		return &node{kind: nodeBool, num: 0}, nil
	}
	if col, row, ok := parseCellRef(ident); ok {
		return &node{kind: nodeRef, sheet: p.sheet, sheetTo: p.sheet, col: col, row: row}, nil
	}
	if isCellRefShape(ident) {
		// Forma de referencia pero fuera de la grilla (A0, XFE1).
		return &node{kind: nodeRef, sheet: p.sheet, sheetTo: p.sheet, refErr: "#REF!"}, nil
	}
	return nil, errUnsupported // nombre definido u otra cosa
}

var supportedFunctions = map[string]bool{
	"SUM": true, "AVERAGE": true, "MIN": true, "MAX": true, "COUNT": true,
}

func (p *formulaParser) parseCall(name string) (*node, error) {
	fn := strings.TrimPrefix(strings.ToUpper(name), "_XLFN.")
	if !supportedFunctions[fn] {
		return nil, errUnsupported
	}
	p.pos++ // '('
	call := &node{kind: nodeCall, fn: fn}
	if p.peek() == ')' {
		p.pos++
		return call, nil // sin argumentos: #VALUE! al evaluar
	}
	for {
		arg, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		call.args = append(call.args, arg)
		switch p.peek() {
		case ',', ';':
			p.pos++
		case ')':
			p.pos++
			return call, nil
		default:
			// Operador binario dentro del argumento (SUM(A1+B1)):
			// Excel válido, fuera del mini-evaluador.
			if p.pos < len(p.src) && strings.ContainsRune("+-*/^&%<>=", rune(p.src[p.pos])) {
				return nil, errUnsupported
			}
			return nil, errMalformed
		}
	}
}

// parseRefTail parsea la referencia tras "Hoja!" (o el par 3D):
// A1, A1:B2, A:A, 1:1.
func (p *formulaParser) parseRefTail(sheetName, sheetToName string) (*node, error) {
	sheetIdx, ok := p.ev.byName[strings.ToLower(sheetName)]
	if !ok {
		// Hoja inexistente: consumir la referencia para que el
		// resto de la fórmula parsee y el error sea #REF!.
		if _, err := p.parseRefToken(); err != nil {
			return nil, err
		}
		if p.peek() == ':' {
			p.pos++
			if _, err := p.parseRefToken(); err != nil {
				return nil, err
			}
		}
		return &node{kind: nodeRef, sheet: p.sheet, sheetTo: p.sheet, refErr: "#REF!"}, nil
	}
	sheetTo := sheetIdx
	if sheetToName != "" {
		idx, ok := p.ev.byName[strings.ToLower(sheetToName)]
		if !ok {
			if _, err := p.parseRefToken(); err != nil {
				return nil, err
			}
			if p.peek() == ':' {
				p.pos++
				if _, err := p.parseRefToken(); err != nil {
					return nil, err
				}
			}
			return &node{kind: nodeRef, sheet: p.sheet, sheetTo: p.sheet, refErr: "#REF!"}, nil
		}
		sheetTo = idx
	}
	ident, err := p.parseRefToken()
	if err != nil {
		return nil, err
	}
	if p.peek() == ':' {
		return p.parseRangeTail(sheetIdx, sheetTo, ident)
	}
	col, row, ok := parseCellRef(ident)
	if !ok {
		if isCellRefShape(ident) || isColumnShape(ident) || isRowShape(ident) {
			return &node{kind: nodeRef, sheet: sheetIdx, sheetTo: sheetTo, refErr: "#REF!"}, nil
		}
		return nil, errMalformed
	}
	if sheetTo != sheetIdx {
		return &node{kind: nodeRange, sheet: sheetIdx, sheetTo: sheetTo,
			col: col, row: row, colTo: col, rowTo: row}, nil
	}
	return &node{kind: nodeRef, sheet: sheetIdx, sheetTo: sheetTo, col: col, row: row}, nil
}

func (p *formulaParser) parseRefToken() (string, error) {
	p.skipSpaces()
	start := p.pos
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if isLetter(c) || c >= '0' && c <= '9' || c == '$' {
			p.pos++
			continue
		}
		break
	}
	if p.pos == start {
		return "", errMalformed
	}
	return p.src[start:p.pos], nil
}

// parseRangeTail completa "primero:segundo" donde el parser está
// sobre el ':'. Cubre A1:B2, A:A y 1:1.
func (p *formulaParser) parseRangeTail(sheet, sheetTo int, first string) (*node, error) {
	p.pos++ // ':'
	second, err := p.parseRefToken()
	if err != nil {
		return nil, err
	}
	n := &node{kind: nodeRange, sheet: sheet, sheetTo: sheetTo}
	c1, r1, ok1 := parseCellRef(first)
	c2, r2, ok2 := parseCellRef(second)
	switch {
	case ok1 && ok2:
		n.col, n.row, n.colTo, n.rowTo = c1, r1, c2, r2
	case isColumnShape(first) && isColumnShape(second):
		n.col, n.colTo = columnIndex(first), columnIndex(second)
		n.row, n.rowTo = -1, -1
		if n.col < 0 || n.colTo < 0 || n.col >= 16384 || n.colTo >= 16384 {
			n.refErr = "#REF!"
		}
	case isRowShape(first) && isRowShape(second):
		n.row, n.rowTo = atoiSafe(first)-1, atoiSafe(second)-1
		n.col, n.colTo = -1, -1
		if n.row < 0 || n.rowTo < 0 || n.row >= 1048576 || n.rowTo >= 1048576 {
			n.refErr = "#REF!"
		}
	default:
		if isCellRefShape(first) || isCellRefShape(second) {
			n.refErr = "#REF!"
			return n, nil
		}
		return nil, errMalformed
	}
	if n.colTo >= 0 && n.colTo < n.col {
		n.col, n.colTo = n.colTo, n.col
	}
	if n.rowTo >= 0 && n.rowTo < n.row {
		n.row, n.rowTo = n.rowTo, n.row
	}
	if n.sheetTo < n.sheet {
		n.sheet, n.sheetTo = n.sheetTo, n.sheet
	}
	return n, nil
}

func atoiSafe(s string) int {
	n, _ := strconv.Atoi(strings.ReplaceAll(s, "$", ""))
	return n
}

// parseCellRef parsea $BC$12 a columna/fila 0-based dentro de la
// grilla Excel (XFD1048576).
func parseCellRef(ref string) (col, row int, ok bool) {
	ref = strings.ReplaceAll(ref, "$", "")
	i := 0
	for i < len(ref) && isLetter(ref[i]) {
		i++
	}
	if i == 0 || i == len(ref) || i > 3 {
		return 0, 0, false
	}
	col = columnIndex(ref[:i])
	if col < 0 || col >= 16384 {
		return 0, 0, false
	}
	rowNum, err := strconv.Atoi(ref[i:])
	if err != nil || rowNum < 1 || rowNum > 1048576 {
		return 0, 0, false
	}
	return col, rowNum - 1, true
}

// isCellRefShape: letras+dígitos con forma de referencia aunque
// caiga fuera de la grilla.
func isCellRefShape(ref string) bool {
	ref = strings.ReplaceAll(ref, "$", "")
	i := 0
	for i < len(ref) && isLetter(ref[i]) {
		i++
	}
	if i == 0 || i == len(ref) {
		return false
	}
	for ; i < len(ref); i++ {
		if ref[i] < '0' || ref[i] > '9' {
			return false
		}
	}
	return true
}

func isColumnShape(ref string) bool {
	ref = strings.ReplaceAll(ref, "$", "")
	if ref == "" || len(ref) > 3 {
		return false
	}
	for i := 0; i < len(ref); i++ {
		if !isLetter(ref[i]) {
			return false
		}
	}
	return true
}

func isRowShape(ref string) bool {
	ref = strings.ReplaceAll(ref, "$", "")
	if ref == "" {
		return false
	}
	for i := 0; i < len(ref); i++ {
		if ref[i] < '0' || ref[i] > '9' {
			return false
		}
	}
	return true
}

// columnIndex convierte letras de columna a índice 0-based.
func columnIndex(letters string) int {
	letters = strings.ReplaceAll(letters, "$", "")
	if letters == "" {
		return -1
	}
	col := 0
	for i := 0; i < len(letters); i++ {
		c := letters[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		if c < 'A' || c > 'Z' {
			return -1
		}
		col = col*26 + int(c-'A'+1)
		if col > 16384 {
			return col - 1 // fuera de grilla; el llamador decide
		}
	}
	return col - 1
}

// --- Evaluación ---

func (ev *evaluator) evalNode(n *node) evalOutcome {
	switch n.kind {
	case nodeNumber, nodeBool:
		return finiteOutcome(n.num)
	case nodeText:
		if v, ok := parseTextNumber(n.text); ok {
			return finiteOutcome(v)
		}
		return evalOutcome{errCode: "#VALUE!", ok: true}
	case nodeNeg:
		inner := ev.evalNode(n.child)
		if !inner.ok || inner.errCode != "" {
			return inner
		}
		return finiteOutcome(-inner.value)
	case nodeRef:
		if n.refErr != "" {
			return evalOutcome{errCode: n.refErr, ok: true}
		}
		kind, value, errCode := ev.cellValue(n.sheet, n.row, n.col)
		switch kind {
		case cellNumber:
			return finiteOutcome(value)
		case cellError:
			return evalOutcome{errCode: errCode, ok: true}
		case cellEmpty:
			return evalOutcome{value: 0, ok: true} // =A1 vacía da 0
		case cellText:
			return evalOutcome{} // texto: no cachear número falso
		default:
			return evalOutcome{} // fórmula no soportada/ciclo
		}
	case nodeRange:
		// Rango suelto fuera de función: resultado matricial que
		// no cacheamos como un solo número.
		if n.refErr != "" {
			return evalOutcome{errCode: n.refErr, ok: true}
		}
		return evalOutcome{}
	case nodeCall:
		return ev.evalCall(n)
	}
	return evalOutcome{}
}

func finiteOutcome(v float64) evalOutcome {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return evalOutcome{errCode: "#NUM!", ok: true}
	}
	return evalOutcome{value: v, ok: true}
}

func parseTextNumber(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "%") {
		v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(s, "%")), 64)
		if err != nil {
			return 0, false
		}
		return v / 100, true
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil
}

type cellKind int

const (
	cellEmpty cellKind = iota
	cellNumber
	cellText
	cellError
	cellUnknown // fórmula no evaluable o ciclo
)

// cellValue clasifica una celda para el evaluador. Fuera de los
// datos escritos la celda está vacía (la grilla Excel es enorme,
// pero lo no escrito no aporta números).
func (ev *evaluator) cellValue(sheet, row, col int) (cellKind, float64, string) {
	if sheet < 0 || sheet >= len(ev.sheets) {
		return cellError, 0, "#REF!"
	}
	rows := ev.sheets[sheet].Rows
	if row < 0 || row >= len(rows) || col < 0 || col >= len(rows[row]) {
		return cellEmpty, 0, ""
	}
	cell := rows[row][col]
	switch {
	case cell.Formula != "":
		out := ev.formulaOutcome(sheet, row, col)
		switch {
		case !out.ok:
			return cellUnknown, 0, ""
		case out.errCode != "":
			return cellError, 0, out.errCode
		default:
			return cellNumber, out.value, ""
		}
	case cell.Number != nil:
		if math.IsNaN(*cell.Number) || math.IsInf(*cell.Number, 0) {
			return cellError, 0, "#NUM!"
		}
		return cellNumber, *cell.Number, ""
	case cell.Text != "":
		return cellText, 0, ""
	default:
		return cellEmpty, 0, ""
	}
}

// evalCall evalúa SUM/AVERAGE/MIN/MAX/COUNT juntando los números
// de sus argumentos con semántica Excel.
func (ev *evaluator) evalCall(n *node) evalOutcome {
	if len(n.args) == 0 {
		return evalOutcome{errCode: "#VALUE!", ok: true}
	}
	var nums []float64
	for _, arg := range n.args {
		out := ev.collectArg(n.fn, arg, &nums)
		if !out.ok || out.errCode != "" {
			return out
		}
	}
	switch n.fn {
	case "COUNT":
		return evalOutcome{value: float64(len(nums)), ok: true}
	case "SUM", "AVERAGE":
		sum := 0.0
		for _, v := range nums {
			sum += v
		}
		if n.fn == "SUM" {
			return finiteOutcome(sum)
		}
		if len(nums) == 0 {
			return evalOutcome{errCode: "#DIV/0!", ok: true}
		}
		return finiteOutcome(sum / float64(len(nums)))
	case "MIN", "MAX":
		if len(nums) == 0 {
			return evalOutcome{value: 0, ok: true}
		}
		best := nums[0]
		for _, v := range nums[1:] {
			if n.fn == "MIN" && v < best || n.fn == "MAX" && v > best {
				best = v
			}
		}
		return finiteOutcome(best)
	}
	return evalOutcome{}
}

// collectArg aporta los números de un argumento. Devuelve ok=false
// si algo no es evaluable (sin <v>) o errCode si hay error Excel.
func (ev *evaluator) collectArg(fn string, arg *node, nums *[]float64) evalOutcome {
	switch arg.kind {
	case nodeNumber, nodeBool:
		*nums = append(*nums, arg.num)
	case nodeText:
		// Literal de texto directo: SUM("5")=5, SUM("x")=#VALUE!,
		// COUNT("x")=0 (Excel no lo cuenta ni explota).
		if v, ok := parseTextNumber(arg.text); ok {
			*nums = append(*nums, v)
		} else if fn != "COUNT" {
			return evalOutcome{errCode: "#VALUE!", ok: true}
		}
	case nodeNeg:
		inner := ev.evalNode(arg.child)
		if !inner.ok || inner.errCode != "" {
			return inner
		}
		*nums = append(*nums, -inner.value)
	case nodeCall:
		inner := ev.evalCall(arg)
		if !inner.ok || inner.errCode != "" {
			return inner
		}
		*nums = append(*nums, inner.value)
	case nodeRef:
		if arg.refErr != "" {
			return evalOutcome{errCode: arg.refErr, ok: true}
		}
		return ev.collectCell(arg.sheet, arg.row, arg.col, nums)
	case nodeRange:
		if arg.refErr != "" {
			return evalOutcome{errCode: arg.refErr, ok: true}
		}
		for sheet := arg.sheet; sheet <= arg.sheetTo; sheet++ {
			if out := ev.collectRange(sheet, arg, nums); !out.ok || out.errCode != "" {
				return out
			}
		}
	}
	return evalOutcome{ok: true}
}

// collectCell aporta una celda referenciada: número sí; texto y
// vacío se ignoran; error se propaga; fórmula no evaluable deja
// todo sin caché.
func (ev *evaluator) collectCell(sheet, row, col int, nums *[]float64) evalOutcome {
	kind, value, errCode := ev.cellValue(sheet, row, col)
	switch kind {
	case cellNumber:
		*nums = append(*nums, value)
	case cellError:
		return evalOutcome{errCode: errCode, ok: true}
	case cellUnknown:
		return evalOutcome{}
	}
	return evalOutcome{ok: true}
}

// collectRange recorre solo la intersección con los datos escritos:
// un rango A1:XFD1048576 no itera la grilla entera porque las
// celdas no escritas están vacías y se ignoran igual.
func (ev *evaluator) collectRange(sheet int, n *node, nums *[]float64) evalOutcome {
	if sheet < 0 || sheet >= len(ev.sheets) {
		return evalOutcome{errCode: "#REF!", ok: true}
	}
	rows := ev.sheets[sheet].Rows
	rowFrom, rowTo := n.row, n.rowTo
	if rowFrom < 0 {
		rowFrom = 0
	}
	if rowTo < 0 || rowTo >= len(rows) {
		rowTo = len(rows) - 1
	}
	for r := rowFrom; r <= rowTo; r++ {
		colFrom, colTo := n.col, n.colTo
		if colFrom < 0 {
			colFrom = 0
		}
		if colTo < 0 || colTo >= len(rows[r]) {
			colTo = len(rows[r]) - 1
		}
		for c := colFrom; c <= colTo; c++ {
			if out := ev.collectCell(sheet, r, c, nums); !out.ok || out.errCode != "" {
				return out
			}
		}
	}
	return evalOutcome{ok: true}
}

// cachedValueXML formatea el <v> de un resultado: enteros sin
// decimales ni notación científica en el rango usual.
func cachedValueXML(v float64) string {
	if v == math.Trunc(v) && math.Abs(v) < 1e15 {
		return strconv.FormatFloat(v, 'f', 0, 64)
	}
	return strconv.FormatFloat(v, 'g', -1, 64)
}
