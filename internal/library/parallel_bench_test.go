package library

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// BenchmarkScanMuchosDocumentos mide el escaneo de una carpeta con
// 60 documentos de texto (auditoría de goroutines 2026-12-19):
// la extracción y la huella no deben hacer fila india.
func BenchmarkScanMuchosDocumentos(b *testing.B) {
	dir := b.TempDir()
	para := strings.Repeat("El café de Sevilla Valle del Cauca necesita fertilización balanceada y sombra regulada para producir bien. ", 40)
	for i := 0; i < 60; i++ {
		var body strings.Builder
		for p := 0; p < 30; p++ {
			fmt.Fprintf(&body, "Documento %d párrafo %d. %s\n\n", i, p, para)
		}
		name := filepath.Join(dir, fmt.Sprintf("doc-%02d.md", i))
		if err := os.WriteFile(name, []byte(body.String()), 0o600); err != nil {
			b.Fatal(err)
		}
	}
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		lib, _, err := Scan(dir)
		if err != nil {
			b.Fatal(err)
		}
		if len(lib.Documents) != 60 {
			b.Fatalf("documentos = %d, quiero 60", len(lib.Documents))
		}
	}
}
