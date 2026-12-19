package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/tools"
)

// Prueba máxima de datos (2) en la ruta heavy CSV: 0,1×0,1 exacto,
// total es-CO agrupado y filas de datos sin contar encabezado.
func TestHeavyCSVDecimalExacto(t *testing.T) {
	p := filepath.Join(t.TempDir(), "decimales.csv")
	csv := "Lote,Kilos,Precio\n" +
		"Norte,\"0,1\",\"0,1\"\n" +
		"Norte,\"0,1\",\"0,1\"\n" +
		"Sur,\"0,1\",\"0,1\"\n" +
		"\n" // fila vacía: no es dato
	if err := os.WriteFile(p, []byte(csv), 0o600); err != nil {
		t.Fatal(err)
	}
	ev, err := csvEvidence(p, "¿Cuánto suma kilos por precio del lote Norte y cuál es el líder por lote?")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"3 filas de datos (sin contar encabezado)",
		"Kilos×Precio recalculado: suma 0,03",
		"Norte=0,02 (2 filas)", // líder exacto
		"suma Kilos=0,2",       // filtro Norte exacto, no 0,20000000000000004
	} {
		if !strings.Contains(ev, want) {
			t.Errorf("evidencia sin %q:\n%s", want, ev)
		}
	}
	if strings.Contains(ev, "0,300000") || strings.Contains(ev, "0.03") {
		t.Errorf("float sucio en la evidencia:\n%s", ev)
	}
}

// Prueba máxima de datos (1) en heavy CSV: con más de 300 grupos
// el líder se declara no verificable; no se afirma con los
// primeros 300 ni desaparece en silencio.
func TestHeavyCSVLiderDesbordeDeclarado(t *testing.T) {
	p := filepath.Join(t.TempDir(), "muchas.csv")
	var b strings.Builder
	b.WriteString("ciudad,kilos\n")
	for i := 0; i < 301; i++ {
		fmt.Fprintf(&b, "ciudad-%d,1\n", i)
	}
	if err := os.WriteFile(p, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	ev, err := csvEvidence(p, "¿Cuál es el líder en kilos por ciudad?")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ev, "Líder por ciudad no verificable") {
		t.Fatalf("desborde de líder no declarado:\n%s", ev)
	}
	if strings.Contains(ev, "Suma de kilos por ciudad (líderes)") {
		t.Fatalf("líder afirmado con desborde:\n%s", ev)
	}
	if !strings.Contains(ev, "301 filas de datos (sin contar encabezado)") {
		t.Fatalf("filas de datos mal contadas:\n%s", ev)
	}
}

// Prueba máxima de datos (2) en la ruta datos (datatable): la suma
// sale exacta es-CO y el conteo dice filas de datos.
func TestDataAnswerSumaExacta(t *testing.T) {
	p := filepath.Join(t.TempDir(), "ventas.csv")
	csv := "lote,monto\nNorte,\"0,1\"\nNorte,\"0,1\"\nSur,\"0,1\"\n"
	if err := os.WriteFile(p, []byte(csv), 0o600); err != nil {
		t.Fatal(err)
	}
	a := officeTestAgent(t)
	fakeNaturalModel(t, a)
	fakeNaturalModel(t, a)
	rep, ok := a.dataAnswer("suma monto en " + p)
	if !ok || !strings.Contains(rep.Text, "suma de monto = 0,3") ||
		!strings.Contains(rep.Text, "3 filas de datos sin contar encabezado") {
		t.Fatalf("suma datos no exacta: ok=%v\n%s", ok, rep.Text)
	}
	rep, ok = a.dataAnswer("suma monto por lote en " + p)
	if !ok || !strings.Contains(rep.Text, "Norte | 0,2") {
		t.Fatalf("agrupación datos no exacta: ok=%v\n%s", ok, rep.Text)
	}
}

// Prueba máxima de datos (3): ayuda, herramientas y status citan
// el conteo honesto real (nombradas vs entradas), calculado del
// catálogo — el mismo que fija el README.
func TestAyudaYStatusConteoHerramientas(t *testing.T) {
	c := tools.ToolCounts()
	if c.Named != c.Entries-1+c.Master-c.Overlaps || c.Named <= c.Entries {
		t.Fatalf("conteo inconsistente: %+v", c)
	}
	wantES := fmt.Sprintf("%d herramientas nombradas invocables (%d entradas", c.Named, c.Entries)
	a := officeTestAgent(t)
	fakeNaturalModel(t, a)
	if st := a.detailedStatus("es"); !strings.Contains(st, wantES) {
		t.Fatalf("status sin conteo honesto %q:\n%s", wantES, st)
	}
	hrep, err := a.Answer("herramientas", false)
	if err != nil || !strings.Contains(hrep.Text, wantES) {
		t.Fatalf("lista de herramientas sin conteo honesto %q: err=%v\n%s", wantES, err, hrep.Text)
	}
	rep, ok := a.swarmAnswer("/help", false)
	if !ok || !strings.Contains(rep.Text, wantES) {
		t.Fatalf("ayuda sin conteo honesto %q: ok=%v\n%s", wantES, ok, rep.Text)
	}
}
