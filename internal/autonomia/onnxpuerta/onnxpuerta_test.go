package onnxpuerta

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"
	"testing"
)

// Codificador protobuf mínimo para construir un ONNX de prueba:
// y = Relu(x @ W + b), x[1x2], W[2x2], b[2]
func varint(v uint64) []byte {
	var b []byte
	for v >= 0x80 {
		b = append(b, byte(v)|0x80)
		v >>= 7
	}
	return append(b, byte(v))
}
func campoVarint(num int, v uint64) []byte {
	return append(varint(uint64(num<<3)), varint(v)...)
}
func campoBytes(num int, datos []byte) []byte {
	b := varint(uint64(num<<3 | 2))
	b = append(b, varint(uint64(len(datos)))...)
	return append(b, datos...)
}
func campoStr(num int, s string) []byte { return campoBytes(num, []byte(s)) }
func tensorPrueba(nombre string, forma []int64, datos []float32) []byte {
	var dims []byte
	for _, d := range forma {
		dims = append(dims, varint(uint64(d))...)
	}
	crudo := make([]byte, 4*len(datos))
	for i, v := range datos {
		binary.LittleEndian.PutUint32(crudo[4*i:], math.Float32bits(v))
	}
	b := campoBytes(1, dims)
	b = append(b, campoVarint(2, 1)...)
	b = append(b, campoStr(8, nombre)...)
	b = append(b, campoBytes(9, crudo)...)
	return b
}
func nodoPrueba(op string, entradas, salidas []string) []byte {
	var b []byte
	for _, e := range entradas {
		b = append(b, campoStr(1, e)...)
	}
	for _, s := range salidas {
		b = append(b, campoStr(2, s)...)
	}
	b = append(b, campoStr(4, op)...)
	return b
}
func modeloPrueba() []byte {
	var grafo []byte
	grafo = append(grafo, campoBytes(1, nodoPrueba("MatMul", []string{"x", "W"}, []string{"h"}))...)
	grafo = append(grafo, campoBytes(1, nodoPrueba("Add", []string{"h", "b"}, []string{"h2"}))...)
	grafo = append(grafo, campoBytes(1, nodoPrueba("Relu", []string{"h2"}, []string{"y"}))...)
	grafo = append(grafo, campoBytes(5, tensorPrueba("W", []int64{2, 2}, []float32{1, 0, 0, -1}))...)
	grafo = append(grafo, campoBytes(5, tensorPrueba("b", []int64{2}, []float32{0.5, 0.5}))...)
	grafo = append(grafo, campoBytes(11, campoStr(1, "x"))...)
	grafo = append(grafo, campoBytes(12, campoStr(1, "y"))...)
	modelo := campoVarint(1, 8)
	modelo = append(modelo, campoBytes(7, grafo)...)
	opset := campoVarint(2, 13)
	modelo = append(modelo, campoBytes(8, opset)...)
	return modelo
}

func TestPuertaYEjecucion(t *testing.T) {
	datos := modeloPrueba()
	suma := sha256.Sum256(datos)
	man := Manifiesto{SHA256: hex.EncodeToString(suma[:]), Firma: "firma-casa",
		MaxBytes: 1 << 20, MaxNodos: 100, MaxElementos: 10000,
		OpsPermitidos: []string{"MatMul", "Add", "Relu"}, ExigirFirma: true}
	inf := Verificar(datos, man)
	if !inf.Aprobado {
		t.Fatalf("puerta debió aprobar: %v", inf.Motivos)
	}
	// hash alterado
	manMalo := man
	manMalo.SHA256 = "00"
	if Verificar(datos, manMalo).Aprobado {
		t.Fatal("hash malo debió rechazar")
	}
	// op no permitido
	manOps := man
	manOps.OpsPermitidos = []string{"MatMul"}
	if Verificar(datos, manOps).Aprobado {
		t.Fatal("op fuera de lista debió rechazar")
	}
	// sin firma
	manSin := man
	manSin.Firma = ""
	if Verificar(datos, manSin).Aprobado {
		t.Fatal("sin firma debió rechazar")
	}
	// ejecución: x=[2,3] -> [2, -3]+[0.5,0.5]=[2.5,-2.5] -> Relu [2.5,0]
	salida, err := Ejecutar(datos, map[string]Tensor{"x": {Forma: []int{1, 2}, Datos: []float32{2, 3}}})
	if err != nil {
		t.Fatal(err)
	}
	y := salida["y"]
	if len(y.Datos) != 2 || math.Abs(float64(y.Datos[0]-2.5)) > 1e-6 || y.Datos[1] != 0 {
		t.Fatalf("y=%v esperado [2.5 0]", y.Datos)
	}
	if _, err := Parsear([]byte("no es onnx")); err == nil {
		t.Fatal("basura debió fallar")
	}
	t.Logf("ops=%v nodos=%d y=%v", inf.Ops, inf.Nodos, y.Datos)
}
