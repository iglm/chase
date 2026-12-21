package gradosdia

import (
	"math"
	"testing"
	"time"
)

func TestGradosDia(t *testing.T) {
	casos := []struct{ tmax, tmin, base, techo, want float64 }{
		{28, 16, 10, 30, 12}, // (28+16)/2-10
		{34, 16, 10, 30, 13}, // techo recorta tmax a 30
		{20, 4, 10, 30, 5},   // tmin se sube a la base
		{12, 8, 10, 30, 1},   // (12+10)/2-10
		{9, 5, 10, 30, 0},    // bajo la base
		{28, 16, 10, 0, 12},  // sin techo
	}
	for _, c := range casos {
		if got := GradosDiaDia(c.tmax, c.tmin, c.base, c.techo); math.Abs(got-c.want) > 1e-12 {
			t.Errorf("GDD(%v,%v): %v != %v", c.tmax, c.tmin, got, c.want)
		}
	}
}

func TestAcumuladoYAlcance(t *testing.T) {
	base := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	serie := []Dia{
		{base, 28, 16}, {base.AddDate(0, 0, 1), 28, 16}, {base.AddDate(0, 0, 2), 28, 16},
	}
	total, corriente := Acumulado(serie, 10, 30)
	if total != 36 || corriente[1] != 24 {
		t.Errorf("total %v corriente %v", total, corriente)
	}
	fecha, ok := FechaAlcance(serie, 10, 30, 30)
	if !ok || !fecha.Equal(base.AddDate(0, 0, 2)) {
		t.Errorf("alcance %v %v", fecha, ok)
	}
	if _, ok := FechaAlcance(serie, 10, 30, 100); ok {
		t.Error("meta inalcanzable debió dar ok=false")
	}
	dias, err := DiasParaMeta(serie, 10, 30, 120)
	if err != nil || dias != 10 {
		t.Errorf("días para meta %v %v", dias, err)
	}
}

func TestHorasFrioUtah(t *testing.T) {
	horaria := []float64{5, 6, 7.2, 8, 12, 20, 1}
	if got := HorasFrio(horaria, 7.2); got != 4 {
		t.Errorf("horas frío %d", got)
	}
	// Utah: 5->1, 6->1, 7.2->1, 8->1, 12->0.5, 20->-1, 1->0 = 3.5
	if got := UnidadesFrioUtah(horaria); got != 3.5 {
		t.Errorf("utah %v", got)
	}
	if got := HorasCalor(horaria, 30); got != 0 {
		t.Errorf("horas calor %d", got)
	}
	if Presets["cafe"].Base != 10 {
		t.Error("preset café")
	}
}
