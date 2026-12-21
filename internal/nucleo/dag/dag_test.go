package dag

import (
	"errors"
	"strings"
	"testing"
)

func TestOrdenReversionYCiclo(t *testing.T) {
	var hechos []string
	mk := func(id string, deps []string, falla bool) Paso {
		return Paso{ID: id, DependeDe: deps,
			Ejecutar: func() (string, error) {
				if falla {
					return "", errors.New("boom")
				}
				hechos = append(hechos, id)
				return "evidencia-" + id, nil
			},
			Revertir: func() error { hechos = append(hechos, "rev-"+id); return nil }}
	}
	plan, err := NuevoPlan([]Paso{mk("c", []string{"b"}, true), mk("a", nil, false), mk("b", []string{"a"}, false)})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(plan.Orden(), ",") != "a,b,c" {
		t.Fatal(plan.Orden())
	}
	r, err := plan.Ejecutar()
	if err == nil || r.FalloEn != "c" || strings.Join(r.Revertidos, ",") != "b,a" {
		t.Fatalf("reversión inversa: %+v %v %v", r, err, hechos)
	}
	if _, err := NuevoPlan([]Paso{mk("x", []string{"y"}, false), mk("y", []string{"x"}, false)}); err == nil {
		t.Fatal("ciclo no detectado")
	}
	// Evidencia vacía = fallo verificable
	p2, _ := NuevoPlan([]Paso{{ID: "s", Ejecutar: func() (string, error) { return "", nil }}})
	if _, err := p2.Ejecutar(); err == nil {
		t.Fatal("evidencia vacía debe fallar")
	}
}
