// Package toon implementa TOON (Token-Oriented Object Notation,
// especificación v4.4, github.com/toon-format/toon, MIT) en Go
// con solo la biblioteca estándar, como capa de prompt de Chase:
// los datos uniformes y tabulares que se pasan al modelo se
// codifican en TOON solo cuando miden menos que el JSON compacto
// equivalente. JSON sigue siendo el formato de APIs,
// almacenamiento y contratos; TOON nunca lo reemplaza ahí.
//
// Formas soportadas: objetos con indentación, arrays primitivos
// inline (tags[3]: a,b,c), arrays tabulares uniformes
// (items[2]{id,qty}: con una fila por elemento), grupos anidados
// uniformes en el encabezado (items[2]{id,customer{name,country}}),
// objetos tabulares con clave (users[2:]{age,city}: con filas
// «alice: 30,Berlin»), listas con guion para lo no uniforme,
// arrays raíz y primitivos raíz. El citado es solo cuando hace
// falta: cadenas que parecen número/booleano/null, vacías, con
// espacios en los bordes, con coma/dos puntos/corchetes/llaves/
// comillas/barra invertida/controles, o que empiezan por «-» o
// «#». La ida y vuelta JSON -> TOON -> JSON no pierde datos ni
// orden de claves.
package toon

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Valor es un valor del modelo de datos de JSON/TOON: nil, bool,
// Numero, string, Objeto o Arreglo.
type Valor interface{}

// Numero conserva el token numérico exacto (sin pasar por
// float64), para que enteros grandes no pierdan precisión.
type Numero string

// Campo es un par clave-valor ordenado de un Objeto.
type Campo struct {
	Clave string
	Valor Valor
}

// Objeto es un objeto con orden de claves preservado.
type Objeto []Campo

// Arreglo es una lista ordenada de valores.
type Arreglo []Valor

func esPrimitivo(v Valor) bool {
	switch v.(type) {
	case nil, bool, Numero, string:
		return true
	}
	return false
}

// DesdeJSON parsea JSON preservando orden de claves y tokens
// numéricos exactos.
func DesdeJSON(data []byte) (Valor, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	v, err := leerJSON(dec)
	if err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, fmt.Errorf("toon: JSON con datos tras el valor raíz")
	}
	return v, nil
}

func leerJSON(dec *json.Decoder) (Valor, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			obj := Objeto{}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				clave, _ := kt.(string)
				val, err := leerJSON(dec)
				if err != nil {
					return nil, err
				}
				obj = append(obj, Campo{clave, val})
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return obj, nil
		case '[':
			arr := Arreglo{}
			for dec.More() {
				val, err := leerJSON(dec)
				if err != nil {
					return nil, err
				}
				arr = append(arr, val)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return arr, nil
		}
		return nil, fmt.Errorf("toon: delimitador JSON inesperado %q", string(t))
	case json.Number:
		return Numero(t.String()), nil
	case string, bool, nil:
		return t, nil
	case float64:
		return Numero(formatoFloat(t)), nil
	}
	return nil, fmt.Errorf("toon: token JSON inesperado %T", tok)
}

// AJSON serializa el valor como JSON compacto, con el orden de
// claves y los tokens numéricos intactos.
func AJSON(v Valor) ([]byte, error) {
	var b bytes.Buffer
	if err := escribirJSON(&b, v); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func escribirJSON(b *bytes.Buffer, v Valor) error {
	switch t := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if t {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case Numero:
		if !esNumeroValido(string(t)) {
			return fmt.Errorf("toon: número inválido %q", string(t))
		}
		b.WriteString(string(t))
	case string:
		s, _ := json.Marshal(t)
		b.Write(s)
	case Objeto:
		b.WriteByte('{')
		for i, c := range t {
			if i > 0 {
				b.WriteByte(',')
			}
			s, _ := json.Marshal(c.Clave)
			b.Write(s)
			b.WriteByte(':')
			if err := escribirJSON(b, c.Valor); err != nil {
				return err
			}
		}
		b.WriteByte('}')
	case Arreglo:
		b.WriteByte('[')
		for i, e := range t {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := escribirJSON(b, e); err != nil {
				return err
			}
		}
		b.WriteByte(']')
	default:
		return fmt.Errorf("toon: tipo no soportado %T", v)
	}
	return nil
}

// DesdeGo convierte valores Go ordinarios (map[string]any con
// claves ordenadas, []any, []map[string]any, string, bool, nil,
// enteros y flotantes) al modelo ordenado. NaN e infinitos se
// codifican como null, como manda la especificación.
func DesdeGo(v any) (Valor, error) {
	switch t := v.(type) {
	case nil, bool, string, Numero, Objeto, Arreglo:
		return t, nil
	case json.Number:
		return Numero(t.String()), nil
	case int:
		return Numero(strconv.Itoa(t)), nil
	case int64:
		return Numero(strconv.FormatInt(t, 10)), nil
	case uint64:
		return Numero(strconv.FormatUint(t, 10)), nil
	case float64:
		if math.IsNaN(t) || math.IsInf(t, 0) {
			return nil, nil
		}
		return Numero(formatoFloat(t)), nil
	case float32:
		f := float64(t)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return nil, nil
		}
		return Numero(formatoFloat(f)), nil
	case map[string]any:
		claves := make([]string, 0, len(t))
		for k := range t {
			claves = append(claves, k)
		}
		sort.Strings(claves)
		obj := make(Objeto, 0, len(t))
		for _, k := range claves {
			val, err := DesdeGo(t[k])
			if err != nil {
				return nil, err
			}
			obj = append(obj, Campo{k, val})
		}
		return obj, nil
	case []any:
		arr := make(Arreglo, 0, len(t))
		for _, e := range t {
			val, err := DesdeGo(e)
			if err != nil {
				return nil, err
			}
			arr = append(arr, val)
		}
		return arr, nil
	case []map[string]any:
		arr := make(Arreglo, 0, len(t))
		for _, e := range t {
			val, err := DesdeGo(e)
			if err != nil {
				return nil, err
			}
			arr = append(arr, val)
		}
		return arr, nil
	case []string:
		arr := make(Arreglo, 0, len(t))
		for _, e := range t {
			arr = append(arr, e)
		}
		return arr, nil
	}
	return nil, fmt.Errorf("toon: tipo Go no soportado %T", v)
}

// formatoFloat: decimal plano en [1e-6, 1e21) y cero; fuera de
// ese rango, forma exponencial permitida por la especificación.
func formatoFloat(f float64) string {
	if f == 0 {
		return "0"
	}
	abs := math.Abs(f)
	if abs >= 1e-6 && abs < 1e21 {
		s := strconv.FormatFloat(f, 'f', -1, 64)
		return s
	}
	s := strconv.FormatFloat(f, 'e', -1, 64)
	return s
}

// esNumeroValido acepta la gramática numérica de JSON más las
// formas que la especificación cita como «parecen número»
// (+1, 05, 1e-6): solo se usa para decidir citado y para
// reconocer primitivos al decodificar.
func pareceNumero(s string) bool {
	if s == "" {
		return false
	}
	i := 0
	if s[i] == '+' || s[i] == '-' {
		i++
		if i == len(s) {
			return false
		}
	}
	digitos := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		digitos++
	}
	if digitos == 0 {
		return false
	}
	if i < len(s) && s[i] == '.' {
		i++
		frac := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			frac++
		}
		if frac == 0 {
			return false
		}
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		exp := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			exp++
		}
		if exp == 0 {
			return false
		}
	}
	return i == len(s)
}

func esNumeroValido(s string) bool {
	// Gramática JSON estricta para escribir JSON.
	if s == "" {
		return false
	}
	i := 0
	if s[i] == '-' {
		i++
		if i == len(s) {
			return false
		}
	}
	if s[i] == '0' {
		i++
	} else if s[i] >= '1' && s[i] <= '9' {
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
	} else {
		return false
	}
	if i < len(s) && s[i] == '.' {
		i++
		if i == len(s) || s[i] < '0' || s[i] > '9' {
			return false
		}
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		if i == len(s) || s[i] < '0' || s[i] > '9' {
			return false
		}
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
	}
	return i == len(s)
}

// necesitaCita decide el citado de una cadena según la
// especificación: solo cuando sin citar sería ambigua.
func necesitaCita(s string) bool {
	if s == "" {
		return true
	}
	if s != strings.TrimSpace(s) {
		return true
	}
	if s == "true" || s == "false" || s == "null" {
		return true
	}
	if pareceNumero(s) {
		return true
	}
	if strings.HasPrefix(s, "-") || strings.HasPrefix(s, "#") {
		return true
	}
	if strings.HasPrefix(s, "\ufeff") {
		return true
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return true
		}
		switch r {
		case ':', ',', '"', '\\', '[', ']', '{', '}':
			return true
		}
	}
	return false
}

func citar(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func textoPrimitivo(v Valor) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case bool:
		if t {
			return "true"
		}
		return "false"
	case Numero:
		return string(t)
	case string:
		if necesitaCita(t) {
			return citar(t)
		}
		return t
	}
	return ""
}

// claveDesnuda: las claves sin citar siguen ^[A-Za-z_][\w.]*$.
func claveDesnuda(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		switch {
		case r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '_':
		case i > 0 && (r >= '0' && r <= '9' || r == '.'):
		default:
			return false
		}
	}
	return true
}

func textoClave(s string) string {
	if claveDesnuda(s) {
		return s
	}
	return citar(s)
}

// columna es un nodo del encabezado tabular: hoja primitiva o
// grupo anidado uniforme.
type columna struct {
	clave string
	hijos []columna // nil = hoja
}

func (c columna) encabezado() string {
	if c.hijos == nil {
		return textoClave(c.clave)
	}
	partes := make([]string, len(c.hijos))
	for i, h := range c.hijos {
		partes[i] = h.encabezado()
	}
	return textoClave(c.clave) + "{" + strings.Join(partes, ",") + "}"
}

func (c columna) celdas(obj Objeto, out []string) []string {
	var val Valor
	for _, campo := range obj {
		if campo.Clave == c.clave {
			val = campo.Valor
			break
		}
	}
	if c.hijos == nil {
		return append(out, textoPrimitivo(val))
	}
	sub, _ := val.(Objeto)
	for _, h := range c.hijos {
		out = h.celdas(sub, out)
	}
	return out
}

// formaUniforme devuelve las columnas si todos los objetos
// comparten las mismas claves en el mismo orden y cada valor es
// primitivo o un sub-objeto uniforme recursivo. Exige al menos
// una hoja por objeto para que la fila no sea vacía.
func formaUniforme(objs []Objeto) ([]columna, bool) {
	if len(objs) == 0 {
		return nil, false
	}
	primero := objs[0]
	if len(primero) == 0 {
		return nil, false
	}
	cols := make([]columna, 0, len(primero))
	for ci, campo := range primero {
		if esPrimitivo(campo.Valor) {
			for _, o := range objs[1:] {
				if len(o) != len(primero) || o[ci].Clave != campo.Clave || !esPrimitivo(o[ci].Valor) {
					return nil, false
				}
			}
			cols = append(cols, columna{clave: campo.Clave})
			continue
		}
		sub, ok := campo.Valor.(Objeto)
		if !ok {
			return nil, false
		}
		subs := []Objeto{sub}
		for _, o := range objs[1:] {
			if len(o) != len(primero) || o[ci].Clave != campo.Clave {
				return nil, false
			}
			s, ok := o[ci].Valor.(Objeto)
			if !ok {
				return nil, false
			}
			subs = append(subs, s)
		}
		hijos, ok := formaUniforme(subs)
		if !ok {
			return nil, false
		}
		cols = append(cols, columna{clave: campo.Clave, hijos: hijos})
	}
	return cols, true
}

func encabezadoColumnas(cols []columna) string {
	partes := make([]string, len(cols))
	for i, c := range cols {
		partes[i] = c.encabezado()
	}
	return "{" + strings.Join(partes, ",") + "}"
}

func filaCeldas(cols []columna, obj Objeto) string {
	var celdas []string
	for _, c := range cols {
		celdas = c.celdas(obj, celdas)
	}
	return strings.Join(celdas, ",")
}

// tabularDe decide si un arreglo es tabular uniforme.
func tabularDe(arr Arreglo) ([]columna, []Objeto, bool) {
	if len(arr) == 0 {
		return nil, nil, false
	}
	objs := make([]Objeto, len(arr))
	for i, e := range arr {
		o, ok := e.(Objeto)
		if !ok {
			return nil, nil, false
		}
		objs[i] = o
	}
	cols, ok := formaUniforme(objs)
	return cols, objs, ok
}

// conClaveDe decide si un objeto es tabular con clave: dos o más
// entradas cuyos valores son objetos uniformes.
func conClaveDe(obj Objeto) ([]columna, bool) {
	if len(obj) < 2 {
		return nil, false
	}
	objs := make([]Objeto, len(obj))
	for i, c := range obj {
		o, ok := c.Valor.(Objeto)
		if !ok {
			return nil, false
		}
		objs[i] = o
	}
	return formaUniforme(objs)
}

type escritor struct {
	lineas []string
}

func (e *escritor) linea(nivel int, texto string) {
	e.lineas = append(e.lineas, strings.Repeat("  ", nivel)+texto)
}

// Codificar serializa el valor en TOON (sin salto final).
func Codificar(v Valor) (string, error) {
	e := &escritor{}
	if err := e.raiz(v); err != nil {
		return "", err
	}
	return strings.Join(e.lineas, "\n"), nil
}

// CodificarJSON convierte JSON (bytes) a TOON preservando orden.
func CodificarJSON(data []byte) (string, error) {
	v, err := DesdeJSON(data)
	if err != nil {
		return "", err
	}
	return Codificar(v)
}

func (e *escritor) raiz(v Valor) error {
	switch t := v.(type) {
	case Objeto:
		if len(t) == 0 {
			return nil // objeto raíz vacío: salida vacía
		}
		if cols, ok := conClaveDe(t); ok {
			e.linea(0, fmt.Sprintf("[%d:]%s:", len(t), encabezadoColumnas(cols)))
			for _, c := range t {
				e.linea(1, textoClave(c.Clave)+": "+filaCeldas(cols, c.Valor.(Objeto)))
			}
			return nil
		}
		return e.campos(t, 0)
	case Arreglo:
		return e.arregloSinClave(t, 0)
	default:
		if !esPrimitivo(v) {
			return fmt.Errorf("toon: tipo no soportado %T", v)
		}
		e.linea(0, textoPrimitivo(v))
		return nil
	}
}

func (e *escritor) campos(obj Objeto, nivel int) error {
	for _, c := range obj {
		if err := e.campo(c.Clave, c.Valor, nivel); err != nil {
			return err
		}
	}
	return nil
}

// campo escribe un par clave-valor cuyo encabezado va en nivel;
// los hijos van en nivel+1.
func (e *escritor) campo(clave string, v Valor, nivel int) error {
	return e.campoConPrefijo("", clave, v, nivel)
}

// campoConPrefijo permite la forma canónica de lista donde el
// primer campo va en la línea del guion («- users[2]{id,name}:»
// con filas dos niveles más profundas que el guion): el nivel
// recibido es el del guion y los hijos van en nivel+2; sin
// prefijo, los hijos van en nivel+1.
func (e *escritor) campoConPrefijo(prefijo, clave string, v Valor, nivel int) error {
	hijos := nivel + 1
	if prefijo != "" {
		hijos = nivel + 2
	}
	k := textoClave(clave)
	switch t := v.(type) {
	case Objeto:
		if len(t) == 0 {
			e.linea(nivel, prefijo+k+":")
			return nil
		}
		if cols, ok := conClaveDe(t); ok {
			e.linea(nivel, fmt.Sprintf("%s%s[%d:]%s:", prefijo, k, len(t), encabezadoColumnas(cols)))
			for _, c := range t {
				e.linea(hijos, textoClave(c.Clave)+": "+filaCeldas(cols, c.Valor.(Objeto)))
			}
			return nil
		}
		e.linea(nivel, prefijo+k+":")
		return e.campos(t, hijos)
	case Arreglo:
		return e.arregloConClave(prefijo, k, t, nivel, hijos)
	default:
		if !esPrimitivo(v) {
			return fmt.Errorf("toon: tipo no soportado %T", v)
		}
		e.linea(nivel, prefijo+k+": "+textoPrimitivo(v))
		return nil
	}
}

func (e *escritor) arregloConClave(prefijo, k string, arr Arreglo, nivel, hijos int) error {
	if len(arr) == 0 {
		e.linea(nivel, prefijo+k+": []")
		return nil
	}
	if todosPrimitivos(arr) {
		e.linea(nivel, fmt.Sprintf("%s%s[%d]: %s", prefijo, k, len(arr), inlinePrimitivos(arr)))
		return nil
	}
	if cols, objs, ok := tabularDe(arr); ok {
		e.linea(nivel, fmt.Sprintf("%s%s[%d]%s:", prefijo, k, len(arr), encabezadoColumnas(cols)))
		for _, o := range objs {
			e.linea(hijos, filaCeldas(cols, o))
		}
		return nil
	}
	e.linea(nivel, fmt.Sprintf("%s%s[%d]:", prefijo, k, len(arr)))
	return e.lista(arr, hijos)
}

func (e *escritor) arregloSinClave(arr Arreglo, nivel int) error {
	if len(arr) == 0 {
		e.linea(nivel, "[0]:")
		return nil
	}
	if todosPrimitivos(arr) {
		e.linea(nivel, fmt.Sprintf("[%d]: %s", len(arr), inlinePrimitivos(arr)))
		return nil
	}
	if cols, objs, ok := tabularDe(arr); ok {
		e.linea(nivel, fmt.Sprintf("[%d]%s:", len(arr), encabezadoColumnas(cols)))
		for _, o := range objs {
			e.linea(nivel+1, filaCeldas(cols, o))
		}
		return nil
	}
	e.linea(nivel, fmt.Sprintf("[%d]:", len(arr)))
	return e.lista(arr, nivel+1)
}

func todosPrimitivos(arr Arreglo) bool {
	for _, e := range arr {
		if !esPrimitivo(e) {
			return false
		}
	}
	return len(arr) > 0
}

func inlinePrimitivos(arr Arreglo) string {
	partes := make([]string, len(arr))
	for i, e := range arr {
		partes[i] = textoPrimitivo(e)
	}
	return strings.Join(partes, ",")
}

func (e *escritor) lista(arr Arreglo, nivel int) error {
	for _, elem := range arr {
		if err := e.itemLista(elem, nivel); err != nil {
			return err
		}
	}
	return nil
}

func (e *escritor) itemLista(v Valor, nivel int) error {
	switch t := v.(type) {
	case Objeto:
		if len(t) == 0 {
			e.linea(nivel, "-")
			return nil
		}
		// Primer campo en la línea del guion; el resto un nivel
		// más profundo que el guion.
		if err := e.campoConPrefijo("- ", t[0].Clave, t[0].Valor, nivel); err != nil {
			return err
		}
		for _, c := range t[1:] {
			if err := e.campo(c.Clave, c.Valor, nivel+1); err != nil {
				return err
			}
		}
		return nil
	case Arreglo:
		if len(t) == 0 {
			e.linea(nivel, "- []")
			return nil
		}
		if todosPrimitivos(t) {
			e.linea(nivel, fmt.Sprintf("- [%d]: %s", len(t), inlinePrimitivos(t)))
			return nil
		}
		if cols, objs, ok := tabularDe(t); ok {
			e.linea(nivel, fmt.Sprintf("- [%d]%s:", len(t), encabezadoColumnas(cols)))
			for _, o := range objs {
				e.linea(nivel+1, filaCeldas(cols, o))
			}
			return nil
		}
		e.linea(nivel, fmt.Sprintf("- [%d]:", len(t)))
		return e.lista(t, nivel+1)
	default:
		if !esPrimitivo(v) {
			return fmt.Errorf("toon: tipo no soportado %T", v)
		}
		e.linea(nivel, "- "+textoPrimitivo(v))
		return nil
	}
}

// Medicion compara TOON contra JSON compacto con cifras medidas
// en bytes (y estimación de tokens bytes/4 declarada como tal).
type Medicion struct {
	BytesJSON   int     `json:"bytes_json"`
	BytesTOON   int     `json:"bytes_toon"`
	AhorroBytes int     `json:"ahorro_bytes"`
	AhorroPct   float64 `json:"ahorro_pct"`
	TokensJSON  int     `json:"tokens_est_json"`
	TokensTOON  int     `json:"tokens_est_toon"`
	TOON        string  `json:"toon,omitempty"`
}

// Medir codifica y mide; no afirma ningún benchmark ajeno.
func Medir(v Valor) (Medicion, error) {
	js, err := AJSON(v)
	if err != nil {
		return Medicion{}, err
	}
	tn, err := Codificar(v)
	if err != nil {
		return Medicion{}, err
	}
	m := Medicion{
		BytesJSON:  len(js),
		BytesTOON:  len(tn),
		TokensJSON: (len(js) + 3) / 4,
		TokensTOON: (len(tn) + 3) / 4,
		TOON:       tn,
	}
	m.AhorroBytes = m.BytesJSON - m.BytesTOON
	if m.BytesJSON > 0 {
		m.AhorroPct = float64(m.AhorroBytes) * 100 / float64(m.BytesJSON)
	}
	return m, nil
}

// ParaPrompt devuelve la representación que va al modelo: TOON
// solo si mide menos que el JSON compacto; si no, JSON. El
// segundo valor dice si se usó TOON.
func ParaPrompt(v Valor) (string, bool, error) {
	m, err := Medir(v)
	if err != nil {
		return "", false, err
	}
	if m.BytesTOON < m.BytesJSON {
		return m.TOON, true, nil
	}
	js, err := AJSON(v)
	if err != nil {
		return "", false, err
	}
	return string(js), false, nil
}

// Decodificar parsea TOON al modelo ordenado, en modo estricto:
// longitudes de array y anchos de fila deben coincidir con el
// encabezado. Los comentarios de línea completa («# …») se
// retiran antes de decodificar, como manda la especificación.
func Decodificar(texto string) (Valor, error) {
	texto = strings.TrimPrefix(texto, "\ufeff")
	var lineas []lineaTOON
	for _, cruda := range strings.Split(strings.ReplaceAll(texto, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(cruda) == "" {
			continue
		}
		trim := strings.TrimLeft(cruda, " ")
		if strings.HasPrefix(trim, "#") {
			continue
		}
		espacios := len(cruda) - len(trim)
		if espacios%2 != 0 {
			return nil, fmt.Errorf("toon: indentación impar en %q", cruda)
		}
		if strings.HasPrefix(cruda, "\t") {
			return nil, fmt.Errorf("toon: tabulador de indentación no permitido")
		}
		lineas = append(lineas, lineaTOON{nivel: espacios / 2, texto: strings.TrimRight(trim, " \t")})
	}
	if len(lineas) == 0 {
		return Objeto{}, nil
	}
	p := &parser{lineas: lineas}
	v, err := p.bloque(0)
	if err != nil {
		return nil, err
	}
	if p.pos != len(p.lineas) {
		return nil, fmt.Errorf("toon: líneas sobrantes desde %q", p.lineas[p.pos].texto)
	}
	return v, nil
}

// DecodificarAJSON convierte TOON a JSON compacto.
func DecodificarAJSON(texto string) ([]byte, error) {
	v, err := Decodificar(texto)
	if err != nil {
		return nil, err
	}
	return AJSON(v)
}

type lineaTOON struct {
	nivel int
	texto string
}

type parser struct {
	lineas []lineaTOON
	pos    int
}

func (p *parser) actual() (lineaTOON, bool) {
	if p.pos >= len(p.lineas) {
		return lineaTOON{}, false
	}
	return p.lineas[p.pos], true
}

// bloque parsea un valor en el nivel dado.
func (p *parser) bloque(nivel int) (Valor, error) {
	l, ok := p.actual()
	if !ok || l.nivel != nivel {
		return nil, fmt.Errorf("toon: se esperaba un valor en el nivel %d", nivel)
	}
	if strings.HasPrefix(l.texto, "[") {
		return p.arregloSinClave(nivel)
	}
	if _, _, esCampo := partirCampo(l.texto); esCampo {
		return p.objeto(nivel)
	}
	// Primitivo raíz: exactamente una línea.
	p.pos++
	return parsePrimitivo(l.texto)
}

func (p *parser) objeto(nivel int) (Valor, error) {
	obj := Objeto{}
	for {
		l, ok := p.actual()
		if !ok || l.nivel != nivel {
			break
		}
		clave, resto, esCampo := partirCampo(l.texto)
		if !esCampo {
			break
		}
		p.pos++
		val, err := p.valorCampo(resto, nivel+1)
		if err != nil {
			return nil, err
		}
		obj = append(obj, Campo{clave, val})
	}
	if len(obj) == 0 {
		return nil, fmt.Errorf("toon: objeto vacío inesperado en el nivel %d", nivel)
	}
	return obj, nil
}

// valorCampo interpreta lo que sigue a la clave: «: valor»,
// «[N]: …», «[N]{campos}:», «[N:]{campos}:» o «:» solo (objeto
// anidado en hijos, u objeto vacío si no hay hijos).
func (p *parser) valorCampo(resto string, hijos int) (Valor, error) {
	if strings.HasPrefix(resto, "[") {
		cab, err := parseCabecera(resto)
		if err != nil {
			return nil, err
		}
		return p.valorCabecera(cab, hijos)
	}
	if !strings.HasPrefix(resto, ":") {
		return nil, fmt.Errorf("toon: campo mal formado %q", resto)
	}
	tras := strings.TrimPrefix(resto, ":")
	if tras == "" {
		if l, ok := p.actual(); ok && l.nivel == hijos {
			return p.bloque(hijos)
		}
		return Objeto{}, nil
	}
	if !strings.HasPrefix(tras, " ") {
		return nil, fmt.Errorf("toon: falta espacio tras «:» en %q", resto)
	}
	valor := strings.TrimSpace(tras)
	if valor == "[]" {
		return Arreglo{}, nil
	}
	if valor == "{}" {
		return Objeto{}, nil
	}
	return parsePrimitivo(valor)
}

type cabecera struct {
	n        int
	conClave bool
	delim    byte
	cols     []columna // nil si no tabular
	tras     string    // tras «:» final (inline)
}

func parseCabecera(s string) (cabecera, error) {
	var cab cabecera
	cab.delim = ','
	if !strings.HasPrefix(s, "[") {
		return cab, fmt.Errorf("toon: cabecera sin «[»: %q", s)
	}
	cierre := strings.Index(s, "]")
	if cierre < 0 {
		return cab, fmt.Errorf("toon: cabecera sin «]»: %q", s)
	}
	dentro := s[1:cierre]
	if strings.HasSuffix(dentro, ":") {
		cab.conClave = true
		dentro = strings.TrimSuffix(dentro, ":")
	}
	if len(dentro) > 0 {
		ultimo := dentro[len(dentro)-1]
		if ultimo == '|' || ultimo == '\t' {
			cab.delim = ultimo
			dentro = dentro[:len(dentro)-1]
		}
	}
	n, err := strconv.Atoi(dentro)
	if err != nil || n < 0 {
		return cab, fmt.Errorf("toon: longitud de array inválida en %q", s)
	}
	cab.n = n
	resto := s[cierre+1:]
	if strings.HasPrefix(resto, "{") {
		fin, err := cierreLlave(resto)
		if err != nil {
			return cab, err
		}
		cols, err := parseColumnas(resto[1:fin], cab.delim)
		if err != nil {
			return cab, err
		}
		cab.cols = cols
		resto = resto[fin+1:]
	}
	if !strings.HasPrefix(resto, ":") {
		return cab, fmt.Errorf("toon: cabecera sin «:» final: %q", s)
	}
	cab.tras = strings.TrimSpace(resto[1:])
	return cab, nil
}

func cierreLlave(s string) (int, error) {
	prof := 0
	enCita := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if enCita {
			if c == '\\' {
				i++
			} else if c == '"' {
				enCita = false
			}
			continue
		}
		switch c {
		case '"':
			enCita = true
		case '{':
			prof++
		case '}':
			prof--
			if prof == 0 {
				return i, nil
			}
		}
	}
	return 0, fmt.Errorf("toon: llave sin cerrar en %q", s)
}

func parseColumnas(s string, delim byte) ([]columna, error) {
	var cols []columna
	i := 0
	for i < len(s) {
		clave, avance, err := leerClave(s[i:])
		if err != nil {
			return nil, err
		}
		i += avance
		col := columna{clave: clave}
		if i < len(s) && s[i] == '{' {
			fin, err := cierreLlave(s[i:])
			if err != nil {
				return nil, err
			}
			hijos, err := parseColumnas(s[i+1:i+fin], delim)
			if err != nil {
				return nil, err
			}
			col.hijos = hijos
			i += fin + 1
		}
		cols = append(cols, col)
		if i < len(s) {
			if s[i] != delim {
				return nil, fmt.Errorf("toon: se esperaba el delimitador en el encabezado %q", s)
			}
			i++
		}
	}
	if len(cols) == 0 {
		return nil, fmt.Errorf("toon: encabezado tabular sin campos")
	}
	return cols, nil
}

// leerClave lee una clave desnuda o citada al inicio de s y
// devuelve cuántos bytes consumió.
func leerClave(s string) (string, int, error) {
	if strings.HasPrefix(s, "\"") {
		val, avance, err := leerCitado(s)
		return val, avance, err
	}
	i := 0
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == ':' || r == '[' || r == '{' || r == '}' || r == ',' || r == '|' || r == '\t' || r == ' ' {
			break
		}
		i += size
	}
	if i == 0 {
		return "", 0, fmt.Errorf("toon: clave vacía en %q", s)
	}
	return s[:i], i, nil
}

func leerCitado(s string) (string, int, error) {
	var b strings.Builder
	i := 1
	for i < len(s) {
		c := s[i]
		if c == '"' {
			return b.String(), i + 1, nil
		}
		if c == '\\' {
			if i+1 >= len(s) {
				return "", 0, fmt.Errorf("toon: escape incompleto")
			}
			switch s[i+1] {
			case '\\':
				b.WriteByte('\\')
				i += 2
			case '"':
				b.WriteByte('"')
				i += 2
			case 'n':
				b.WriteByte('\n')
				i += 2
			case 'r':
				b.WriteByte('\r')
				i += 2
			case 't':
				b.WriteByte('\t')
				i += 2
			case 'u':
				if i+5 >= len(s) {
					return "", 0, fmt.Errorf("toon: escape \\u incompleto")
				}
				n, err := strconv.ParseUint(s[i+2:i+6], 16, 32)
				if err != nil {
					return "", 0, fmt.Errorf("toon: escape \\u inválido")
				}
				if n >= 0xd800 && n <= 0xdfff {
					return "", 0, fmt.Errorf("toon: escape \\u con sustituto solitario rechazado")
				}
				b.WriteRune(rune(n))
				i += 6
			default:
				return "", 0, fmt.Errorf("toon: escape inválido \\%c", s[i+1])
			}
			continue
		}
		b.WriteByte(c)
		i++
	}
	return "", 0, fmt.Errorf("toon: cadena citada sin cerrar")
}

// partirCampo separa «clave» del resto («: …» o «[N]…») si la
// línea es un campo de objeto.
func partirCampo(s string) (clave, resto string, ok bool) {
	clave, avance, err := leerClave(s)
	if err != nil || avance >= len(s) {
		return "", "", false
	}
	resto = s[avance:]
	if strings.HasPrefix(resto, ":") || strings.HasPrefix(resto, "[") {
		return clave, resto, true
	}
	return "", "", false
}

func (p *parser) arregloSinClave(nivel int) (Valor, error) {
	l, _ := p.actual()
	cab, err := parseCabecera(l.texto)
	if err != nil {
		return nil, err
	}
	p.pos++
	return p.valorCabecera(cab, nivel+1)
}

func (p *parser) valorCabecera(cab cabecera, hijos int) (Valor, error) {
	if cab.conClave {
		if cab.cols == nil {
			return nil, fmt.Errorf("toon: objeto con clave sin campos tabulares")
		}
		obj := Objeto{}
		for i := 0; i < cab.n; i++ {
			l, ok := p.actual()
			if !ok || l.nivel != hijos {
				return nil, fmt.Errorf("toon: faltan filas con clave (esperaba %d)", cab.n)
			}
			clave, resto, esCampo := partirCampo(l.texto)
			if !esCampo || !strings.HasPrefix(resto, ": ") {
				return nil, fmt.Errorf("toon: fila con clave mal formada %q", l.texto)
			}
			p.pos++
			val, err := objetoDesdeCeldas(cab.cols, partirCeldas(strings.TrimSpace(resto[2:]), cab.delim))
			if err != nil {
				return nil, err
			}
			obj = append(obj, Campo{clave, val})
		}
		return obj, nil
	}
	if cab.cols != nil {
		arr := Arreglo{}
		for i := 0; i < cab.n; i++ {
			l, ok := p.actual()
			if !ok || l.nivel != hijos {
				return nil, fmt.Errorf("toon: faltan filas tabulares (esperaba %d)", cab.n)
			}
			p.pos++
			val, err := objetoDesdeCeldas(cab.cols, partirCeldas(l.texto, cab.delim))
			if err != nil {
				return nil, err
			}
			arr = append(arr, val)
		}
		return arr, nil
	}
	if cab.tras != "" {
		celdas := partirCeldas(cab.tras, cab.delim)
		if len(celdas) != cab.n {
			return nil, fmt.Errorf("toon: array inline declara %d y trae %d", cab.n, len(celdas))
		}
		arr := make(Arreglo, 0, cab.n)
		for _, c := range celdas {
			v, err := parsePrimitivo(c)
			if err != nil {
				return nil, err
			}
			arr = append(arr, v)
		}
		return arr, nil
	}
	if cab.n == 0 {
		return Arreglo{}, nil
	}
	arr := Arreglo{}
	for i := 0; i < cab.n; i++ {
		l, ok := p.actual()
		if !ok || l.nivel != hijos || !(l.texto == "-" || strings.HasPrefix(l.texto, "- ")) {
			return nil, fmt.Errorf("toon: faltan ítems de lista (esperaba %d)", cab.n)
		}
		v, err := p.itemLista(hijos)
		if err != nil {
			return nil, err
		}
		arr = append(arr, v)
	}
	return arr, nil
}

func (p *parser) itemLista(nivel int) (Valor, error) {
	l, _ := p.actual()
	p.pos++
	contenido := strings.TrimSpace(strings.TrimPrefix(l.texto, "-"))
	if contenido == "" {
		return Objeto{}, nil
	}
	if contenido == "[]" {
		return Arreglo{}, nil
	}
	if contenido == "{}" {
		return Objeto{}, nil
	}
	if strings.HasPrefix(contenido, "[") {
		cab, err := parseCabecera(contenido)
		if err != nil {
			return nil, err
		}
		return p.valorCabecera(cab, nivel+1)
	}
	if clave, resto, esCampo := partirCampo(contenido); esCampo {
		// Objeto en lista: primer campo en la línea del guion,
		// sus hijos dos niveles bajo el guion, el resto de
		// campos un nivel bajo el guion.
		obj := Objeto{}
		val, err := p.valorCampo(resto, nivel+2)
		if err != nil {
			return nil, err
		}
		obj = append(obj, Campo{clave, val})
		for {
			sig, ok := p.actual()
			if !ok || sig.nivel != nivel+1 {
				break
			}
			c2, r2, es2 := partirCampo(sig.texto)
			if !es2 {
				break
			}
			p.pos++
			v2, err := p.valorCampo(r2, nivel+2)
			if err != nil {
				return nil, err
			}
			obj = append(obj, Campo{c2, v2})
		}
		return obj, nil
	}
	return parsePrimitivo(contenido)
}

func objetoDesdeCeldas(cols []columna, celdas []string) (Valor, error) {
	pos := 0
	var construir func(cols []columna) (Objeto, error)
	construir = func(cols []columna) (Objeto, error) {
		obj := Objeto{}
		for _, c := range cols {
			if c.hijos == nil {
				if pos >= len(celdas) {
					return nil, fmt.Errorf("toon: fila tabular con menos celdas que el encabezado")
				}
				v, err := parsePrimitivo(celdas[pos])
				pos++
				if err != nil {
					return nil, err
				}
				obj = append(obj, Campo{c.clave, v})
			} else {
				sub, err := construir(c.hijos)
				if err != nil {
					return nil, err
				}
				obj = append(obj, Campo{c.clave, sub})
			}
		}
		return obj, nil
	}
	obj, err := construir(cols)
	if err != nil {
		return nil, err
	}
	if pos != len(celdas) {
		return nil, fmt.Errorf("toon: fila tabular con %d celdas y el encabezado declara %d hojas", len(celdas), pos)
	}
	return obj, nil
}

// partirCeldas parte por el delimitador respetando citados.
func partirCeldas(s string, delim byte) []string {
	var out []string
	inicio := 0
	enCita := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if enCita {
			if c == '\\' {
				i++
			} else if c == '"' {
				enCita = false
			}
			continue
		}
		if c == '"' {
			enCita = true
		} else if c == delim {
			out = append(out, s[inicio:i])
			inicio = i + 1
		}
	}
	out = append(out, s[inicio:])
	return out
}

func parsePrimitivo(s string) (Valor, error) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "\"") {
		val, avance, err := leerCitado(s)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(s[avance:]) != "" {
			return nil, fmt.Errorf("toon: sobra texto tras la cadena citada en %q", s)
		}
		return val, nil
	}
	switch s {
	case "true":
		return true, nil
	case "false":
		return false, nil
	case "null":
		return nil, nil
	}
	if esNumeroValido(s) {
		return Numero(s), nil
	}
	return s, nil
}
