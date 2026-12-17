package toolcontract

import (
	"context"
	"testing"
)

func dosisTool() Tool {
	return Tool{
		Contract: Contract{Name: "dosis-fertilizante", Aliases: []string{"dosis"},
			Capabilities: []string{"calcular"}, Permission: PermLibre, Idempotent: true, DryRun: true,
			Inputs:  []Field{{Name: "area", Type: "numero", Unit: "ha", Required: true}, {Name: "dosis", Type: "numero", Unit: "kg/ha", Required: true}},
			Outputs: []Field{{Name: "kilos", Type: "numero", Unit: "kg", Required: true}}},
		Run: func(ctx context.Context, in map[string]any) (map[string]any, error) {
			return map[string]any{"kilos": in["area"].(float64) * in["dosis"].(float64)}, nil
		},
	}
}

func TestRegistroYEjecucion(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(dosisTool()); err != nil {
		t.Fatal(err)
	}
	out, err := r.Execute(context.Background(), "dosis", map[string]any{"area": 3.0, "dosis": 260.0}, Options{})
	if err != nil || out["kilos"] != 780.0 {
		t.Fatalf("out=%v err=%v", out, err)
	}
	if _, err := r.Execute(context.Background(), "dosis", map[string]any{"area": 3.0}, Options{}); err == nil {
		t.Fatal("slot faltante debe fallar")
	}
}

func TestSolapeYSecreto(t *testing.T) {
	r := NewRegistry()
	_ = r.Register(dosisTool())
	if err := r.Register(dosisTool()); err == nil {
		t.Fatal("solape debe rechazarse")
	}
	bad := dosisTool()
	bad.Contract.Name = "leer-claves"
	bad.Contract.Aliases = nil
	bad.Contract.Capabilities = []string{"secreto"}
	if err := r.Register(bad); err == nil {
		t.Fatal("capacidad secreto debe rechazarse")
	}
	bad2 := dosisTool()
	bad2.Contract.Name = "borrar-todo"
	bad2.Contract.Aliases = nil
	bad2.Contract.Capabilities = []string{"borrar"}
	if err := r.Register(bad2); err == nil {
		t.Fatal("borrar con permiso libre debe rechazarse")
	}
}

func TestConfirmacionDryRunIdempotencia(t *testing.T) {
	calls := 0
	tool := Tool{Contract: Contract{Name: "enviar-correo", Capabilities: []string{"enviar"},
		Permission: PermConfirmar, Idempotent: true, DryRun: true,
		Outputs: []Field{{Name: "enviado", Type: "bool", Required: true}}},
		Run: func(ctx context.Context, in map[string]any) (map[string]any, error) {
			calls++
			return map[string]any{"enviado": true}, nil
		}}
	r := NewRegistry()
	if err := r.Register(tool); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Execute(context.Background(), "enviar-correo", nil, Options{}); err == nil {
		t.Fatal("sin confirmacion debe fallar")
	}
	out, _ := r.Execute(context.Background(), "enviar-correo", nil, Options{DryRun: true})
	if out["dry_run"] != true || calls != 0 {
		t.Fatalf("dry-run no debe ejecutar: %v calls=%d", out, calls)
	}
	_, _ = r.Execute(context.Background(), "enviar-correo", nil, Options{Confirmed: true, IdempotencyKey: "k1"})
	_, _ = r.Execute(context.Background(), "enviar-correo", nil, Options{Confirmed: true, IdempotencyKey: "k1"})
	if calls != 1 {
		t.Fatalf("idempotencia: calls=%d", calls)
	}
}

func TestLegacyYClaveValor(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(AdaptLegacy("eco", func(s string) (string, error) { return "eco:" + s, nil })); err != nil {
		t.Fatal(err)
	}
	out, err := r.Execute(context.Background(), "eco", map[string]any{"datos": "hola"}, Options{})
	if err != nil || out["texto"] != "eco:hola" {
		t.Fatalf("%v %v", out, err)
	}
	kv := ParsearClaveValor("area=2,5; cultivo=cafe; precio=180.000")
	if kv["area"] != 2.5 || kv["cultivo"] != "cafe" || kv["precio"] != 180000.0 {
		t.Fatalf("kv=%v", kv)
	}
}
