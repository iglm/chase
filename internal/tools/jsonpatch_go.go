package tools

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

// PatchOp representa una operación RFC 6902 (subconjunto add/remove/replace).
type PatchOp struct {
	Op    string `json:"op"`
	Path  string `json:"path"`
	Value any    `json:"value,omitempty"`
}

// MarshalJSON garantiza que "value" se incluya en add/replace incluso cuando es
// nil, false, 0 o "", y se omita en remove.
func (p PatchOp) MarshalJSON() ([]byte, error) {
	if p.Op == "remove" {
		return json.Marshal(struct {
			Op   string `json:"op"`
			Path string `json:"path"`
		}{
			Op:   p.Op,
			Path: p.Path,
		})
	}
	return json.Marshal(struct {
		Op    string `json:"op"`
		Path  string `json:"path"`
		Value any    `json:"value"`
	}{
		Op:    p.Op,
		Path:  p.Path,
		Value: p.Value,
	})
}

// escapeJSONPointerToken codifica un segmento según RFC 6901 (~ -> ~0, / -> ~1).
func escapeJSONPointerToken(token string) string {
	token = strings.ReplaceAll(token, "~", "~0")
	return strings.ReplaceAll(token, "/", "~1")
}

// unescapeJSONPointerToken decodifica un segmento según RFC 6901 (~1 -> /, ~0 -> ~).
// Rechaza secuencias de escape inválidas.
func unescapeJSONPointerToken(token string) (string, error) {
	var b strings.Builder
	b.Grow(len(token))
	for i := 0; i < len(token); i++ {
		if token[i] != '~' {
			b.WriteByte(token[i])
			continue
		}
		if i+1 >= len(token) {
			return "", fmt.Errorf("secuencia de escape inválida al final de %q", token)
		}
		switch token[i+1] {
		case '0':
			b.WriteByte('~')
		case '1':
			b.WriteByte('/')
		default:
			return "", fmt.Errorf("secuencia de escape inválida ~%c en %q", token[i+1], token)
		}
		i++
	}
	return b.String(), nil
}

// parseJSONPointer valida y divide un JSON Pointer RFC 6901 en tokens decodificados.
// Un string vacío devuelve nil, nil (raíz del documento).
func parseJSONPointer(pointer string) ([]string, error) {
	if pointer == "" {
		return nil, nil
	}
	if !strings.HasPrefix(pointer, "/") {
		return nil, fmt.Errorf("json pointer inválido %q: debe comenzar con '/'", pointer)
	}
	raw := strings.Split(pointer[1:], "/")
	tokens := make([]string, len(raw))
	for i, part := range raw {
		tok, err := unescapeJSONPointerToken(part)
		if err != nil {
			return nil, fmt.Errorf("json pointer inválido %q: %w", pointer, err)
		}
		tokens[i] = tok
	}
	return tokens, nil
}

// parseArrayIndex valida un índice de arreglo según RFC 6901 ("0" o [1-9][0-9]*).
func parseArrayIndex(token string) (int, error) {
	if token == "" {
		return 0, fmt.Errorf("índice de arreglo vacío")
	}
	if len(token) > 1 && token[0] == '0' {
		return 0, fmt.Errorf("índice de arreglo inválido con cero inicial: %q", token)
	}
	for i := 0; i < len(token); i++ {
		if token[i] < '0' || token[i] > '9' {
			return 0, fmt.Errorf("índice de arreglo inválido: %q", token)
		}
	}
	idx, err := strconv.Atoi(token)
	if err != nil {
		return 0, fmt.Errorf("índice de arreglo fuera de rango: %q", token)
	}
	return idx, nil
}

// deepCopyJSON realiza una copia profunda de valores JSON estándar (map, slice, escalares).
func deepCopyJSON(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[k] = deepCopyJSON(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = deepCopyJSON(val)
		}
		return out
	default:
		return v
	}
}

// JSONPointerGet resuelve un puntero JSON RFC 6901 sobre doc y devuelve el valor apuntado.
func JSONPointerGet(doc any, pointer string) (any, error) {
	tokens, err := parseJSONPointer(pointer)
	if err != nil {
		return nil, err
	}
	cur := doc
	for _, tok := range tokens {
		switch node := cur.(type) {
		case map[string]any:
			val, ok := node[tok]
			if !ok {
				return nil, fmt.Errorf("clave %q no encontrada en %q", tok, pointer)
			}
			cur = val
		case []any:
			idx, err := parseArrayIndex(tok)
			if err != nil {
				return nil, fmt.Errorf("en %q: %w", pointer, err)
			}
			if idx >= len(node) {
				return nil, fmt.Errorf("índice %d fuera de rango (len=%d) en %q", idx, len(node), pointer)
			}
			cur = node[idx]
		default:
			return nil, fmt.Errorf("no se puede navegar el segmento %q sobre %T en %q", tok, cur, pointer)
		}
	}
	return cur, nil
}

// JSONDiff calcula la lista determinista de operaciones add/remove/replace (RFC 6902)
// con rutas escapadas según RFC 6901 para transformar a en b.
func JSONDiff(a, b any) []PatchOp {
	var ops []PatchOp
	diffJSON("", a, b, &ops)
	return ops
}

func diffJSON(path string, a, b any, ops *[]PatchOp) {
	if reflect.DeepEqual(a, b) {
		return
	}

	am, aIsMap := a.(map[string]any)
	bm, bIsMap := b.(map[string]any)
	if aIsMap && bIsMap {
		keys := make([]string, 0, len(am)+len(bm))
		seen := make(map[string]struct{}, len(am)+len(bm))
		for k := range am {
			seen[k] = struct{}{}
			keys = append(keys, k)
		}
		for k := range bm {
			if _, ok := seen[k]; !ok {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		for _, k := range keys {
			childPath := path + "/" + escapeJSONPointerToken(k)
			av, aOk := am[k]
			bv, bOk := bm[k]
			switch {
			case aOk && !bOk:
				*ops = append(*ops, PatchOp{Op: "remove", Path: childPath})
			case !aOk && bOk:
				*ops = append(*ops, PatchOp{Op: "add", Path: childPath, Value: deepCopyJSON(bv)})
			default:
				diffJSON(childPath, av, bv, ops)
			}
		}
		return
	}

	as, aIsSlice := a.([]any)
	bs, bIsSlice := b.([]any)
	if aIsSlice && bIsSlice {
		minLen := len(as)
		if len(bs) < minLen {
			minLen = len(bs)
		}
		for i := 0; i < minLen; i++ {
			diffJSON(path+"/"+strconv.Itoa(i), as[i], bs[i], ops)
		}
		// Se agregan elementos nuevos en orden ascendente.
		for i := minLen; i < len(bs); i++ {
			*ops = append(*ops, PatchOp{
				Op:    "add",
				Path:  path + "/" + strconv.Itoa(i),
				Value: deepCopyJSON(bs[i]),
			})
		}
		// Se eliminan elementos sobrantes en orden descendente para no desplazar índices.
		for i := len(as) - 1; i >= minLen; i-- {
			*ops = append(*ops, PatchOp{
				Op:   "remove",
				Path: path + "/" + strconv.Itoa(i),
			})
		}
		return
	}

	*ops = append(*ops, PatchOp{
		Op:    "replace",
		Path:  path,
		Value: deepCopyJSON(b),
	})
}

// ApplyJSONPatch aplica una secuencia de operaciones add/remove/replace (RFC 6902)
// sobre una copia profunda de doc y devuelve el documento resultante.
func ApplyJSONPatch(doc any, ops []PatchOp) (any, error) {
	result := deepCopyJSON(doc)
	for i, op := range ops {
		switch op.Op {
		case "add", "remove", "replace":
		default:
			return nil, fmt.Errorf("operación #%d no soportada: %q", i, op.Op)
		}
		tokens, err := parseJSONPointer(op.Path)
		if err != nil {
			return nil, fmt.Errorf("operación #%d (%s): %w", i, op.Op, err)
		}
		if len(tokens) == 0 {
			if op.Op == "remove" {
				return nil, fmt.Errorf("operación #%d: no se puede eliminar la raíz del documento", i)
			}
			result = deepCopyJSON(op.Value)
			continue
		}
		next, err := applyJSONPatchAt(result, tokens, op)
		if err != nil {
			return nil, fmt.Errorf("operación #%d (%s %q): %w", i, op.Op, op.Path, err)
		}
		result = next
	}
	return result, nil
}

func applyJSONPatchAt(cur any, tokens []string, op PatchOp) (any, error) {
	tok := tokens[0]
	isLast := len(tokens) == 1

	switch node := cur.(type) {
	case map[string]any:
		if isLast {
			switch op.Op {
			case "add":
				node[tok] = deepCopyJSON(op.Value)
			case "replace":
				if _, ok := node[tok]; !ok {
					return nil, fmt.Errorf("clave %q no existe para replace", tok)
				}
				node[tok] = deepCopyJSON(op.Value)
			case "remove":
				if _, ok := node[tok]; !ok {
					return nil, fmt.Errorf("clave %q no existe para remove", tok)
				}
				delete(node, tok)
			}
			return node, nil
		}
		child, ok := node[tok]
		if !ok {
			return nil, fmt.Errorf("clave intermedia %q no encontrada", tok)
		}
		updated, err := applyJSONPatchAt(child, tokens[1:], op)
		if err != nil {
			return nil, err
		}
		node[tok] = updated
		return node, nil

	case []any:
		if isLast {
			switch op.Op {
			case "add":
				if tok == "-" {
					return append(node, deepCopyJSON(op.Value)), nil
				}
				idx, err := parseArrayIndex(tok)
				if err != nil {
					return nil, err
				}
				if idx > len(node) {
					return nil, fmt.Errorf("índice %d fuera de rango para add (len=%d)", idx, len(node))
				}
				node = append(node, nil)
				copy(node[idx+1:], node[idx:])
				node[idx] = deepCopyJSON(op.Value)
				return node, nil
			case "replace":
				idx, err := parseArrayIndex(tok)
				if err != nil {
					return nil, err
				}
				if idx >= len(node) {
					return nil, fmt.Errorf("índice %d fuera de rango para replace (len=%d)", idx, len(node))
				}
				node[idx] = deepCopyJSON(op.Value)
				return node, nil
			case "remove":
				idx, err := parseArrayIndex(tok)
				if err != nil {
					return nil, err
				}
				if idx >= len(node) {
					return nil, fmt.Errorf("índice %d fuera de rango para remove (len=%d)", idx, len(node))
				}
				return append(node[:idx], node[idx+1:]...), nil
			}
		}
		idx, err := parseArrayIndex(tok)
		if err != nil {
			return nil, err
		}
		if idx >= len(node) {
			return nil, fmt.Errorf("índice intermedio %d fuera de rango (len=%d)", idx, len(node))
		}
		updated, err := applyJSONPatchAt(node[idx], tokens[1:], op)
		if err != nil {
			return nil, err
		}
		node[idx] = updated
		return node, nil

	default:
		return nil, fmt.Errorf("no se puede aplicar segmento %q sobre %T", tok, cur)
	}
}
