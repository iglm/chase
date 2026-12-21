package tablero

import (
	"strings"
	"testing"
)

func TestPaginaAutocontenida(t *testing.T) {
	tabla := TablaHTML(
		[]Columna{{Clave: "lote", Titulo: "Lote"}, {Clave: "kg", Titulo: "Kg"}},
		[]map[string]string{{"lote": "L1 <script>alert(1)</script>", "kg": "100"}})
	if strings.Contains(tabla, "<script>alert") {
		t.Fatal("la tabla debe escapar HTML de los datos")
	}
	barras, err := BarrasSVG([]Punto{{"L1", 100}, {"L2", -50}}, 640)
	if err != nil || !strings.Contains(barras, "<svg") || !strings.Contains(barras, "#b71c1c") {
		t.Fatalf("barras: err=%v", err)
	}
	calc, err := CalculadoraHTML("fertilizacion", "Fertilización",
		[]Campo{{Clave: "dosisKgHa", Titulo: "Dosis", Defecto: 200, Unidad: "kg/ha"},
			{Clave: "areaHa", Titulo: "Área", Defecto: 2, Unidad: "ha"}},
		"dosisKgHa*areaHa", "Total kg")
	if err != nil || !strings.Contains(calc, "dosisKgHa*areaHa") {
		t.Fatalf("calculadora: err=%v", err)
	}
	datos, err := DatosJSON("lotes", map[string]int{"L1": 100})
	if err != nil || !strings.Contains(datos, `"L1":100`) {
		t.Fatalf("datos: %v", err)
	}
	pagina, err := Pagina("Tablero finca", tabla, barras, calc, datos)
	if err != nil {
		t.Fatal(err)
	}
	for _, externo := range []string{`src="http`, `href="http`, "@import"} {
		if strings.Contains(pagina, externo) {
			t.Fatalf("página con recurso externo %s", externo)
		}
	}
	if !strings.Contains(pagina, `lang="es"`) {
		t.Fatal("página sin lang es")
	}
	// Recurso externo inyectado: rechazado.
	if _, err := Pagina("X", `<script src="https://ejemplo.co/x.js"></script>`); err == nil {
		t.Fatal("recurso externo debe rechazarse")
	}
	if _, err := CalculadoraHTML("c", "C", []Campo{{Clave: "x;malo"}}, "1", "R"); err == nil {
		t.Fatal("clave insegura debe rechazarse")
	}
}
