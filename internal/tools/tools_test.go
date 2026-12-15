package tools

import (
	"regexp"
	"strings"
	"testing"
)

func mustTry(t *testing.T, in, wantSub string) string {
	t.Helper()
	out, ok := Try(in)
	if !ok {
		t.Fatalf("Try(%q): no reclamó el mensaje", in)
	}
	if wantSub != "" && !strings.Contains(out, wantSub) {
		t.Fatalf("Try(%q) = %q, esperaba que contuviera %q", in, out, wantSub)
	}
	return out
}

func mustNotTry(t *testing.T, in string) {
	t.Helper()
	if out, ok := Try(in); ok {
		t.Fatalf("Try(%q) = %q, no debía reclamar conversación normal", in, out)
	}
}

func TestCatalog(t *testing.T) {
	cat := Catalog()
	if len(cat) < 15 {
		t.Fatalf("catálogo demasiado corto: %d herramientas", len(cat))
	}
	seen := map[string]bool{}
	for _, tool := range cat {
		if tool.Name == "" || tool.Description == "" || len(tool.Examples) == 0 || len(tool.Aliases) == 0 {
			t.Fatalf("herramienta incompleta: %+v", tool)
		}
		if seen[tool.Name] {
			t.Fatalf("nombre duplicado: %s", tool.Name)
		}
		seen[tool.Name] = true
		if tool.CostTokens != 0 || tool.NeedsNetwork {
			t.Fatalf("%s debe ser local y 0 tokens: %+v", tool.Name, tool)
		}
		// Every catalog example must actually work through Try.
		for _, ex := range tool.Examples {
			if _, ok := Try(ex); !ok {
				t.Fatalf("ejemplo del catálogo no funciona: %s: %q", tool.Name, ex)
			}
		}
	}
	for _, want := range []string{
		"calculadora", "conversiones", "fechas", "porcentaje",
		"interes-simple", "densidad-siembra", "dosis-fertilizante",
		"texto", "hash-sha256", "uuid", "contrasena", "json",
		"base64", "url",
	} {
		if !seen[want] {
			t.Fatalf("falta %s en el catálogo", want)
		}
	}
	// Catalog returns a copy: mutating it must not poison the next call.
	cat[0].Name = "roto"
	cat[0].Aliases[0] = "roto"
	if Catalog()[0].Name == "roto" || Catalog()[0].Aliases[0] == "roto" {
		t.Fatal("Catalog no devuelve una copia")
	}
}

func TestCalculator(t *testing.T) {
	cases := map[string]string{
		"2+2":                   "= 4",
		"cuánto es (15+5)*3":    "= 60",
		"calcula 10/4":          "= 2,5",
		"3,5*2":                 "= 7",
		"2^10":                  "= 1.024",
		"2^3^2":                 "= 512", // asociativo a derecha
		"raíz de 144":           "= 12",
		"sqrt(2)^2":             "= 2",
		"5!":                    "= 120",
		"17%5":                  "= 2",
		"sen(30)":               "= 0,5",
		"cuanto es pi*2":        "6,2831853072",
		"how much is 6*7":       "= 42",
		"-5+3":                  "= -2",
		"10-3-2":                "= 5",
		"cuánto es 1.000.000+1": "1.000.001",
		"calcula 5/0":           "división entre cero",
		"calcula sqrt(-1)":      "negativo",
		"calcula 2^10000":       "exponente demasiado grande",
		"calcula (2+3":          "No pude calcular",
		"calcula sistema(1)":    "No pude calcular", // fuera de la lista blanca
		"calcula 2; rm -rf /":   "No pude calcular", // sin shell, jamás
	}
	for in, want := range cases {
		mustTry(t, in, want)
	}
	// A lone number or a year is conversation, not math.
	mustNotTry(t, "2026")
	mustNotTry(t, "42")
}

func TestConversions(t *testing.T) {
	cases := map[string]string{
		"convierte 5 km a millas":        "3,106856 millas",
		"10 arrobas a kg":                "125 kg",
		"1 carga de café a arrobas":      "10 arrobas",
		"cuántos kg son 2 cargas":        "250 kg",
		"convert 100 f to c":             "37,777778 °C",
		"30 grados celsius a fahrenheit": "86 °F",
		"0 c a k":                        "273,15 K",
		"2 hectáreas en fanegadas":       "3,125 fanegadas",
		"1 fanegada a m2":                "6.400 m²",
		"convierte 1 galón a litros":     "3,785412 litros",
		"500 ml a litros":                "0,5 litros",
		"1 libra a gramos":               "453,59237 g",
		"3 pies a cm":                    "91,44 cm",
		"1 tonelada a kg":                "1.000 kg",
		"2 bultos a kg":                  "100 kg",
		"convierte 5 kg a km":            "magnitudes distintas",
		"convierte 5 parsecs a km":       "No conozco la unidad",
	}
	for in, want := range cases {
		mustTry(t, in, want)
	}
	// Unknown bare units are conversation, not an error lecture.
	mustNotTry(t, "3 días en Sevilla")
}

func TestDates(t *testing.T) {
	mustTry(t, "días entre 2026-01-01 y 2026-02-01", "31 días")
	mustTry(t, "días entre 01/01/2026 y 01/02/2026", "31 días")
	mustTry(t, "qué día es 2026-12-25", "viernes 25 de diciembre de 2026")
	mustTry(t, "suma 30 días a 2026-12-15", "14 de enero de 2027")
	mustTry(t, "resta 15 días a 2026-01-10", "26 de diciembre de 2025")
	mustTry(t, "2026-12-15 más 10 días", "25 de diciembre de 2026")
	mustTry(t, "días entre 2026-02-30 y 2026-03-01", "") // fecha inválida: error o no reclama según conteo
	out, ok := Try("qué día es 2026-02-30")
	if !ok || !strings.Contains(out, "no existe") {
		t.Fatalf("fecha inválida: ok=%v out=%q", ok, out)
	}
	mustTry(t, "cuántos días faltan para 2999-01-01", "Faltan")
	mustNotTry(t, "nos vemos el 2026-12-25 en la finca")
}

func TestPercentAndInterest(t *testing.T) {
	mustTry(t, "15% de 200", "es 30")
	mustTry(t, "cuánto es el 15% de 200", "es 30")
	mustTry(t, "15 por ciento de 200", "es 30")
	mustTry(t, "qué porcentaje es 30 de 200", "15%")
	mustTry(t, "200 con 15% de descuento", "queda en 170")
	mustTry(t, "descuento del 15% a 200", "queda en 170")
	mustTry(t, "aumenta 200 en 15%", "queda en 230")
	mustTry(t, "what percent is 30 of 200", "15%")

	mustTry(t, "interés simple de 1000000 al 12% anual por 2 años", "interés 240.000, total 1.240.000")
	mustTry(t, "interés simple de 1000000 al 12% anual por 6 meses", "interés 60.000")
	mustTry(t, "interés compuesto de 1000000 al 10% anual por 2 años", "total 1.210.000")
	mustTry(t, "simple interest on 1000 at 5% for 2 years", "total 1.100")
	mustTry(t, "interés simple", "necesito capital")
}

func TestAgro(t *testing.T) {
	mustTry(t, "densidad de siembra 1,5 x 1 m", "6.667 plantas/ha")
	mustTry(t, "densidad de siembra con 1,5 m entre surcos y 1 m entre plantas", "6.667 plantas/ha")
	mustTry(t, "densidad tresbolillo a 2 m", "2.887 plantas/ha")
	mustTry(t, "plantas por hectárea a 2 x 2 m", "2.500 plantas/ha")

	mustTry(t, "dosis 200 kg/ha en 2 hectáreas", "400 kg en total, o sea 8 bultos de 50 kg")
	mustTry(t, "dosis 200 kg/ha en 3 ha con bultos de 25 kg", "24 bultos de 25 kg")
	mustTry(t, "dosis 200 kg/ha con 5000 plantas/ha", "40 g por planta")
	mustTry(t, "dosis 40 g/planta con 5000 plantas/ha", "200 kg/ha")
	mustTry(t, "dosis de fertilizante", "kg/ha")
}

func TestRuleOfThreeAndAverage(t *testing.T) {
	mustTry(t, "regla de tres: 5 kg cuestan 20000, cuánto cuestan 8", "equivale a 32.000")
	mustTry(t, "promedio de 10, 20 y 30", "Promedio de 3 números: 20")
	mustTry(t, "promedio de 3,5 y 4,5", ": 4")
	mustNotTry(t, "promedio de la cosecha fue bueno")
}

func TestTextTools(t *testing.T) {
	mustTry(t, "cuenta palabras: hola mundo cruel", "3 palabras")
	mustTry(t, "cuántas palabras tiene: uno dos", "2 palabras")
	mustTry(t, "mayúsculas: hola mundo", "HOLA MUNDO")
	mustTry(t, "minúsculas: HOLA MUNDO", "hola mundo")
	mustTry(t, "título: hOLA mUNDO", "Hola Mundo")
	mustTry(t, "invierte: abc", "cba")
	// Ordinary Spanish with the same words must not be hijacked.
	mustNotTry(t, "invierte en café este año")
	mustNotTry(t, "título del libro nuevo")
	mustNotTry(t, "mayúsculas y minúsculas en el título")
}

func TestHashUUIDPassword(t *testing.T) {
	// SHA-256("abc") well-known digest.
	out := mustTry(t, "sha256 de abc", "")
	if !strings.Contains(out, "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad") {
		t.Fatalf("sha256(abc) incorrecto: %q", out)
	}

	uuidRe := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	seen := map[string]bool{}
	for i := 0; i < 50; i++ {
		out := mustTry(t, "genera un uuid", "UUID: ")
		id := strings.TrimPrefix(out, "UUID: ")
		if !uuidRe.MatchString(id) {
			t.Fatalf("uuid v4 inválido: %q", id)
		}
		if seen[id] {
			t.Fatalf("uuid repetido: %q", id)
		}
		seen[id] = true
	}

	for _, tc := range []struct {
		in      string
		wantLen int
	}{
		{"genera una contraseña", 16},
		{"genera una contraseña de 20 caracteres", 20},
		{"genera una contraseña de 4", 8},     // mínimo seguro
		{"genera una contraseña de 500", 128}, // máximo
		{"clave segura", 16},
	} {
		out := mustTry(t, tc.in, "Contraseña de ")
		pw := out[strings.LastIndex(out, ": ")+2:]
		if len(pw) != tc.wantLen {
			t.Fatalf("Try(%q): contraseña de %d caracteres, esperaba %d (%q)",
				tc.in, len(pw), tc.wantLen, out)
		}
		var lower, upper, digit, symbol bool
		for _, c := range pw {
			switch {
			case c >= 'a' && c <= 'z':
				lower = true
			case c >= 'A' && c <= 'Z':
				upper = true
			case c >= '0' && c <= '9':
				digit = true
			default:
				symbol = true
			}
		}
		if !(lower && upper && digit && symbol) {
			t.Fatalf("contraseña sin todas las clases: %q", pw)
		}
	}
	// Two generated passwords must (practically) never collide.
	if a, b := generatePassword(16), generatePassword(16); a == b {
		t.Fatal("contraseñas repetidas")
	}
}

func TestJSONBase64URL(t *testing.T) {
	mustTry(t, `json válido: {"a":1}`, "válido")
	mustTry(t, `json válido: {"a":}`, "No es un JSON válido")
	out := mustTry(t, `formatea json: {"a":1,"b":[2,3]}`, "")
	if !strings.Contains(out, "\"a\": 1") || !strings.Contains(out, "\n") {
		t.Fatalf("json formateado mal: %q", out)
	}
	mustTry(t, `minifica json: { "a" : 1 }`, `{"a":1}`)

	mustTry(t, "base64 codifica hola", "Base64: aG9sYQ==")
	mustTry(t, "decodifica base64 aG9sYQ==", "Texto: hola")
	mustTry(t, "decodifica base64 aG9sYQ", "Texto: hola") // sin relleno
	mustTry(t, "decodifica base64 $$$", "no es Base64 válido")
	mustTry(t, "base64 encode hola mundo", "aG9sYSBtdW5kbw==")

	mustTry(t, "url encode hola mundo&café", "hola+mundo%26caf%C3%A9")
	mustTry(t, "url decode hola+mundo", "Texto: hola mundo")
	mustTry(t, "url decode %zz", "no es una URL")
}

func TestConversationFallsThrough(t *testing.T) {
	for _, in := range []string{
		"",
		"hola, ¿cómo estás?",
		"recuérdame regar el café mañana",
		"qué opinas de la cosecha de este año",
		"el precio del café subió 15% esta semana",
		"nos vemos a las 3 en la finca",
		"mi número es 3001234567",
		"2026-12-15",
		strings.Repeat("palabra ", 2000), // demasiado largo: no es herramienta
	} {
		mustNotTry(t, in)
	}
}

func TestParseAndFormatNumber(t *testing.T) {
	for in, want := range map[string]float64{
		"3,5": 3.5, "3.5": 3.5, "1.000.000,25": 1000000.25,
		"1,000,000.25": 1000000.25, "-2,5": -2.5, "42": 42,
	} {
		if v, ok := parseNumber(in); !ok || v != want {
			t.Fatalf("parseNumber(%q) = %v,%v; esperaba %v", in, v, ok, want)
		}
	}
	for v, want := range map[float64]string{
		0: "0", 4: "4", 2.5: "2,5", 1024: "1.024",
		1000000.25: "1.000.000,25", -1234.5: "-1.234,5",
	} {
		if got := formatNumber(v); got != want {
			t.Fatalf("formatNumber(%v) = %q; esperaba %q", v, got, want)
		}
	}
}
