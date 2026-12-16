package tools

import (
	"strings"
	"testing"
)

func TestExpansion60AllExamplesExecute(t *testing.T) {
	specs := Expansion60Specs()
	if len(specs) != 60 {
		t.Fatalf("ampliación = %d, quiero 60", len(specs))
	}
	families := map[string]int{}
	for _, s := range specs {
		families[s.Family]++
		out, ok := Try(s.Example)
		if !ok || strings.TrimSpace(out) == "" || strings.HasPrefix(out, "Error en") {
			t.Errorf("%s ejemplo falló ok=%v out=%q", s.Name, ok, out)
		}
		// Determinista: mismo ejemplo, misma salida.
		out2, _ := Try(s.Example)
		if out != out2 {
			t.Errorf("%s no determinista", s.Name)
		}
	}
	if len(families) != 12 {
		t.Fatalf("familias = %d, quiero 12", len(families))
	}
	for f, n := range families {
		if n != 5 {
			t.Errorf("familia %s tiene %d, quiero 5", f, n)
		}
	}
}

func TestExpansion60NamesUniqueAndInCatalog(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range MasterCatalog120() {
		seen[s.Name] = true
	}
	for _, s := range Expansion60Specs() {
		if seen[s.Name] {
			t.Errorf("nombre duplicado con catálogo previo: %s", s.Name)
		}
		seen[s.Name] = true
	}
	inCatalog := map[string]bool{}
	for _, tool := range Catalog() {
		if inCatalog[tool.Name] {
			t.Errorf("Catalog() duplica %s", tool.Name)
		}
		inCatalog[tool.Name] = true
		if tool.CostTokens != 0 || tool.NeedsNetwork {
			t.Errorf("%s debe ser 0 tokens sin red", tool.Name)
		}
	}
	for _, s := range Expansion60Specs() {
		if !inCatalog[s.Name] {
			t.Errorf("%s no está en Catalog()", s.Name)
		}
	}
}

func TestExpansion60KnownValues(t *testing.T) {
	cases := []struct{ in, want string }{
		{"escalar-receta: de=4, a=6 | arroz:400", "600"},
		{"comparador-precio-unitario: A:10000/500 | B:18000/1000", "Más barata por unidad: B"},
		{"caudal-riego: caudal_lps=2, horas=3, area_ha=0.5", "21600 litros"},
		{"precio-venta-margen: costo=7000, margen=30%", "10000"},
		{"csv-a-json: nombre,valor\ncafé,10", `"valor": 10`},
		{"contraste-wcag: texto=#111111, fondo=#ffffff", "pasa AAA"},
		{"subred-cidr: 192.168.1.10/24", "Hosts útiles: 254"},
		{"presupuesto-503020: ingreso=3000000", "1500000"},
		{"nota-necesaria: meta=4.0, acumulado=3.6, peso_falta=40%, escala=5", "4.6"},
		{"velocidad-tramos: 60@60 | 40@40", "50 km/h"},
		{"permisos-unix: 754", "dueño: rwx"},
		{"consumo-electrico: vatios=1200, horas_dia=3, dias=30, precio_kwh=800", "108 kWh"},
		{"enmascarar-pii: Escribe a ana@example.com", "a***@example.com"},
		{"catalogo ampliado", "60 herramientas"},
	}
	for _, c := range cases {
		out, ok := Try(c.in)
		if !ok || !strings.Contains(out, c.want) {
			t.Errorf("Try(%q) = ok=%v %q, quiero contener %q", c.in, ok, out, c.want)
		}
	}
}

func TestExpansion60NoHijack(t *testing.T) {
	for _, in := range []string{
		"hola, ¿cómo estás?",
		"cuéntame del café de Sevilla",
		"quiero viajar mañana",
		"la receta de mi abuela era buenísima",
	} {
		if out, ok := TryExpansion60(in); ok {
			t.Errorf("secuestró conversación %q → %q", in, out)
		}
	}
	// Datos inválidos con intención clara: error humano, no invento.
	out, ok := Try("subred-cidr: no-es-cidr")
	if !ok || !strings.Contains(out, "Error en `subred-cidr`") {
		t.Errorf("error humano esperado, ok=%v out=%q", ok, out)
	}
}

func TestExpansion60AliasesAndEdges(t *testing.T) {
	// Cada alias tal como se anuncia, con «:», ejecuta el ejemplo.
	for _, s := range Expansion60Specs() {
		payload := strings.TrimSpace(strings.SplitN(s.Example, ": ", 2)[1])
		for _, a := range s.Aliases {
			out, ok := Try(a + ": " + payload)
			if !ok || strings.HasPrefix(out, "Error en") {
				t.Errorf("alias %q de %s falló ok=%v out=%q", a, s.Name, ok, out)
			}
		}
	}
	// Conversación que empieza por alias sin «:» no se secuestra.
	for _, in := range []string{
		"lista de mercado para la semana, ¿me ayudas?",
		"flujo de caja está apretado este mes",
		"tiempo de lectura de los niños me preocupa",
		"comparar precios es aburrido",
	} {
		if out, ok := TryExpansion60(in); ok {
			t.Errorf("secuestró %q → %q", in, out)
		}
	}
	// Fila CSV corta: sin panic, ordena con celda vacía.
	out, ok := Try("ordenar-csv-columna: columna=valor, orden=desc | nombre,valor\ncafé,10\nroya\nsuelo,30")
	if !ok || !strings.Contains(out, "suelo,30") {
		t.Errorf("csv irregular ok=%v out=%q", ok, out)
	}
	cases := []struct{ in, want string }{
		{"abc-inventario: A:500", "→ A"},
		{"permisos-unix: abcdefghi", "Error en"},
		{"permisos-unix: 4755", "setuid"},
		{"semver-comparar: 1.0.0-alpha | 1.0.0", "Mayor: 1.0.0"},
		{"caudal-riego: caudal_lps=2, horas=3, area_ha=0", "Error en"},
		{"conversion-ventas: visitas=0, ventas=0", "Error en"},
		{"lista-mercado-agrupada: Café:1 | cafe:2", "Café: 3"},
		{"inventario-vencimientos: hoy=2026-12-16 | leche:2026-12-18", "próximo"},
		{"enmascarar-pii: a@example.com", "a***@example.com"},
	}
	for _, c := range cases {
		out, ok := Try(c.in)
		if !ok || !strings.Contains(out, c.want) {
			t.Errorf("Try(%q) ok=%v out=%q, quiero %q", c.in, ok, out, c.want)
		}
	}
	out, _ = Try("detectar-pii: hola https://u:p@a.com y https://u:p@b.com")
	if !strings.Contains(out, "URLs con credenciales: 2") {
		t.Errorf("detectar-pii credenciales: %q", out)
	}
}
