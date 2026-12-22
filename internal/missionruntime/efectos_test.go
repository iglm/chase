package missionruntime

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/iglm/chase/internal/efectos"
)

// Herramienta externa no idempotente: antes pasaba sin ledger ni
// registro; ahora el WAL impide duplicar tras timeout y el
// reintento devuelve el recibo guardado.
func TestExecuteToolExternaNoDuplicaTrasTimeout(t *testing.T) {
	ef, err := efectos.Open(filepath.Join(t.TempDir(), "efectos"), efectos.Options{})
	if err != nil {
		t.Fatal(err)
	}
	r := NewRuntime("mision-1", "manda el aviso", 100)
	r.Efectos = ef
	aplicados := map[string]bool{}
	r.Sondas = map[string]efectos.Sonda{
		"avisos.enviar": func(_ context.Context, e efectos.Efecto) (efectos.SondaResultado, error) {
			return efectos.SondaResultado{Presente: aplicados[e.ClaveIdempotencia], Autitativo: true, Evidencia: "registro falso"}, nil
		},
	}
	m := ToolManifest{
		ID: "avisos.enviar", Version: "1.0.0", Origin: OriginBuiltin,
		Summary: "Envía un aviso externo.", Purpose: "Avisar.", WhenToUse: "Cuando se pide avisar.",
		WhenNotToUse: "Para consultar.", Risk: 2, Permission: PermissionNone,
		Cost: CostEstimate{QuotaUnits: 1}, Timeout: 5 * time.Second,
		Idempotency: IdempotencyUnsafe, Parallelism: ParallelismSerial,
		Cache: CachePolicy{Kind: CacheNone}, Validation: ValidationSpec{Strict: true},
		EfectoExterno: true, TieneSonda: true, Irreversible: true,
	}
	if err := r.Registry.Register(m); err != nil {
		t.Fatal(err)
	}
	call := ToolCall{ToolID: "avisos.enviar", Args: json.RawMessage(`{"a":"x"}`), PasoID: "paso-aviso-1"}
	llamadas := 0
	fn := func() (string, error) {
		llamadas++
		key, _ := IdempotencyKey(m.ID, m.Version, call.Args)
		aplicados[key] = true
		return "", errors.New("timeout tras enviar")
	}
	out, ejecutado, err := r.ExecuteTool(call, fn)
	if err != nil || !ejecutado {
		t.Fatalf("la sonda debió confirmar: out=%q ejecutado=%v err=%v", out, ejecutado, err)
	}
	_, ejecutado, err = r.ExecuteTool(call, fn)
	if err != nil || ejecutado || llamadas != 1 {
		t.Fatalf("reintento no debe re-despachar: ejecutado=%v llamadas=%d err=%v", ejecutado, llamadas, err)
	}
}

// Efecto externo sin WAL: fallo cerrado, no se despacha.
// Irreversible sin sonda ni aprobación: la ficha ni se registra.
func TestExecuteToolExternaSinWALFallaCerrado(t *testing.T) {
	r := NewRuntime("mision-2", "x", 100)
	m := ToolManifest{
		ID: "avisos.enviar", Version: "1.0.0", Origin: OriginBuiltin,
		Summary: "Envía un aviso externo.", Purpose: "Avisar.", WhenToUse: "Cuando se pide avisar.",
		WhenNotToUse: "Para consultar.", Risk: 2, Permission: PermissionNone,
		Cost: CostEstimate{QuotaUnits: 1}, Timeout: 5 * time.Second,
		Idempotency: IdempotencyUnsafe, Parallelism: ParallelismSerial,
		Cache: CachePolicy{Kind: CacheNone}, Validation: ValidationSpec{Strict: true},
		EfectoExterno: true, TieneSonda: true, Irreversible: true,
	}
	if err := r.Registry.Register(m); err != nil {
		t.Fatal(err)
	}
	llamado := false
	_, _, err := r.ExecuteTool(ToolCall{ToolID: "avisos.enviar", Args: json.RawMessage(`{}`)},
		func() (string, error) { llamado = true; return "ok", nil })
	if err == nil || llamado {
		t.Fatalf("sin WAL debió fallar cerrado: err=%v llamado=%v", err, llamado)
	}
	m.TieneSonda = false
	if err := r.Registry.Register(m); err == nil {
		t.Fatal("irreversible sin sonda ni aprobación no debe registrarse")
	}
}
