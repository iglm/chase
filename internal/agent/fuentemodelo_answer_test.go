package agent

import (
	"strings"
	"testing"
)

// M-386: escoger fuente o automático y la capa agéntica también
// en palabras normales, sin descargar ningún modelo real.
func TestFuentesModeloEnChat(t *testing.T) {
	a := fakeLocalModel(t, 8)
	rep, err := a.Answer("fuentes de modelo", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, quiere := range []string{"Hugging Face", "Ollama", "Automático", "API remota"} {
		if !strings.Contains(rep.Text, quiere) {
			t.Fatalf("fuentes de modelo debe mencionar %q: %s", quiere, rep.Text)
		}
	}
	rep, err = a.Answer("modelo automático", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "Modo automático") ||
		!strings.Contains(rep.Text, "8.0 GB de RAM") {
		t.Fatalf("el automático debe explicar según el equipo: %s", rep.Text)
	}
	rep, err = a.Answer("capa agéntica", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "sin tool-calling") ||
		!strings.Contains(rep.Text, "lista blanca") {
		t.Fatalf("la capa agéntica debe explicarse completa: %s", rep.Text)
	}
	// Plan propuesto en texto por un modelo pelado: Go ejecuta
	// contra el catálogo cerrado y verifica la evidencia.
	rep, err = a.Answer(`plan agentico: {"objetivo":"convertir","pasos":[{"herramienta":"calcular","args":{"expresion":"2 cargas a kilos"}}]}`, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "verificación posterior") {
		t.Fatalf("el plan agéntico debe ejecutarse y verificarse: %s", rep.Text)
	}
	// Herramienta fuera de lista blanca: rechazada antes de correr.
	rep, err = a.Answer(`plan agentico: {"pasos":[{"herramienta":"shell_libre","args":{}}]}`, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "lista blanca") {
		t.Fatalf("fuera de lista blanca debe rechazarse: %s", rep.Text)
	}
	// Elegir fuente desde el asistente: Hugging Face sin
	// confirmación no descarga, automático explica.
	if msg := a.ElegirFuenteModelo("automatico", "", "", false); !strings.Contains(msg, "Modo automático") {
		t.Fatalf("elegir automático debe explicar: %s", msg)
	}
	if msg := a.ElegirFuenteModelo("inventada", "", "", false); !strings.Contains(msg, "no reconocida") {
		t.Fatalf("fuente inventada debe rechazarse: %s", msg)
	}
	estado := a.FuentesModeloEstado()
	if _, ok := estado["automatico"]; !ok {
		t.Fatal("el estado para Desktop/ChaseOS debe traer el automático")
	}
}

// M2 (auditoría Gemini 2026-12-23, M-393): el repo y el archivo
// GGUF conservan sus mayúsculas tal como los escribió el usuario.
func TestHuggingFaceReConservaMayusculas(t *testing.T) {
	m := huggingFaceRe.FindStringSubmatch("descarga de Hugging Face Qwen/Qwen2.5-0.5B-Instruct-GGUF Qwen2.5-0.5B-Instruct-Q4_K_M.GGUF")
	if m == nil {
		t.Fatal("debe reconocer la frase de Hugging Face")
	}
	if m[1] != "Qwen/Qwen2.5-0.5B-Instruct-GGUF" {
		t.Fatalf("repo perdió mayúsculas: %q", m[1])
	}
	if m[2] != "Qwen2.5-0.5B-Instruct-Q4_K_M.GGUF" {
		t.Fatalf("archivo perdió mayúsculas: %q", m[2])
	}
}
