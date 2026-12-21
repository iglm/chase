package parquetarrow

import (
	"encoding/binary"
	"testing"
)

func TestParquetRoundtripParidad(t *testing.T) {
	orig := &Tabla{NumFilas: 4, Columnas: []Columna{
		{Nombre: "lote", Tipo: ByteArray, Valores: []any{"A1", "A2", "B1", "B2"}},
		{Nombre: "kg", Tipo: Double, Opcional: true, Valores: []any{12.5, nil, 30.0, 7.25}},
		{Nombre: "plantas", Tipo: Int32, Valores: []any{int64(100), int64(200), int64(150), int64(90)}},
		{Nombre: "activo", Tipo: Boolean, Valores: []any{true, false, true, true}},
	}}
	data, err := EscribirParquet(orig)
	if err != nil {
		t.Fatal(err)
	}
	leida, err := LeerParquet(data)
	if err != nil {
		t.Fatal(err)
	}
	if leida.NumFilas != 4 || len(leida.Columnas) != 4 {
		t.Fatalf("filas/columnas: %d %d", leida.NumFilas, len(leida.Columnas))
	}
	if leida.Columnas[0].Valores[2] != "B1" || leida.Columnas[1].Valores[1] != nil ||
		leida.Columnas[1].Valores[0] != 12.5 || leida.Columnas[2].Valores[1] != int64(200) ||
		leida.Columnas[3].Valores[1] != false {
		t.Fatalf("valores: %+v", leida.Columnas)
	}
	esperadoCSV := "lote,kg,plantas,activo\nA1,12.5,100,true\nA2,,200,false\nB1,30,150,true\nB2,7.25,90,true\n"
	if leida.CSV() != esperadoCSV {
		t.Fatalf("CSV:\n%s", leida.CSV())
	}
	if _, err := LeerParquet([]byte("no es parquet")); err == nil {
		t.Fatal("debió rechazar magia")
	}
}

// Pie Arrow IPC construido a mano (FlatBuffers) para paridad del lector de esquema.
func pieArrow(t *testing.T) []byte {
	// Layout: root(4) | vtableFooter(12) footer(8) | vtableSchema(12) schema(8) |
	// vector(4+8) | vtableField(16) field(12) | vtableField(16) field(12) | str "kg" | str "lote"
	buf := make([]byte, 4+12+8+12+8+12+16+12+16+12+8+12)
	le := binary.LittleEndian
	posRoot := 0
	posVtFooter := 4
	posFooter := 16
	posVtSchema := 24
	posSchema := 36
	posVector := 44
	posVtF1 := 56
	posF1 := 72
	posVtF2 := 84
	posF2 := 100
	posStr1 := 112
	posStr2 := 120
	le.PutUint32(buf[posRoot:], uint32(posFooter-posRoot))
	// vtable footer: 4 campos, solo schema (id1) en offset 4
	le.PutUint16(buf[posVtFooter:], 12)
	le.PutUint16(buf[posVtFooter+2:], 8)
	le.PutUint16(buf[posVtFooter+4+2:], 4)
	le.PutUint32(buf[posFooter:], uint32(posFooter-posVtFooter))
	le.PutUint32(buf[posFooter+4:], uint32(posSchema-(posFooter+4)))
	// vtable schema: fields id1
	le.PutUint16(buf[posVtSchema:], 12)
	le.PutUint16(buf[posVtSchema+2:], 8)
	le.PutUint16(buf[posVtSchema+4+2:], 4)
	le.PutUint32(buf[posSchema:], uint32(posSchema-posVtSchema))
	le.PutUint32(buf[posSchema+4:], uint32(posVector-(posSchema+4)))
	// vector de 2 campos
	le.PutUint32(buf[posVector:], 2)
	le.PutUint32(buf[posVector+4:], uint32(posF1-(posVector+4)))
	le.PutUint32(buf[posVector+8:], uint32(posF2-(posVector+8)))
	escribirCampo := func(vt, tabla, strPos int, nombre string, nulo bool, tipo byte) {
		le.PutUint16(buf[vt:], 16)
		le.PutUint16(buf[vt+2:], 12)
		le.PutUint16(buf[vt+4:], 4)   // name
		le.PutUint16(buf[vt+4+2:], 8) // nullable
		le.PutUint16(buf[vt+4+4:], 9) // type_type
		le.PutUint32(buf[tabla:], uint32(tabla-vt))
		le.PutUint32(buf[tabla+4:], uint32(strPos-(tabla+4)))
		if nulo {
			buf[tabla+8] = 1
		}
		buf[tabla+9] = tipo
		le.PutUint32(buf[strPos:], uint32(len(nombre)))
		copy(buf[strPos+4:], nombre)
	}
	escribirCampo(posVtF1, posF1, posStr1, "kg", true, 2)    // FloatingPoint
	escribirCampo(posVtF2, posF2, posStr2, "lote", false, 4) // Utf8
	// archivo: ARROW1 + padding + pie + len + ARROW1
	var out []byte
	out = append(out, []byte("ARROW1\x00\x00")...)
	out = append(out, buf...)
	out = le.AppendUint32(out, uint32(len(buf)))
	out = append(out, []byte("ARROW1")...)
	return out
}

func TestArrowEsquema(t *testing.T) {
	campos, batches, err := LeerEsquemaArrowIPC(pieArrow(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(campos) != 2 || campos[0].Nombre != "kg" || !campos[0].Nulo || campos[0].TipoNombre() != "FloatingPoint" ||
		campos[1].Nombre != "lote" || campos[1].TipoNombre() != "Utf8" || batches != 0 {
		t.Fatalf("campos: %+v batches %d", campos, batches)
	}
}
