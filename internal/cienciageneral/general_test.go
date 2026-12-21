package cienciageneral

import (
	"strings"
	"testing"
)

// Los alias generales dan el mismo resultado que los nombres originales:
// la oleada es ciencia general, la agricultura es un ejemplo más.
func TestAliasGenerales(t *testing.T) {
	d, err := DisenoBloquesCompletosAlAzar([]string{"Control", "Tratamiento"}, 3, 42, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(d.RegistroExperimentalCSV(), "tratamiento") {
		t.Error("registro experimental sin columna de tratamiento")
	}
	area, err := AreaBajoCurvaProgreso([]float64{0, 10, 20}, []float64{0, 0.5, 1})
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "área bajo curva", area, 10, 1e-12)
	rel, err := AreaBajoCurvaProgresoRelativa([]float64{0, 10, 20}, []float64{0, 0.5, 1}, 1)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "área relativa", rel, 0.5, 1e-12)
	est, err := EstabilidadUnidadContexto([][]float64{{8, 9}, {10, 12}, {7, 8}})
	if err != nil {
		t.Fatal(err)
	}
	if len(est.ASV) != 3 {
		t.Errorf("ASV por unidad: %v", est.ASV)
	}
}
