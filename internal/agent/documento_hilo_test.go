package agent

import (
	"fmt"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/session"
)

// Fallo real 2026-12-17: Excel ancho volcó estadísticas por columna
// y luego Chase dijo no tener contexto sobre Lucas Mateo.
func TestDocumentoHiloIdentidadSinVolcado(t *testing.T) {
	a := &Agent{Sessions: session.New(""), Limits: budget.Default(), Ledger: budget.NewLedger(t.TempDir() + "/l.jsonl")}
	var b strings.Builder
	b.WriteString("nombre,distrito,indicador")
	for i := 4; i <= 28; i++ {
		fmt.Fprintf(&b, ",col%d", i)
	}
	b.WriteString("\nLucas Mateo Tabares Franco,Rio Pijao Morro Azul,avanza 95 hectareas")
	for i := 4; i <= 28; i++ {
		fmt.Fprintf(&b, ",%d.5", i)
	}
	b.WriteString("\nOtro Nombre,Distrito X,sin novedad")
	for i := 4; i <= 28; i++ {
		b.WriteString(",1")
	}
	b.WriteString("\n")
	rep, err := a.AnswerDocumentInSession("telegram:9", "indicadores.csv", []byte(b.String()), "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rep.Text, "valores numéricos") || strings.Contains(rep.Text, "promedio") {
		t.Fatalf("volcado de estadísticas:\n%s", rep.Text)
	}
	if lines := strings.Count(rep.Text, "\n") + 1; lines > 16 {
		t.Fatalf("resumen demasiado largo: %d líneas\n%s", lines, rep.Text)
	}
	sess := a.Sessions.Get("telegram:9")
	for _, q := range []string{"¿qué dice de Lucas Mateo?", "¿y de Luca Mateo, cómo va?"} {
		rep2, ok := a.documentAnswer(q, false, sess)
		if !ok {
			t.Fatalf("seguimiento no resolvió: %s", q)
		}
		if !strings.Contains(rep2.Text, "Lucas Mateo Tabares Franco") || !strings.Contains(rep2.Text, "95 hectareas") {
			t.Fatalf("sin evidencia del documento para %q:\n%s", q, rep2.Text)
		}
		if strings.Contains(normLow(rep2.Text), "no tengo contexto") || strings.Contains(normLow(rep2.Text), "no tengo herramientas") {
			t.Fatalf("evasiva prohibida:\n%s", rep2.Text)
		}
	}
	if ownerName() != "Lucas Mateo Tabares Franco" {
		t.Fatalf("identidad dueño: %s", ownerName())
	}
}
