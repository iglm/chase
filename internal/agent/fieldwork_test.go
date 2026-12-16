package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Datos 100% sintéticos: ningún dato real entra en pruebas.
func TestFieldworkAnswerSynthetic(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "fincas.csv"),
		[]byte("codigo_finca;finca;productor;vereda;area_cafe\n1000000001;Finca Demo;Productor Demo;Vereda Demo;2,5\n"), 0600)
	os.WriteFile(filepath.Join(dir, "programacion.csv"),
		[]byte("fecha;codigo_finca;objetivo;vf_realizada;vereda;area_renovada\n2026-12-01;1000000001;VF-POT;S;Vereda Demo;1,2\n"), 0600)
	os.WriteFile(filepath.Join(dir, "viaticos.json"),
		[]byte(`{"valor_dia":10000,"km_por_lugar":{"Vereda Demo":25}}`), 0600)
	a := &Agent{}
	for msg, want := range map[string]string{
		"estado de campo en " + dir:             "1 fincas",
		"programación de visitas en " + dir: "1 realizadas (S)",
		"viáticos en " + dir:                "1 días pagables, 25 km",
		"finca 1000000001 en " + dir:        "Finca Demo",
		"busca finca Finca Demo en " + dir:  "1000000001",
		"pendientes de campo en " + dir:     "Seguimientos",
	} {
		rep, ok := a.fieldworkAnswer(msg)
		if !ok || rep.Route != "fieldwork" || !strings.Contains(rep.Text, want) {
			t.Fatalf("%q -> ok=%v route=%q text=%q, want %q", msg, ok, rep.Route, rep.Text, want)
		}
	}
	rep, ok := a.fieldworkAnswer("viáticos")
	if !ok || !strings.Contains(rep.Text, "carpeta autorizada") {
		t.Fatalf("sin ruta debe explicar uso: ok=%v %q", ok, rep.Text)
	}
	if _, ok := a.fieldworkAnswer("cuéntame un chiste"); ok {
		t.Fatal("no debe secuestrar conversación general")
	}
}
