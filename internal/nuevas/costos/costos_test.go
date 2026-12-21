package costos

import "testing"

func actividades() []Actividad {
	return []Actividad{
		{"fertilizacion", 10, "bulto", 180000, false},   // 1.800.000
		{"control malezas", 12, "jornal", 60000, false}, //   720.000
		{"recoleccion", 20, "jornal", 70000, true},      // 1.400.000
		{"transporte", 8, "carga", 25000, true},         //   200.000
	}
}
func TestAnalisis(t *testing.T) {
	a, err := Analizar(actividades(), 8, 2000000)
	if err != nil {
		t.Fatal(err)
	}
	// fijo 2.520.000, variable 1.600.000, total 4.120.000; ingreso 16.000.000
	if a.CostoTotalHa != 4120000 || a.MargenHa != 11880000 || a.CostoPorCarga != 515000 {
		t.Fatal(a)
	}
	// equilibrio: 2.520.000/(2.000.000-200.000)=1.4 cargas
	if a.EquilibrioCargas != 1.4 {
		t.Fatal(a.EquilibrioCargas)
	}
}
func TestSinEquilibrio(t *testing.T) {
	a, _ := Analizar(actividades(), 8, 150000) // precio < variable/carga (200.000)
	if a.EquilibrioCargas != -1 {
		t.Fatal(a)
	}
}
func TestSensibilidadYParticipacion(t *testing.T) {
	m, err := Sensibilidad(actividades(), 8, []float64{515000, 2000000})
	if err != nil || m[0] != 0 || m[1] <= 0 {
		t.Fatal(m, err)
	}
	p := Participacion(actividades())
	if p["fertilizacion"] < 43 || p["fertilizacion"] > 44 {
		t.Fatal(p)
	}
}
