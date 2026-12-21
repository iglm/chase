// Package jsonschema valida instancias contra un subconjunto de JSON Schema
// (capacidades 105): tipos, enum/const, objetos, arreglos, cadenas con
// formatos comunes, números, combinadores allOf/anyOf/oneOf/not y $ref
// locales (#/$defs/..., #/definitions/...). Sin dependencias externas.
package jsonschema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"net/mail"
	"net/url"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Error es una violación de esquema con su ruta JSON Pointer.
type Error struct {
	Path    string
	Message string
}

func (e Error) Error() string { return e.Path + ": " + e.Message }

// ValidateJSON valida dos documentos JSON crudos.
func ValidateJSON(schemaJSON, instanceJSON []byte) ([]Error, error) {
	var schema, inst any
	dec := func(b []byte, v *any) error {
		d := json.NewDecoder(bytes.NewReader(b))
		d.UseNumber()
		return d.Decode(v)
	}
	if err := dec(schemaJSON, &schema); err != nil {
		return nil, fmt.Errorf("esquema JSON inválido: %w", err)
	}
	if err := dec(instanceJSON, &inst); err != nil {
		return nil, fmt.Errorf("instancia JSON inválida: %w", err)
	}
	return Validate(schema, inst), nil
}

// Validate devuelve todas las violaciones (vacío si la instancia es válida).
// La instancia puede venir de encoding/json (con o sin UseNumber) o de Go.
func Validate(schema, instance any) []Error {
	v := &validator{root: schema}
	v.check(schema, instance, "")
	sort.Slice(v.errs, func(i, j int) bool {
		if v.errs[i].Path != v.errs[j].Path {
			return v.errs[i].Path < v.errs[j].Path
		}
		return v.errs[i].Message < v.errs[j].Message
	})
	return v.errs
}

type validator struct {
	root any
	errs []Error
}

func (v *validator) fail(path, format string, args ...any) {
	if path == "" {
		path = "/"
	}
	v.errs = append(v.errs, Error{Path: path, Message: fmt.Sprintf(format, args...)})
}

func asMap(x any) (map[string]any, bool) {
	m, ok := x.(map[string]any)
	return m, ok
}

func toFloat(x any) (float64, bool) {
	switch n := x.(type) {
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case uint64:
		return float64(n), true
	}
	return 0, false
}

func isInteger(x any) bool {
	if n, ok := x.(json.Number); ok {
		_, err := n.Int64()
		if err == nil {
			return true
		}
		f, err := n.Float64()
		return err == nil && f == math.Trunc(f)
	}
	f, ok := toFloat(x)
	return ok && f == math.Trunc(f) && !math.IsInf(f, 0)
}

func typeOf(x any) string {
	switch x.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case string:
		return "string"
	case map[string]any:
		return "object"
	case []any:
		return "array"
	default:
		if isInteger(x) {
			return "integer"
		}
		if _, ok := toFloat(x); ok {
			return "number"
		}
		return fmt.Sprintf("%T", x)
	}
}

func deepEqual(a, b any) bool {
	if af, ok := toFloat(a); ok {
		bf, ok2 := toFloat(b)
		return ok2 && af == bf
	}
	return reflect.DeepEqual(normalize(a), normalize(b))
}

func normalize(x any) any {
	switch t := x.(type) {
	case json.Number:
		if i, err := t.Int64(); err == nil {
			return float64(i)
		}
		f, _ := t.Float64()
		return f
	case map[string]any:
		m := make(map[string]any, len(t))
		for k, v := range t {
			m[k] = normalize(v)
		}
		return m
	case []any:
		s := make([]any, len(t))
		for i, v := range t {
			s[i] = normalize(v)
		}
		return s
	default:
		if f, ok := toFloat(x); ok {
			return f
		}
		return x
	}
}

func (v *validator) resolveRef(ref string) (any, bool) {
	if ref == "#" {
		return v.root, true
	}
	if !strings.HasPrefix(ref, "#/") {
		return nil, false
	}
	cur := v.root
	for _, part := range strings.Split(ref[2:], "/") {
		part = strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
		m, ok := asMap(cur)
		if !ok {
			return nil, false
		}
		cur, ok = m[part]
		if !ok {
			return nil, false
		}
	}
	return cur, true
}

func (v *validator) check(schema, inst any, path string) {
	if b, ok := schema.(bool); ok {
		if !b {
			v.fail(path, "valor no permitido (esquema false)")
		}
		return
	}
	s, ok := asMap(schema)
	if !ok {
		v.fail(path, "esquema no es un objeto")
		return
	}
	if ref, ok := s["$ref"].(string); ok {
		target, found := v.resolveRef(ref)
		if !found {
			v.fail(path, "$ref no resuelto: %s", ref)
		} else {
			v.check(target, inst, path)
		}
		// En 2020-12 las claves hermanas también aplican; se sigue abajo.
	}
	if c, ok := s["const"]; ok && !deepEqual(c, inst) {
		v.fail(path, "debe ser igual a %v", c)
	}
	if e, ok := s["enum"].([]any); ok {
		found := false
		for _, cand := range e {
			if deepEqual(cand, inst) {
				found = true
				break
			}
		}
		if !found {
			v.fail(path, "valor %v fuera del enum", inst)
		}
	}
	if t, ok := s["type"]; ok {
		types := []string{}
		switch tt := t.(type) {
		case string:
			types = []string{tt}
		case []any:
			for _, x := range tt {
				if str, ok := x.(string); ok {
					types = append(types, str)
				}
			}
		}
		actual := typeOf(inst)
		match := false
		for _, want := range types {
			if want == actual || (want == "number" && actual == "integer") {
				match = true
			}
		}
		if len(types) > 0 && !match {
			v.fail(path, "tipo %s, se esperaba %s", actual, strings.Join(types, "|"))
			return
		}
	}
	// Combinadores.
	if sub, ok := s["allOf"].([]any); ok {
		for _, sc := range sub {
			v.check(sc, inst, path)
		}
	}
	if sub, ok := s["anyOf"].([]any); ok {
		okAny := false
		for _, sc := range sub {
			if len(Validate2(v.root, sc, inst)) == 0 {
				okAny = true
				break
			}
		}
		if !okAny {
			v.fail(path, "no cumple ninguna opción de anyOf")
		}
	}
	if sub, ok := s["oneOf"].([]any); ok {
		n := 0
		for _, sc := range sub {
			if len(Validate2(v.root, sc, inst)) == 0 {
				n++
			}
		}
		if n != 1 {
			v.fail(path, "cumple %d opciones de oneOf, debe cumplir 1", n)
		}
	}
	if sub, ok := s["not"]; ok {
		if len(Validate2(v.root, sub, inst)) == 0 {
			v.fail(path, "cumple el esquema prohibido por not")
		}
	}
	if cond, ok := s["if"]; ok {
		if len(Validate2(v.root, cond, inst)) == 0 {
			if then, ok := s["then"]; ok {
				v.check(then, inst, path)
			}
		} else if els, ok := s["else"]; ok {
			v.check(els, inst, path)
		}
	}

	switch inst := inst.(type) {
	case string:
		v.checkString(s, inst, path)
	case map[string]any:
		v.checkObject(s, inst, path)
	case []any:
		v.checkArray(s, inst, path)
	default:
		if f, ok := toFloat(inst); ok {
			v.checkNumber(s, f, path)
		}
	}
}

// Validate2 valida con una raíz dada (para $ref dentro de combinadores).
func Validate2(root, schema, inst any) []Error {
	v := &validator{root: root}
	v.check(schema, inst, "")
	return v.errs
}

func (v *validator) checkNumber(s map[string]any, f float64, path string) {
	num := func(key string) (float64, bool) {
		x, ok := s[key]
		if !ok {
			return 0, false
		}
		return toFloat(x)
	}
	if m, ok := num("minimum"); ok && f < m {
		v.fail(path, "%v menor que el mínimo %v", f, m)
	}
	if m, ok := num("maximum"); ok && f > m {
		v.fail(path, "%v mayor que el máximo %v", f, m)
	}
	if m, ok := num("exclusiveMinimum"); ok && f <= m {
		v.fail(path, "%v debe ser mayor que %v", f, m)
	}
	if m, ok := num("exclusiveMaximum"); ok && f >= m {
		v.fail(path, "%v debe ser menor que %v", f, m)
	}
	if m, ok := num("multipleOf"); ok && m != 0 {
		q := f / m
		if math.Abs(q-math.Round(q)) > 1e-9 {
			v.fail(path, "%v no es múltiplo de %v", f, m)
		}
	}
}

func (v *validator) checkString(s map[string]any, str, path string) {
	n := utf8.RuneCountInString(str)
	if m, ok := toFloat(s["minLength"]); ok && float64(n) < m {
		v.fail(path, "longitud %d menor que minLength %v", n, m)
	}
	if m, ok := toFloat(s["maxLength"]); ok && float64(n) > m {
		v.fail(path, "longitud %d mayor que maxLength %v", n, m)
	}
	if p, ok := s["pattern"].(string); ok {
		re, err := regexp.Compile(p)
		if err != nil {
			v.fail(path, "pattern inválido en el esquema: %v", err)
		} else if !re.MatchString(str) {
			v.fail(path, "%q no cumple el patrón %q", str, p)
		}
	}
	if f, ok := s["format"].(string); ok && !checkFormat(f, str) {
		v.fail(path, "%q no es un %s válido", str, f)
	}
}

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
var hostnameRe = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?)*$`)

func checkFormat(format, str string) bool {
	switch format {
	case "email":
		a, err := mail.ParseAddress(str)
		return err == nil && a.Address == str && strings.Contains(str, "@")
	case "uri", "uri-reference":
		u, err := url.Parse(str)
		return err == nil && (format == "uri-reference" || u.Scheme != "")
	case "date":
		_, err := time.Parse("2006-01-02", str)
		return err == nil
	case "date-time":
		_, err := time.Parse(time.RFC3339, str)
		return err == nil
	case "time":
		_, err := time.Parse("15:04:05Z07:00", str)
		if err != nil {
			_, err = time.Parse("15:04:05", str)
		}
		return err == nil
	case "ipv4":
		ip := net.ParseIP(str)
		return ip != nil && ip.To4() != nil && strings.Count(str, ".") == 3
	case "ipv6":
		ip := net.ParseIP(str)
		return ip != nil && strings.Contains(str, ":")
	case "uuid":
		return uuidRe.MatchString(str)
	case "hostname":
		return len(str) <= 253 && hostnameRe.MatchString(str)
	default:
		return true // formatos desconocidos: anotación, no aserción
	}
}

func (v *validator) checkObject(s, obj map[string]any, path string) {
	if m, ok := toFloat(s["minProperties"]); ok && float64(len(obj)) < m {
		v.fail(path, "%d propiedades, mínimo %v", len(obj), m)
	}
	if m, ok := toFloat(s["maxProperties"]); ok && float64(len(obj)) > m {
		v.fail(path, "%d propiedades, máximo %v", len(obj), m)
	}
	if req, ok := s["required"].([]any); ok {
		for _, r := range req {
			if name, ok := r.(string); ok {
				if _, present := obj[name]; !present {
					v.fail(path, "falta la propiedad requerida %q", name)
				}
			}
		}
	}
	props, _ := asMap(s["properties"])
	patternProps := map[*regexp.Regexp]any{}
	if pp, ok := asMap(s["patternProperties"]); ok {
		for pat, sc := range pp {
			if re, err := regexp.Compile(pat); err == nil {
				patternProps[re] = sc
			}
		}
	}
	additional, hasAdditional := s["additionalProperties"]
	for key, val := range obj {
		child := path + "/" + escapePointer(key)
		matched := false
		if sc, ok := props[key]; ok {
			matched = true
			v.check(sc, val, child)
		}
		for re, sc := range patternProps {
			if re.MatchString(key) {
				matched = true
				v.check(sc, val, child)
			}
		}
		if !matched && hasAdditional {
			if b, ok := additional.(bool); ok {
				if !b {
					v.fail(child, "propiedad adicional no permitida")
				}
			} else {
				v.check(additional, val, child)
			}
		}
	}
	if deps, ok := asMap(s["dependentRequired"]); ok {
		for key, list := range deps {
			if _, present := obj[key]; present {
				if arr, ok := list.([]any); ok {
					for _, d := range arr {
						if name, ok := d.(string); ok {
							if _, ok := obj[name]; !ok {
								v.fail(path, "%q exige también %q", key, name)
							}
						}
					}
				}
			}
		}
	}
	if pn, ok := s["propertyNames"]; ok {
		for key := range obj {
			if errs := Validate2(v.root, pn, key); len(errs) > 0 {
				v.fail(path+"/"+escapePointer(key), "nombre de propiedad inválido")
			}
		}
	}
}

func escapePointer(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "~", "~0"), "/", "~1")
}

func (v *validator) checkArray(s map[string]any, arr []any, path string) {
	if m, ok := toFloat(s["minItems"]); ok && float64(len(arr)) < m {
		v.fail(path, "%d elementos, mínimo %v", len(arr), m)
	}
	if m, ok := toFloat(s["maxItems"]); ok && float64(len(arr)) > m {
		v.fail(path, "%d elementos, máximo %v", len(arr), m)
	}
	if u, ok := s["uniqueItems"].(bool); ok && u {
		for i := 0; i < len(arr); i++ {
			for j := i + 1; j < len(arr); j++ {
				if deepEqual(arr[i], arr[j]) {
					v.fail(path, "elementos duplicados en %d y %d", i, j)
				}
			}
		}
	}
	prefix, _ := s["prefixItems"].([]any)
	for i, item := range arr {
		child := fmt.Sprintf("%s/%d", path, i)
		if i < len(prefix) {
			v.check(prefix[i], item, child)
		} else if items, ok := s["items"]; ok {
			v.check(items, item, child)
		}
	}
	if contains, ok := s["contains"]; ok {
		n := 0
		for _, item := range arr {
			if len(Validate2(v.root, contains, item)) == 0 {
				n++
			}
		}
		minC, maxC := 1.0, math.Inf(1)
		if m, ok := toFloat(s["minContains"]); ok {
			minC = m
		}
		if m, ok := toFloat(s["maxContains"]); ok {
			maxC = m
		}
		if float64(n) < minC || float64(n) > maxC {
			v.fail(path, "%d elementos cumplen contains (rango %v-%v)", n, minC, maxC)
		}
	}
}
