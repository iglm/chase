package msgpack

import (
	"bytes"
	"encoding/hex"
	"reflect"
	"testing"
	"time"
)

// Vectores de la especificación MessagePack / msgpack-python.
func TestVectores(t *testing.T) {
	casos := []struct {
		v    any
		hexs string
	}{
		{nil, "c0"},
		{true, "c3"},
		{false, "c2"},
		{int64(0), "00"},
		{int64(127), "7f"},
		{int64(128), "cc80"},
		{int64(256), "cd0100"},
		{int64(-1), "ff"},
		{int64(-32), "e0"},
		{int64(-33), "d0df"},
		{"abc", "a3616263"},
		{[]byte{1, 2}, "c4020102"},
		{[]any{int64(1), int64(2)}, "920102"},
		{map[string]any{"a": int64(1)}, "81a16101"},
		{1.5, "cb3ff8000000000000"},
	}
	for _, c := range casos {
		got, err := Marshal(c.v)
		if err != nil {
			t.Fatal(err)
		}
		if hex.EncodeToString(got) != c.hexs {
			t.Errorf("Marshal(%v)=%s esperado %s", c.v, hex.EncodeToString(got), c.hexs)
		}
		back, err := Unmarshal(got)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(back, c.v) {
			t.Errorf("ida y vuelta %v -> %#v", c.v, back)
		}
	}
}

func TestAnidadoYTimestamp(t *testing.T) {
	v := map[string]any{
		"finca": "El Venado",
		"lotes": []any{map[string]any{"kg": int64(1250), "humedad": 11.5}, nil, true},
	}
	b, err := Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	back, err := Unmarshal(b)
	if err != nil || !reflect.DeepEqual(back, v) {
		t.Fatalf("anidado: %#v %v", back, err)
	}
	ts := time.Date(2026, 12, 20, 10, 30, 0, 123000000, time.UTC)
	b, _ = Marshal(ts)
	back, err = Unmarshal(b)
	if err != nil || !back.(time.Time).Equal(ts) {
		t.Fatalf("timestamp: %v %v", back, err)
	}
	ext := Ext{Type: 5, Data: []byte{9, 9, 9}}
	b, _ = Marshal(ext)
	back, _ = Unmarshal(b)
	if !bytes.Equal(back.(Ext).Data, ext.Data) || back.(Ext).Type != 5 {
		t.Fatalf("ext: %#v", back)
	}
	if _, err := Unmarshal([]byte{0xc1}); err == nil {
		t.Fatal("0xc1 aceptado")
	}
	if _, err := Unmarshal([]byte{0x92, 0x01}); err == nil {
		t.Fatal("truncado aceptado")
	}
}
