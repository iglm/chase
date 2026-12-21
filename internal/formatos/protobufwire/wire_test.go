package protobufwire

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// Vectores conocidos de la documentación de Protocol Buffers:
// campo 1 varint 150 -> 08 96 01 ; campo 2 string "testing" -> 12 07 ...
func TestVectoresConocidos(t *testing.T) {
	if got := hex.EncodeToString(AppendInt64(nil, 1, 150)); got != "089601" {
		t.Fatalf("varint 150: %s", got)
	}
	if got := hex.EncodeToString(AppendString(nil, 2, "testing")); got != "120774657374696e67" {
		t.Fatalf("string: %s", got)
	}
	// sint32 -1 zigzag = 1; -2 = 3; 1 = 2 (tabla oficial)
	if ZigzagEncode(-1) != 1 || ZigzagEncode(-2) != 3 || ZigzagEncode(1) != 2 || ZigzagDecode(3) != -2 {
		t.Fatal("zigzag")
	}
}

func TestIdaYVuelta(t *testing.T) {
	var msg []byte
	msg = AppendInt64(msg, 1, 150)
	msg = AppendString(msg, 2, "café")
	msg = AppendSint(msg, 3, -42)
	msg = AppendDouble(msg, 4, 3.25)
	msg = AppendFloat(msg, 5, 1.5)
	msg = AppendPackedSints(msg, 6, []int64{1, -1, 300})
	msg = AppendBool(msg, 7, true)
	fields, err := Decode(msg)
	if err != nil {
		t.Fatal(err)
	}
	if len(fields) != 7 {
		t.Fatalf("campos: %d", len(fields))
	}
	if Get(fields, 1)[0].Varint != 150 || Get(fields, 2)[0].AsString() != "café" || Get(fields, 3)[0].AsSint() != -42 {
		t.Fatalf("valores: %+v", fields)
	}
	if Get(fields, 4)[0].AsDouble() != 3.25 || Get(fields, 5)[0].AsFloat() != 1.5 {
		t.Fatal("flotantes")
	}
	packed, err := UnpackVarints(Get(fields, 6)[0].Bytes)
	if err != nil || len(packed) != 3 || ZigzagDecode(packed[2]) != 300 {
		t.Fatalf("empaquetado: %v %v", packed, err)
	}
	if !bytes.Equal(Encode(fields), msg) {
		t.Fatal("re-codificación distinta (campos desconocidos)")
	}
}

func TestErrores(t *testing.T) {
	if _, err := Decode([]byte{0x12, 0x05, 'a'}); err == nil {
		t.Fatal("longitud desbordada aceptada")
	}
	if _, err := Decode([]byte{0x0b}); err == nil { // campo 1, wire 3 (grupo)
		t.Fatal("grupo obsoleto aceptado")
	}
	if _, err := Decode([]byte{0x08, 0x80}); err == nil {
		t.Fatal("varint truncado aceptado")
	}
}
