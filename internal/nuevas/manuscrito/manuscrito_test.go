package manuscrito

import "testing"

const sucio = `# Libro
Rendimiento: 1.250 kg/ha en el capítulo 3.
Cita previa 10.5281/zenodo.1234567 y otra vez 10.5281/zenodo.1234567.
Rendimiento: 1.480 kg/ha en el capítulo 7.
La distribución total fue 50%, 30% y 15% entre lotes.

| Lote | Cargas |
|---|---|
| A | 40 |
| B | 35 |
| Total | 80 |
`

func TestDetectaLosCuatro(t *testing.T) {
	h := Analizar(sucio)
	tipos := map[string]bool{}
	for _, x := range h {
		tipos[x.Tipo] = true
	}
	for _, esperado := range []string{"doi-duplicado", "magnitud-contradictoria", "tabla-no-suma", "porcentajes-no-cierran"} {
		if !tipos[esperado] {
			t.Fatalf("falta %s en %+v", esperado, h)
		}
	}
}
func TestLimpioSinHallazgos(t *testing.T) {
	limpio := "Rendimiento: 1.250 kg/ha.\nRendimiento: 1.250 kg/ha otra vez.\nLa distribución total fue 50%, 30% y 20%.\n\n| Lote | Cargas |\n|---|---|\n| A | 40 |\n| B | 35 |\n| Total | 75 |\n"
	if h := Analizar(limpio); len(h) != 0 {
		t.Fatal(h)
	}
}
func TestNumeroEsCO(t *testing.T) {
	for s, esperado := range map[string]float64{"1.250": 1250, "1.250,5": 1250.5, "0,85": 0.85, "42": 42} {
		if v, ok := numero(s); !ok || v != esperado {
			t.Fatal(s, v)
		}
	}
}
