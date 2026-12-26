package tools

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestJSONPatchGoPointerGet(t *testing.T) {
	// Documento de ejemplo basado en RFC 6901 §5.
	doc := map[string]any{
		"foo":  []any{"bar", "baz"},
		"":     float64(0),
		"a/b":  float64(1),
		"c%d":  float64(2),
		"e^f":  float64(3),
		"g|h":  float64(4),
		"i\\j": float64(5),
		"k\"l": float64(6),
		" ":    float64(7),
		"m~n":  float64(8),
		"~01":  "literal-tilde-01",
		"a~0b": map[string]any{
			"x/y": []any{
				map[string]any{"val": "nested"},
			},
		},
	}

	tests := []struct {
		name    string
		pointer string
		want    any
		wantErr bool
	}{
		{name: "root empty string", pointer: "", want: doc},
		{name: "array", pointer: "/foo", want: []any{"bar", "baz"}},
		{name: "array index 0", pointer: "/foo/0", want: "bar"},
		{name: "array index 1", pointer: "/foo/1", want: "baz"},
		{name: "empty key", pointer: "/", want: float64(0)},
		{name: "escaped slash ~1", pointer: "/a~1b", want: float64(1)},
		{name: "percent key", pointer: "/c%d", want: float64(2)},
		{name: "caret key", pointer: "/e^f", want: float64(3)},
		{name: "pipe key", pointer: "/g|h", want: float64(4)},
		{name: "backslash key", pointer: "/i\\j", want: float64(5)},
		{name: "quote key", pointer: "/k\"l", want: float64(6)},
		{name: "space key", pointer: "/ ", want: float64(7)},
		{name: "escaped tilde ~0", pointer: "/m~0n", want: float64(8)},
		{name: "tilde escape order ~01", pointer: "/~001", want: "literal-tilde-01"},
		{name: "nested escaped keys and array", pointer: "/a~00b/x~1y/0/val", want: "nested"},
		{name: "missing leading slash", pointer: "foo", wantErr: true},
		{name: "missing key", pointer: "/nope", wantErr: true},
		{name: "index out of range", pointer: "/foo/2", wantErr: true},
		{name: "leading zero index", pointer: "/foo/01", wantErr: true},
		{name: "dash index on get", pointer: "/foo/-", wantErr: true},
		{name: "non-numeric index", pointer: "/foo/abc", wantErr: true},
		{name: "invalid escape ~2", pointer: "/a~2b", wantErr: true},
		{name: "dangling escape ~", pointer: "/a~", wantErr: true},
		{name: "traverse into scalar", pointer: "/foo/0/bar", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := JSONPointerGet(doc, tc.pointer)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("JSONPointerGet(%q) esperaba error, obtuvo %v", tc.pointer, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("JSONPointerGet(%q) error inesperado: %v", tc.pointer, err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("JSONPointerGet(%q) = %#v, esperaba %#v", tc.pointer, got, tc.want)
			}
		})
	}
}

func TestJSONPatchGoDiffAndRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		a    any
		b    any
	}{
		{
			name: "equal nested docs",
			a:    map[string]any{"x": float64(1), "arr": []any{"a", "b"}},
			b:    map[string]any{"x": float64(1), "arr": []any{"a", "b"}},
		},
		{
			name: "nested objects add remove replace",
			a: map[string]any{
				"keep": "same",
				"old":  "remove-me",
				"nested": map[string]any{
					"count": float64(1),
					"flag":  true,
				},
			},
			b: map[string]any{
				"keep": "same",
				"new":  "added",
				"nested": map[string]any{
					"count": float64(2),
					"flag":  false,
					"extra": nil,
				},
			},
		},
		{
			name: "arrays grow shrink and modify",
			a: map[string]any{
				"grow":   []any{float64(1), float64(2)},
				"shrink": []any{"a", "b", "c", "d"},
				"nested": []any{map[string]any{"k": "v1"}},
			},
			b: map[string]any{
				"grow":   []any{float64(1), float64(20), float64(30), float64(40)},
				"shrink": []any{"a"},
				"nested": []any{map[string]any{"k": "v2", "k2": "v3"}},
			},
		},
		{
			name: "escaped ~0 and ~1 keys",
			a: map[string]any{
				"a/b":   "old",
				"m~n":   float64(1),
				"a~0/b": map[string]any{"x/y": true},
				"del/k": "gone",
			},
			b: map[string]any{
				"a/b":   "new",
				"m~n":   float64(2),
				"a~0/b": map[string]any{"x/y": false},
				"add~k": "here",
			},
		},
		{
			name: "type change object to array",
			a:    map[string]any{"v": map[string]any{"a": float64(1)}},
			b:    map[string]any{"v": []any{float64(1), float64(2)}},
		},
		{
			name: "root scalar replace",
			a:    "before",
			b:    "after",
		},
		{
			name: "root type replace",
			a:    []any{float64(1)},
			b:    map[string]any{"one": float64(1)},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			aOrig := deepCopyJSON(tc.a)
			ops := JSONDiff(tc.a, tc.b)

			if tc.name == "equal nested docs" && len(ops) != 0 {
				t.Fatalf("esperaba diff vacío, obtuvo %#v", ops)
			}

			got, err := ApplyJSONPatch(tc.a, ops)
			if err != nil {
				t.Fatalf("ApplyJSONPatch falló para ops=%#v: %v", ops, err)
			}
			if !reflect.DeepEqual(got, tc.b) {
				t.Fatalf("round-trip mismatch:\ngot:  %#v\nwant: %#v\nops:  %#v", got, tc.b, ops)
			}
			if !reflect.DeepEqual(tc.a, aOrig) {
				t.Fatalf("ApplyJSONPatch mutó el documento original: %#v", tc.a)
			}
		})
	}
}

func TestJSONPatchGoEscapedPathsInDiff(t *testing.T) {
	a := map[string]any{
		"a/b": "v1",
		"c~d": "v1",
		"e~1": "v1",
	}
	b := map[string]any{
		"a/b": "v2",
		"c~d": "v2",
		"e~1": "v2",
	}
	ops := JSONDiff(a, b)
	if len(ops) != 3 {
		t.Fatalf("esperaba 3 ops, obtuvo %d: %#v", len(ops), ops)
	}
	wantPaths := []string{"/a~1b", "/c~0d", "/e~01"}
	for i, want := range wantPaths {
		if ops[i].Op != "replace" || ops[i].Path != want {
			t.Fatalf("op[%d] = %#v, esperaba replace en %q", i, ops[i], want)
		}
	}
}

func TestJSONPatchGoApplyOperationsAndErrors(t *testing.T) {
	doc := map[string]any{
		"arr": []any{"first", "second"},
		"obj": map[string]any{"a/b": float64(1)},
	}

	ops := []PatchOp{
		{Op: "add", Path: "/arr/-", Value: "last"},
		{Op: "add", Path: "/arr/1", Value: "inserted"},
		{Op: "replace", Path: "/obj/a~1b", Value: float64(99)},
		{Op: "remove", Path: "/arr/0"},
	}

	got, err := ApplyJSONPatch(doc, ops)
	if err != nil {
		t.Fatalf("ApplyJSONPatch error inesperado: %v", err)
	}
	want := map[string]any{
		"arr": []any{"inserted", "second", "last"},
		"obj": map[string]any{"a/b": float64(99)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}

	// Errores esperados.
	errCases := []struct {
		name string
		doc  any
		ops  []PatchOp
	}{
		{name: "unsupported op", doc: doc, ops: []PatchOp{{Op: "move", Path: "/arr/0"}}},
		{name: "invalid pointer", doc: doc, ops: []PatchOp{{Op: "add", Path: "arr", Value: 1}}},
		{name: "remove root", doc: doc, ops: []PatchOp{{Op: "remove", Path: ""}}},
		{name: "replace missing key", doc: doc, ops: []PatchOp{{Op: "replace", Path: "/missing", Value: 1}}},
		{name: "remove missing key", doc: doc, ops: []PatchOp{{Op: "remove", Path: "/missing"}}},
		{name: "missing intermediate key", doc: doc, ops: []PatchOp{{Op: "add", Path: "/no/such/key", Value: 1}}},
		{name: "add index past len", doc: doc, ops: []PatchOp{{Op: "add", Path: "/arr/5", Value: 1}}},
		{name: "replace index out of range", doc: doc, ops: []PatchOp{{Op: "replace", Path: "/arr/2", Value: 1}}},
		{name: "remove index out of range", doc: doc, ops: []PatchOp{{Op: "remove", Path: "/arr/2"}}},
	}

	for _, tc := range errCases {
		t.Run(tc.name, func(t *testing.T) {
			if res, err := ApplyJSONPatch(tc.doc, tc.ops); err == nil {
				t.Fatalf("esperaba error para %s, obtuvo %#v", tc.name, res)
			}
		})
	}
}

func TestJSONPatchGoMarshalOp(t *testing.T) {
	rem, err := json.Marshal(PatchOp{Op: "remove", Path: "/a/b"})
	if err != nil {
		t.Fatalf("marshal remove: %v", err)
	}
	if strings.Contains(string(rem), `"value"`) {
		t.Fatalf("remove no debe incluir value: %s", rem)
	}

	repNil, err := json.Marshal(PatchOp{Op: "replace", Path: "/a", Value: nil})
	if err != nil {
		t.Fatalf("marshal replace nil: %v", err)
	}
	if !strings.Contains(string(repNil), `"value":null`) {
		t.Fatalf("replace nil debe incluir value:null: %s", repNil)
	}

	addFalse, err := json.Marshal(PatchOp{Op: "add", Path: "/flag", Value: false})
	if err != nil {
		t.Fatalf("marshal add false: %v", err)
	}
	if !strings.Contains(string(addFalse), `"value":false`) {
		t.Fatalf("add false debe incluir value:false: %s", addFalse)
	}
}
