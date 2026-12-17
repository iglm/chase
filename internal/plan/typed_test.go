package plan

import (
	"strings"
	"testing"
)

func TestValidateTypedDAG(t *testing.T) {
	ok := []TypedNode{
		{ID: "a", Herramienta: "leer_csv", Args: map[string]string{"ruta": "costos.csv"}},
		{ID: "b", Herramienta: "sumar", DependsOn: []string{"a"}},
		{ID: "c", Herramienta: "modelo", DependsOn: []string{"b"}},
	}
	if err := ValidateTypedDAG(ok); err != nil {
		t.Fatal(err)
	}
	bad := [][]TypedNode{
		{{ID: "a", Herramienta: "x", DependsOn: []string{"b"}}, {ID: "b", Herramienta: "y", DependsOn: []string{"a"}}},
		{{ID: "a", Herramienta: "x"}, {ID: "a", Herramienta: "y"}},
		{{ID: "a", Herramienta: "x", DependsOn: []string{"zz"}}},
		{{ID: "a", Herramienta: "x", DependsOn: []string{"a"}}},
		{{ID: "", Herramienta: "x"}},
		{{ID: "a", Herramienta: ""}},
		{},
	}
	for i, nodes := range bad {
		if err := ValidateTypedDAG(nodes); err == nil {
			t.Fatalf("caso %d debió rechazarse", i)
		}
	}
}

func TestCreateTypedPersistenciaYReanudacionSinRepagar(t *testing.T) {
	s := store(t)
	p, err := s.CreateTyped("sumar costos y redactar", []TypedNode{
		{ID: "leer", Herramienta: "leer_csv", Args: map[string]string{"ruta": "costos.csv", "token": "token=secreto123"}},
		{ID: "sumar", Herramienta: "sumar", DependsOn: []string{"leer"}},
		{ID: "redactar", Herramienta: "modelo", DependsOn: []string{"sumar"}},
	}, 2000)
	if err != nil {
		t.Fatal(err)
	}
	if p.Pasos[0].ID != "leer" || p.Pasos[1].DependeDe[0] != 1 || p.Pasos[2].Ruta != RutaModelo {
		t.Fatalf("materialización tipada mal: %+v", p.Pasos)
	}
	if strings.Contains(p.Pasos[0].Args["token"], "secreto123") {
		t.Fatal("secreto en args persistido sin sanear")
	}
	corridos := map[string]int{}
	run := func(st Step) (string, bool) {
		corridos[st.ID]++
		return "evidencia " + st.ID, true
	}
	if _, _, err := s.ExecuteLocalBatch(run); err != nil {
		t.Fatal(err)
	}
	// Reinicio simulado: nuevo Store sobre el mismo archivo, un paso
	// quedó en_curso por el corte y debe volver a pendiente; los
	// hechos no se repagan.
	otro := New(s.Path)
	if err := otro.mutate(func(f *file) error {
		pl := activo(f)
		pl.Pasos[1].Estado = PasoEnCurso
		pl.Pasos[1].Output = ""
		pl.Pasos[1].Evidencia = ""
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	out, next, err := otro.Resume()
	if err != nil {
		t.Fatal(err)
	}
	if out.Pasos[0].Estado != PasoHecho || out.Pasos[1].Estado != PasoPendiente {
		t.Fatalf("reanudación mal: %+v", out.Pasos)
	}
	if next == nil || next.ID != "sumar" {
		t.Fatalf("siguiente exacto mal: %+v", next)
	}
	if _, _, err := otro.ExecuteLocalBatch(run); err != nil {
		t.Fatal(err)
	}
	if corridos["leer"] != 1 {
		t.Fatalf("paso hecho repagado tras reinicio: %v", corridos)
	}
}

func TestReplanSubgraphLocal(t *testing.T) {
	s := store(t)
	if _, err := s.CreateTyped("objetivo", []TypedNode{
		{ID: "a", Herramienta: "leer"},
		{ID: "b", Herramienta: "sumar", DependsOn: []string{"a"}},
		{ID: "c", Herramienta: "presentar", DependsOn: []string{"b"}},
		{ID: "d", Herramienta: "otra_rama"},
	}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.MarkDone(1, "leído 10 filas"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.MarkDone(4, "rama lista"); err != nil {
		t.Fatal(err)
	}
	// Reemplazo que depende del obsoleto: rechazado.
	if _, err := s.ReplanSubgraph("b", []TypedNode{{ID: "b2", Herramienta: "sumar2", DependsOn: []string{"b"}}}); err == nil {
		t.Fatal("depender del subgrafo obsoleto debió rechazarse")
	}
	out, err := s.ReplanSubgraph("b", []TypedNode{
		{ID: "b2", Herramienta: "sumar_corregido", DependsOn: []string{"a"}},
		{ID: "c2", Herramienta: "presentar", DependsOn: []string{"b2"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]Step{}
	for _, st := range out.Pasos {
		byID[st.ID] = st
	}
	if byID["a"].Estado != PasoHecho || byID["d"].Estado != PasoHecho {
		t.Fatal("el replanteo tocó pasos hechos ajenos")
	}
	if byID["b"].Estado != PasoObsoleto || byID["c"].Estado != PasoObsoleto {
		t.Fatalf("subgrafo fallido no obsoleto: %+v %+v", byID["b"], byID["c"])
	}
	if next := out.Next(); next == nil || next.ID != "b2" {
		t.Fatalf("siguiente tras replanteo mal: %+v", next)
	}
	if _, err := s.ReplanSubgraph("a", []TypedNode{{ID: "x", Herramienta: "y"}}); err == nil {
		t.Fatal("replantear un paso hecho debió rechazarse")
	}
}
