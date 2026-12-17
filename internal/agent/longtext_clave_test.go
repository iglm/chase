package agent

import (
	"strings"
	"testing"
)

// Texto largo con la clave al finalísimo: el resumen de una
// frase y la clave salen deterministas extractivos, 0 tokens,
// sin que ningún trozo pueda fallar ni perder el cierre.
func TestTextoLargoClaveFinalYUnaFrase(t *testing.T) {
	para := "El café pergamino seco del distrito se vende por carga de 125 kilos y el precio depende de la calidad del grano cosechado en cada finca. "
	var b strings.Builder
	b.WriteString("Resume en una frase y dime la clave final de este texto:\n\n")
	for i := 0; i < 30; i++ { // ~4.300 runas de cuerpo por vuelta... total > 4500 seguro
		b.WriteString(strings.Repeat(para, 4))
		b.WriteString("\n\n")
	}
	b.WriteString("La clave final es MORRO-AZUL-42.")
	msg := b.String()
	if len([]rune(msg)) <= longTextRunes {
		t.Fatalf("fixture corto: %d runas", len([]rune(msg)))
	}
	a := &Agent{} // sin modelo: no debe necesitarlo
	rep, err := a.Answer(msg, false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Route != "longtext-extractive" || rep.Input+rep.Output != 0 {
		t.Fatalf("ruta/tokens: %+v", rep)
	}
	lines := strings.Split(strings.TrimSpace(rep.Text), "\n")
	if len(lines) < 2 { // puede seguir el pie de ruta de Answer
		t.Fatalf("respuesta debe ser resumen + clave, fue:\n%s", rep.Text)
	}
	summary := strings.TrimPrefix(lines[0], "Resumen en una frase: ")
	if summary == lines[0] || !strings.HasSuffix(summary, ".") ||
		strings.Count(summary, ". ") != 0 || !strings.Contains(summary, "café") {
		t.Fatalf("resumen no es una frase extractiva del texto: %q", lines[0])
	}
	if lines[1] != "Clave final: MORRO-AZUL-42" {
		t.Fatalf("clave final perdida: %q", lines[1])
	}
	// Determinista: misma entrada, misma salida exacta.
	rep2, _ := a.Answer(msg, false)
	if rep2.Text != rep.Text {
		t.Fatalf("no determinista:\n%s\n---\n%s", rep.Text, rep2.Text)
	}
	// Instrucción al final del pegado también se recupera.
	tail := strings.TrimPrefix(msg, "Resume en una frase y dime la clave final de este texto:\n\n") +
		"\nResume en una frase y dime la clave final."
	rep3, _ := a.Answer(tail, false)
	if !strings.Contains(rep3.Text, "Clave final: MORRO-AZUL-42") ||
		!strings.HasPrefix(rep3.Text, "Resumen en una frase: ") {
		t.Fatalf("instrucción al final: %s", rep3.Text)
	}
}

func TestFinalKeyInUltimaGana(t *testing.T) {
	body := "La clave inicial es VIEJA-1. Mucho texto en el medio. La clave final es MORRO-AZUL-42."
	if key, ok := finalKeyIn(body); !ok || key != "MORRO-AZUL-42" {
		t.Fatalf("clave: %q %v", key, ok)
	}
	if key, ok := finalKeyIn("cierre con token suelto MORRO-AZUL-42 al final"); !ok || key != "MORRO-AZUL-42" {
		t.Fatalf("token suelto: %q %v", key, ok)
	}
	// El respaldo extractivo completo también conserva la clave.
	chunks := chunkLongText(strings.Repeat("El grano de café se seca al sol en la marquesina de la finca. ", 200) +
		"La clave final es MORRO-AZUL-42.")
	if out := extractiveSummary(chunks); !strings.Contains(out, "MORRO-AZUL-42") {
		t.Fatalf("extractivo perdió la clave:\n%s", out)
	}
}
