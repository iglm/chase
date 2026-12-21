package tools

import (
	"fmt"
	"strings"
	"testing"
)

func mustAyuda(t *testing.T, in string, wants ...string) string {
	t.Helper()
	out, ok := Try(in)
	if !ok {
		t.Fatalf("Try(%q) no reclamó; se esperaba respuesta de descubrimiento", in)
	}
	for _, w := range wants {
		if !strings.Contains(out, w) {
			t.Fatalf("Try(%q) no contiene %q:\n%s", in, w, out)
		}
	}
	return out
}

// «herramientas» resume categorías con el conteo honesto de
// ToolCounts() y no vuelca las nombradas una por una.
func TestAyudaOverviewCategoriasSinVolcar(t *testing.T) {
	c := ToolCounts()
	for _, in := range []string{
		"herramientas", "herramientas locales", "¿qué herramientas tienes?",
		"lista de herramientas", "catálogo de herramientas", "tools",
	} {
		out := mustAyuda(t, in,
			fmt.Sprintf("%d herramientas nombradas", c.Named),
			fmt.Sprintf("%d entradas", c.Entries),
			"Núcleo", "Universales", "Suite avanzada", "Auxiliares",
			"Ampliación", "Oleadas", "Catálogo maestro",
			"busca herramienta <tema>", "ayuda <nombre>")
		if lines := strings.Count(out, "\n") + 1; lines > 30 {
			t.Fatalf("Try(%q) volcó %d líneas; el panorama debe ser corto:\n%s", in, lines, out)
		}
		// Nombres profundos de cada lista completa: si aparecen,
		// es que se volcó el catálogo en vez de resumirlo.
		for _, deep := range []string{
			"matriz-decision-ponderada", "auditor-politica-seguridad",
			"escalar-receta", "selector-stack-ubuntu",
		} {
			if strings.Contains(out, deep) {
				t.Fatalf("Try(%q) volcó el catálogo (aparece %q):\n%s", in, deep, out)
			}
		}
	}
}

// Las listas completas existentes siguen siendo de sus
// despachadores: el descubrimiento no las captura.
func TestAyudaNoCapturaListasCompletas(t *testing.T) {
	mustAyuda(t, "herramientas 120", "Catálogo maestro: 120", "matriz-decision-ponderada")
	mustAyuda(t, "catalogo-120", "Catálogo maestro: 120")
	mustAyuda(t, "herramientas nuevas", "60 herramientas", "escalar-receta")
	mustAyuda(t, "herramientas avanzadas", "Suite avanzada", "selector-stack-ubuntu")
}

// Ficha por nombre, por alias y con acentos/guiones equivalentes:
// descripción, alias, ejemplos y límites, a 0 tokens.
func TestAyudaFicha(t *testing.T) {
	mustAyuda(t, "herramienta calculadora",
		"`calculadora`", "Alias:", "Ejemplos:", "«2+2»", "Límites:", "0 tokens")
	mustAyuda(t, "ayuda sha256",
		"`hash-sha256`", "alias «sha256»", "sha256 de hola mundo", "Límites:")
	mustAyuda(t, "¿cómo uso interés compuesto?",
		"`interes-compuesto`", "Ejemplos:", "interés compuesto de 1000000")
	mustAyuda(t, "como uso interes-compuesto", "`interes-compuesto`")
	mustAyuda(t, "herramienta matriz-decision-ponderada",
		"`matriz-decision-ponderada`", "catálogo maestro", "pesos=0.6,0.4", "Límites:")
	mustAyuda(t, "ayuda ciencia-datos", "`ciencia-datos`", "Ejemplos:", "Límites:")
	mustAyuda(t, "herramienta escalar-receta",
		"`escalar-receta`", "Familia: Hogar, cocina y compras", "Ejemplos:")
	// La que sí usa red lo declara; no se promete offline.
	mustAyuda(t, "ayuda red-diagnostico", "`red-diagnostico`", "sí usa red")
}

// Búsqueda por tema: nombre, alias y descripción, con tolerancia
// a acentos en los dos sentidos y tope de resultados.
func TestAyudaBuscaHerramienta(t *testing.T) {
	out := mustAyuda(t, "busca herramienta fertilizante", "`dosis-fertilizante`", "0 tokens")
	if !strings.Contains(out, "\n• `dosis-fertilizante`") ||
		strings.Index(out, "• `") != strings.Index(out, "• `dosis-fertilizante`") {
		t.Fatalf("dosis-fertilizante debería ser el primer resultado:\n%s", out)
	}
	// Sin acento en la consulta, con acento en el catálogo.
	mustAyuda(t, "busca herramienta estadistica", "`estadistica-serie`")
	mustAyuda(t, "busca una herramienta para pdf", "`buscar-en-pdf`")
	mustAyuda(t, "herramientas para medir lluvia", "lluvia")
	mustAyuda(t, "qué herramienta sirve para riego", "riego")
	// Tema sin coincidencias: honesto, sin inventar ni ejecutar.
	mustAyuda(t, "busca herramienta teletransportacion cuantica",
		"No encontré herramienta local", "no ejecuté nada")
	// Tope: un tema común no vuelca decenas de líneas.
	out = mustAyuda(t, "busca herramienta datos")
	if lines := strings.Count(out, "\n") + 1; lines > 12 {
		t.Fatalf("búsqueda volcó %d líneas:\n%s", lines, out)
	}
}

// Typo cercano: sugiere el correcto y no ejecuta nada, tanto en
// la ficha como en el despacho «nombre: datos».
func TestAyudaTypoSugiereSinEjecutar(t *testing.T) {
	out := mustAyuda(t, "ayuda calculadroa",
		"no ejecuté nada", "`calculadora`", "ayuda calculadora")
	if strings.Contains(out, "= 4") || strings.Contains(out, "Resultado") {
		t.Fatalf("la sugerencia ejecutó algo:\n%s", out)
	}
	mustAyuda(t, "herramienta interes compuetso", "`interes-compuesto`", "no ejecuté nada")
	out = mustAyuda(t, "matriz-decision-ponderda: pesos=0.6,0.4 | A:9,6 | B:7,10",
		"no ejecuté nada", "`matriz-decision-ponderada`")
	if strings.Contains(out, "Resultado") {
		t.Fatalf("el typo de despacho ejecutó el maestro:\n%s", out)
	}
	// El nombre exacto con datos sigue ejecutando como siempre.
	mustAyuda(t, "matriz-decision-ponderada: pesos=0.6,0.4 | A:9,6 | B:7,10", "Resultado")
}

// Conversación ordinaria y opinión: no se secuestra nada.
func TestAyudaNoSecuestraConversacion(t *testing.T) {
	for _, in := range []string{
		"qué opinas de las herramientas locales",
		"qué opinas de la calculadora",
		"las herramientas de la finca están viejas",
		"herramientas de trabajo para el campo colombiano",
		"ayuda",
		"ayuda con la cosecha de café",
		"necesito ayuda con mi tarea",
		"cómo uso el tractor en la loma",
		"cómo funciona la fotosíntesis",
		"busca en internet herramientas de jardinería",
		"nota: comprar café mañana",
		"fecha: mañana es la visita",
		"cuéntame de las herramientas que usaba mi abuelo",
	} {
		if out, ok := Try(in); ok {
			t.Fatalf("Try(%q) secuestró conversación ordinaria:\n%s", in, out)
		}
	}
}

// Lo de siempre sigue respondiendo igual tras el nuevo despacho.
func TestAyudaNoRompeDespachoExistente(t *testing.T) {
	mustAyuda(t, "2+2", "4")
	mustAyuda(t, "convierte 5 km a millas")
	mustAyuda(t, "sha256 de hola")
	mustAyuda(t, "campo: festivos 2026")
}
