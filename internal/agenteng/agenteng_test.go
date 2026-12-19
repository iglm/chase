package agenteng

import (
	"strings"
	"testing"
)

func TestPlanContextSmallestHighSignal(t *testing.T) {
	items := []ContextItem{
		{ID: "orden", Text: "Orden del dueño", Signal: 0.1, Pinned: true},
		{ID: "util", Text: strings.Repeat("dato útil ", 10), Signal: 1},
		{ID: "ruido", Text: strings.Repeat("ruido largo sin señal ", 100), Signal: 0.01},
	}
	plan := PlanContext(items, 60)
	ids := map[string]bool{}
	for _, k := range plan.Kept {
		ids[k.ID] = true
	}
	if !ids["orden"] || !ids["util"] || ids["ruido"] {
		t.Fatalf("plan inesperado: kept=%v dropped=%v", ids, plan.Dropped)
	}
	if len(plan.Dropped) != 1 || plan.Dropped[0] != "ruido" {
		t.Fatalf("lo descartado debe nombrarse: %v", plan.Dropped)
	}
}

func TestFilterBeforeModelAndToolIndex(t *testing.T) {
	rows := []string{"café precio hoy", "clima Sevilla", "café broca manejo", "fútbol"}
	kept, filtered := FilterBeforeModel(rows, []string{"café"}, 10)
	if len(kept) != 2 || filtered != 2 {
		t.Fatalf("filtro en código falló: %v filtradas=%d", kept, filtered)
	}
	cards := []ToolCard{{Name: "buscar", Summary: "busca en la web con origen y fecha", Full: "contrato completo"}}
	if !strings.Contains(ToolIndex(cards), "buscar") {
		t.Fatal("índice corto no renderiza")
	}
	if full, ok := OpenTool(cards, "buscar"); !ok || full == "" {
		t.Fatal("apertura bajo demanda falló")
	}
	if problems := LintTools([]ToolCard{{Name: "x", Summary: "hace cosas", Full: strings.Repeat("palabra ", 2000)}}); len(problems) == 0 {
		t.Fatal("lint debió señalar herramienta vaga y cara")
	}
}

func TestMemoryCheckpointContainmentPartition(t *testing.T) {
	dir := t.TempDir()
	m, err := LoadMemory(dir + "/mem.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Set("finca", "Sevilla, Valle"); err != nil {
		t.Fatal(err)
	}
	m2, _ := LoadMemory(dir + "/mem.json")
	if !strings.Contains(m2.Compact(5), "Sevilla") {
		t.Fatal("memoria estructurada no volvió")
	}
	cp := Checkpoint{Goal: "publicar", Done: []string{"probar"}, Next: "etiquetar", Proof: map[string]string{"probar": "go test ok"}}
	if err := SaveCheckpoint(dir+"/cp.json", cp); err != nil {
		t.Fatal(err)
	}
	back, err := LoadCheckpoint(dir + "/cp.json")
	if err != nil || back.Next != "etiquetar" {
		t.Fatalf("checkpoint no reanudó: %+v %v", back, err)
	}
	c := Containment{AllowedTools: []string{"leer"}, TokenBudget: 100, WriteDirs: []string{"/tmp/ok"}}
	if ok, _ := c.Allows("borrar", 0, ""); ok {
		t.Fatal("contención dejó pasar herramienta no permitida")
	}
	if ok, _ := c.Allows("leer", 200, ""); ok {
		t.Fatal("contención dejó pasar presupuesto agotado")
	}
	if p := PlanPartition([]string{"solo"}, "a", "b"); p.WorthIt {
		t.Fatal("una pieza no merece enjambre")
	}
	if p := PlanPartition([]string{"a", "b"}, "mismo", "mismo"); p.WorthIt {
		t.Fatal("productor no se aprueba a sí mismo")
	}
	if p := PlanPartition([]string{"a", "b"}, "dueno", "verificador"); !p.WorthIt {
		t.Fatal("partición real debió valer la pena")
	}
}
