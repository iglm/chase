package xref

import "testing"

func TestHallazgos(t *testing.T) {
	texto := `# Capítulo 1. Suelos
Como muestra la Figura 1.1 y la Tabla 9, el suelo...
Figura 1.1. Perfil del lote.
Figura 1.3. Raíces.
Figura 1.3. Raíces repetida.
Tabla 1. Análisis químico.
Ver el Capítulo 1 y la Figura 1.3.
`
	h := Analizar(texto)
	tipos := map[string]int{}
	for _, x := range h {
		tipos[x.Tipo]++
	}
	// tabla 9 citada no definida; tabla 1 definida no citada;
	// figura 1.3 duplicada; hueco figura 1.2.
	for tipo, n := range map[string]int{"citada-no-definida": 1, "definida-no-citada": 1, "definicion-duplicada": 1, "hueco-numeracion": 1} {
		if tipos[tipo] != n {
			t.Fatalf("%s=%d esperado %d en %+v", tipo, tipos[tipo], n, h)
		}
	}
}
func TestLimpio(t *testing.T) {
	texto := "Capítulo 1. Inicio\nVer Figura 1.1.\nFigura 1.1. Mapa.\nComo dice el Capítulo 1.\n"
	if h := Analizar(texto); len(h) != 0 {
		t.Fatal(h)
	}
}
