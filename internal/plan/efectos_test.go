package plan_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/iglm/chase/internal/efectos"
	"github.com/iglm/chase/internal/plan"
)

// Un paso externo en_curso al reiniciar NO vuelve a pendiente:
// queda bloqueado en cuarentena, su dependiente no es elegible y
// la rama independiente sí avanza (Frente B).
func TestResumeEfectoExternoInciertoNoVuelveAPendiente(t *testing.T) {
	dir := t.TempDir()
	st := plan.New(filepath.Join(dir, "planes.json"))
	_, err := st.CreateTyped("avisar y seguir", []plan.TypedNode{
		{ID: "sms", Herramienta: "sms-enviar", Estado: plan.PasoEnCurso, EfectoExterno: true, EfectoID: "ef-sms"},
		{ID: "despues", Herramienta: "local", DependsOn: []string{"sms"}},
		{ID: "independiente", Herramienta: "local"},
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	// Sin consulta al WAL: incierto por defecto, nunca pendiente.
	p, next, err := st.Resume()
	if err != nil {
		t.Fatal(err)
	}
	porID := map[string]plan.Step{}
	for _, s := range p.Pasos {
		porID[s.ID] = s
	}
	if porID["sms"].Estado != plan.PasoBloqueado {
		t.Fatalf("paso externo incierto en %s, quiero bloqueado", porID["sms"].Estado)
	}
	if next == nil || next.ID != "independiente" {
		t.Fatalf("siguiente elegible = %+v, quiero la rama independiente", next)
	}
}

// Con WAL: confirmado -> hecho sin repetir; ausente -> pendiente
// seguro; incierto -> bloqueado.
func TestResumeConEfectosSegunWAL(t *testing.T) {
	ctx := context.Background()
	casos := []struct {
		nombre  string
		prepara func(t *testing.T, ef *efectos.Store)
		quiero  plan.EstadoPaso
	}{
		{"confirmado", func(t *testing.T, ef *efectos.Store) {
			_, err := ef.Execute(ctx, efectos.Ficha{ID: "ef-1", Herramienta: "x.y", ManualConfirmado: true},
				func(_ context.Context, _ string) (string, error) { return "ok", nil }, nil)
			if err != nil {
				t.Fatal(err)
			}
		}, plan.PasoHecho},
		{"ausente", func(t *testing.T, ef *efectos.Store) {
			_, _ = ef.Execute(ctx, efectos.Ficha{ID: "ef-1", Herramienta: "x.y", ManualConfirmado: true},
				func(_ context.Context, _ string) (string, error) {
					return "", efectos.Definitivo(errors.New("rechazado"))
				}, nil)
		}, plan.PasoPendiente},
		{"incierto", func(t *testing.T, ef *efectos.Store) {
			_, _ = ef.Execute(ctx, efectos.Ficha{ID: "ef-1", Herramienta: "x.y", Irreversible: true, ManualConfirmado: true},
				func(_ context.Context, _ string) (string, error) { return "", errors.New("timeout") }, nil)
		}, plan.PasoBloqueado},
		{"nunca-despachado", func(t *testing.T, ef *efectos.Store) {}, plan.PasoPendiente},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			dir := t.TempDir()
			ef, err := efectos.Open(filepath.Join(dir, "efectos"), efectos.Options{})
			if err != nil {
				t.Fatal(err)
			}
			c.prepara(t, ef)
			st := plan.New(filepath.Join(dir, "planes.json"))
			if _, err := st.CreateTyped("objetivo", []plan.TypedNode{
				{ID: "paso", Herramienta: "x", Estado: plan.PasoEnCurso, EfectoExterno: true, EfectoID: "ef-1"},
			}, 0); err != nil {
				t.Fatal(err)
			}
			p, _, err := st.ResumeConEfectos(ef)
			if err != nil {
				t.Fatal(err)
			}
			if p.Pasos[0].Estado != c.quiero {
				t.Fatalf("estado %s, quiero %s", p.Pasos[0].Estado, c.quiero)
			}
		})
	}
}
