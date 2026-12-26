package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// M-626/M-627: las variantes reales de consulta de progreso son
// formales; la conversación normal no se secuestra.
func TestConsultaProgresoDescargaVariantes(t *testing.T) {
	for _, q := range []string{"como vam", "como va", "¿cómo va la descarga?", "cuanto falta", "ya termino", "ya descargaste", "descarga los auxiliares locales"} {
		if !esOrdenFormalModeloLocal(q) {
			t.Fatalf("%q debería ser orden formal de modelo local", q)
		}
	}
	for _, q := range []string{"como vas tu", "ok", "hola"} {
		if esOrdenFormalModeloLocal(q) {
			t.Fatalf("%q no debería ser orden formal", q)
		}
	}
}

func TestProgresoDescargaTextoRealYVencido(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CHASE_LOCAL_MODEL_DIR", dir)
	now := time.Now()
	writeDownloadStateAt(dir, "descargando modelo Granite", "Granite", 250<<20, 1000<<20, "", now.Add(-100*time.Second), now)
	txt := textoProgresoDescarga()
	for _, want := range []string{"25%", "MB/s", "faltan", "actualizado hace"} {
		if !strings.Contains(txt, want) {
			t.Fatalf("progreso sin %q: %s", want, txt)
		}
	}
	// Estado vencido: declara, no afirma que sigue bajando.
	writeDownloadStateAt(dir, "descargando modelo Granite", "Granite", 250<<20, 1000<<20, "", now.Add(-20*time.Minute), now.Add(-10*time.Minute))
	txt = textoProgresoDescarga()
	if !strings.Contains(txt, "no afirmo que siga bajando") {
		t.Fatalf("estado vencido no declarado: %s", txt)
	}
	// Atómico: JSON válido y sin temporal residual.
	if _, err := os.Stat(filepath.Join(dir, "descarga-estado.json.tmp")); !os.IsNotExist(err) {
		t.Fatalf("quedó temporal de estado: %v", err)
	}
	if _, ok := readDownloadState(dir); !ok {
		t.Fatal("estado atómico no se lee")
	}
}

func TestProgresoDescargaRespaldoPart(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CHASE_LOCAL_MODEL_DIR", dir)
	part := filepath.Join(dir, "modelo.gguf.part")
	if err := os.WriteFile(part, make([]byte, 42<<20), 0o600); err != nil {
		t.Fatal(err)
	}
	txt := textoProgresoDescarga()
	if !strings.Contains(txt, "recuperado del archivo parcial") || !strings.Contains(txt, "42 MB") {
		t.Fatalf("respaldo .part no declarado con MB reales: %s", txt)
	}
	// .part viejo no se disfraza de descarga viva.
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(part, old, old); err != nil {
		t.Fatal(err)
	}
	if txt := textoProgresoDescarga(); !strings.Contains(txt, "No hay descarga") {
		t.Fatalf(".part viejo disfrazado: %s", txt)
	}
}

func TestFilitaDescargaDuplicadaYPlazo(t *testing.T) {
	if filitaTimeoutPara(filitaJob{Descarga: true}) != 6*time.Hour {
		t.Fatal("la descarga debe tener plazo propio de 6 horas")
	}
	if filitaTimeoutPara(filitaJob{}) != filitaTimeout() {
		t.Fatal("el resto conserva el plazo general")
	}
	dir := t.TempDir()
	t.Setenv("CHASE_LOCAL_MODEL_DIR", dir)
	writeDownloadStateAt(dir, "descargando modelo Granite", "Granite", 10<<20, 100<<20, "", time.Now(), time.Now())
	a := &Agent{}
	// Segunda instalación con descarga fresca: progreso, no otra.
	txt := a.doInstallLocalModel()
	if !strings.Contains(txt, "no arranco otra") || !strings.Contains(txt, "10%") {
		t.Fatalf("duplicada no respondió con progreso: %s", txt)
	}
}
