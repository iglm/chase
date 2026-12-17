package extensiones

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestValidar(t *testing.T) {
	datos := []byte("flujo de ejemplo")
	sum := sha256.Sum256(datos)
	bueno := Manifiesto{"riego-por-umbral", "1.0.0", "Editorial Tabares Franco",
		[]string{"leer-notas"}, hex.EncodeToString(sum[:])}
	if errs := Validar(bueno); len(errs) != 0 {
		t.Fatalf("manifiesto bueno rechazado: %v", errs)
	}
	if !VerificarHash(datos, bueno.SHA256) || VerificarHash([]byte("otro"), bueno.SHA256) {
		t.Fatal("verificación de hash")
	}
	malo := Manifiesto{"", "v1", "", []string{"root"}, "xyz"}
	if errs := Validar(malo); len(errs) < 4 {
		t.Fatalf("manifiesto malo aceptado: %v", errs)
	}
	if RiesgoAlto(bueno) || !RiesgoAlto(Manifiesto{Permisos: []string{"gastar"}}) {
		t.Fatal("riesgo alto mal clasificado")
	}
}
