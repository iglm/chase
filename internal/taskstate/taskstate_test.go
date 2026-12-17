package taskstate

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSeguimientoTrasReapertura(t *testing.T) {
	path := filepath.Join(t.TempDir(), "estado.jsonl")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	msgs := []Message{
		{Role: "user", Text: "Tengo 2 hectáreas de café, dosis 260 kg/ha, sacos de 50 kg a 180.000 pesos por saco"},
		{Role: "assistant", Text: "Serían 99 hectáreas"}, // no debe promoverse
		{Role: "user", Text: "Ahora son 3 hectáreas"},
	}
	if err := s.Reconstruct("t1", msgs); err != nil {
		t.Fatal(err)
	}
	area, _ := s.GetFact("t1", "area")
	dosis, _ := s.GetFact("t1", "dosis")
	saco, _ := s.GetFact("t1", "saco")
	precio, _ := s.GetFact("t1", "precio_saco")
	kilos, sacos, total := PlanSacos(area.Number, dosis.Number, saco.Number, precio.Number)
	if kilos != 780 || sacos != 16 || total != 2880000 {
		t.Fatalf("kilos=%v sacos=%d total=%v; quiero 780/16/2880000", kilos, sacos, total)
	}
	if err := s.AddNode("t1", "calcular", nil); err != nil {
		t.Fatal(err)
	}
	if err := s.AddNode("t1", "comprar", []string{"calcular"}); err != nil {
		t.Fatal(err)
	}
	_ = s.SetNodeState("t1", "calcular", "done", "")
	_ = s.SetNodeState("t1", "comprar", "running", "16 sacos")
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	// reapertura: estado y checkpoint intactos, running vuelve a pending
	s2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	area2, _ := s2.GetFact("t1", "area")
	if area2.Number != 3 {
		t.Fatalf("area tras reapertura=%v", area2.Number)
	}
	ready := s2.Ready("t1")
	if len(ready) != 1 || ready[0] != "comprar" || s2.NodeCheckpoint("t1", "comprar") != "16 sacos" {
		t.Fatalf("ready=%v checkpoint=%q", ready, s2.NodeCheckpoint("t1", "comprar"))
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0600 {
		t.Fatalf("permisos=%v, quiero 0600", info.Mode().Perm())
	}
}

func TestUnidadObligatoriaEInvalidacion(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "e.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.SetFact("t", "x", Value{Kind: "numero", Number: 5}, "msg-0"); err == nil {
		t.Fatal("numero sin unidad debe rechazarse")
	}
	_ = s.SetFact("t", "area", Num(2, "ha"), "msg-0")
	_ = s.SetDerived("t", "kilos", "area*260", []string{"area"}, Num(520, "kg"))
	if s.IsStale("t", "kilos") {
		t.Fatal("recien derivado no esta obsoleto")
	}
	_ = s.SetFact("t", "area", Num(3, "ha"), "msg-1")
	if !s.IsStale("t", "kilos") {
		t.Fatal("cambiar el hecho debe invalidar el derivado")
	}
}
