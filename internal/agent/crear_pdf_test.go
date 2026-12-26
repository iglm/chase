package agent

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestCrearPDFAnswerGeneraPDFRealYAdjunta(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("CHASE_OUTPUT_DIR", tmp)

	a := &Agent{Cerebro: tmp}
	spec := strings.Join([]string{
		"ARCHIVO: poco-vs-oppo.pdf",
		"TITULO: Poco X8 Pro Max vs Oppo Reno 7",
		"## Poco X8 Pro Max — ventajas",
		"- **Procesador más reciente** y potente",
		"- Batería de mayor capacidad",
		"## Comparación rápida",
		"| Criterio | Poco X8 Pro Max | Oppo Reno 7 |",
		"|---|---|---|",
		"| Rendimiento | Mejor | Correcto |",
		"| Batería | Mejor | Inferior |",
		"## Veredicto",
		"Compraría el Poco X8 Pro Max por rendimiento y autonomía.",
	}, "\n")

	out, code := a.crearPDFAnswer(spec)
	if code != "" {
		t.Fatalf("crearPDFAnswer falló: %s", code)
	}
	if !strings.Contains(out, "PDF real creado y adjunto") || !strings.Contains(out, "poco-vs-oppo.pdf") {
		t.Fatalf("salida inesperada: %q", out)
	}
	if len(a.pendingFiles) != 1 {
		t.Fatalf("esperaba 1 archivo adjunto, hay %d", len(a.pendingFiles))
	}
	rf := a.pendingFiles[0]
	if rf.Name != "poco-vs-oppo.pdf" {
		t.Fatalf("nombre inesperado: %q", rf.Name)
	}
	data, err := os.ReadFile(rf.Path)
	if err != nil {
		t.Fatalf("no se pudo leer el PDF generado: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Fatalf("el archivo no tiene cabecera PDF válida: %q", string(data[:min(16, len(data))]))
	}
	if len(data) < 400 {
		t.Fatalf("PDF demasiado pequeño: %d bytes", len(data))
	}
}

func TestCrearPDFAnswerSinContenidoFallaLimpio(t *testing.T) {
	a := &Agent{Cerebro: t.TempDir()}
	_, code := a.crearPDFAnswer("ARCHIVO: vacio.pdf\nTITULO: Nada")
	if !strings.HasPrefix(code, "INVALID_ARGS:") {
		t.Fatalf("esperaba INVALID_ARGS, recibí: %q", code)
	}
}

func TestNombreArchivoPDFSeguro(t *testing.T) {
	if got := nombreArchivoPDFSeguro("../../etc/passwd"); got != "passwd.pdf" {
		t.Fatalf("traversal no neutralizado: %q", got)
	}
	if got := nombreArchivoPDFSeguro("informe final"); got != "informe-final.pdf" {
		t.Fatalf("nombre inesperado: %q", got)
	}
}
