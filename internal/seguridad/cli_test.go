package seguridad

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCLIPlanYAuditoriaCadena(t *testing.T) {
	dir := t.TempDir()
	plan := Plan{
		Objetivo:           "organizar documentos",
		AlcanceRutas:       []string{dir},
		AccionesPermitidas: []string{"leer"},
		AprobadoPor:        "operador",
		Vence:              time.Now().Add(time.Hour),
	}
	datos, _ := json.Marshal(plan)
	planPath := filepath.Join(dir, "plan.json")
	if err := os.WriteFile(planPath, datos, 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := Run([]string{"plan", planPath, "leer", filepath.Join(dir, "a.txt")})
	if err != nil || !strings.Contains(out, "dentro del alcance") {
		t.Fatalf("plan válido: out=%q err=%v", out, err)
	}
	if _, err := Run([]string{"plan", planPath, "borrar", filepath.Join(dir, "a.txt")}); err == nil {
		t.Fatal("debió rechazar acción no aprobada")
	}
	if _, err := Run([]string{"plan", planPath, "leer", "/etc/passwd"}); err == nil {
		t.Fatal("debió rechazar ruta fuera de alcance")
	}

	var aud AuditoriaCadena
	aud.Anotar("leer", "a.txt", time.Now())
	datos, _ = json.Marshal(aud)
	audPath := filepath.Join(dir, "auditoria.json")
	if err := os.WriteFile(audPath, datos, 0o600); err != nil {
		t.Fatal(err)
	}
	out, err = Run([]string{"auditoria", audPath})
	if err != nil || !strings.Contains(out, "íntegra") {
		t.Fatalf("auditoría válida: out=%q err=%v", out, err)
	}
	aud.Entradas[0].Detalle = "alterado"
	datos, _ = json.Marshal(aud)
	if err := os.WriteFile(audPath, datos, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Run([]string{"auditoria", audPath}); err == nil {
		t.Fatal("debió detectar auditoría alterada")
	}
}

func TestRutaEnAlcanceBloqueaEnlaceSimbolico(t *testing.T) {
	dir := t.TempDir()
	fuera := t.TempDir()
	enlace := filepath.Join(dir, "salida")
	if err := os.Symlink(fuera, enlace); err != nil {
		t.Skipf("sin enlaces simbólicos: %v", err)
	}
	if RutaEnAlcance(filepath.Join(enlace, "secreto.txt"), []string{dir}) {
		t.Fatal("un enlace simbólico dentro del alcance no debe abrir carpetas de fuera")
	}
	if !RutaEnAlcance(filepath.Join(dir, "normal.txt"), []string{dir}) {
		t.Fatal("ruta normal dentro del alcance debió pasar")
	}
}
