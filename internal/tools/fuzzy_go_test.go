package tools

import (
	"math"
	"testing"
)

func fuzzyAlmostEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestFuzzyGoLevenshteinDistance(t *testing.T) {
	cases := []struct {
		name string
		a, b string
		want int
	}{
		{"both empty", "", "", 0},
		{"first empty", "", "hola", 4},
		{"second empty", "adiós", "", 5},
		{"identical ascii", "kitten", "kitten", 0},
		{"classic kitten sitting", "kitten", "sitting", 3},
		{"classic saturday sunday", "saturday", "sunday", 3},
		{"spanish accent single sub", "canción", "cancion", 1},
		{"spanish enye single sub", "año", "ano", 1},
		{"spanish diaeresis", "pingüino", "pinguino", 1},
		{"spanish plural", "árbol", "árboles", 2},
		{"unicode cjk", "日本語", "日本話", 1},
		{"unicode emoji", "🚀🔥", "🚀💧", 1},
		{"unicode mixed", "café", "cafe", 1},
		{"cyrillic", "привет", "привт", 1},
		{"short swap", "ab", "ba", 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := LevenshteinDistance(tc.a, tc.b); got != tc.want {
				t.Errorf("LevenshteinDistance(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
			}
			// La distancia de Levenshtein debe ser simétrica.
			if got := LevenshteinDistance(tc.b, tc.a); got != tc.want {
				t.Errorf("LevenshteinDistance(%q, %q) [simétrica] = %d, want %d", tc.b, tc.a, got, tc.want)
			}
		})
	}
}

func TestFuzzyGoLevenshteinRatio(t *testing.T) {
	cases := []struct {
		name string
		a, b string
		want float64
	}{
		{"both empty", "", "", 1.0},
		{"one empty", "", "café", 0.0},
		{"identical unicode", "corazón", "corazón", 1.0},
		{"disjoint equal len", "abc", "xyz", 0.0},
		{"one edit len 4", "café", "cafe", 0.75},
		{"spanish accent len 7", "canción", "cancion", 6.0 / 7.0},
		{"kitten sitting", "kitten", "sitting", 4.0 / 7.0},
		{"cjk 3 runes 1 edit", "日本語", "日本話", 2.0 / 3.0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := LevenshteinRatio(tc.a, tc.b)
			if !fuzzyAlmostEqual(got, tc.want, 1e-6) {
				t.Errorf("LevenshteinRatio(%q, %q) = %.6f, want %.6f", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestFuzzyGoJaroWinkler(t *testing.T) {
	cases := []struct {
		name string
		a, b string
		want float64
	}{
		{"both empty", "", "", 1.0},
		{"first empty", "", "abc", 0.0},
		{"second empty", "abc", "", 0.0},
		{"identical", "murciélago", "murciélago", 1.0},
		{"disjoint", "abc", "xyz", 0.0},
		{"martha marhta", "MARTHA", "MARHTA", 0.961111},
		{"dixon dicksonx", "DIXON", "DICKSONX", 0.813333},
		{"jellyfish smellyfish", "JELLYFISH", "SMELLYFISH", 0.896296},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := JaroWinkler(tc.a, tc.b)
			if !fuzzyAlmostEqual(got, tc.want, 1e-4) {
				t.Errorf("JaroWinkler(%q, %q) = %.6f, want %.6f", tc.a, tc.b, got, tc.want)
			}
		})
	}

	// Verificar que el español con acento mantiene similitud alta y en [0, 1].
	jwAcc := JaroWinkler("camión", "camion")
	if jwAcc <= 0.85 || jwAcc >= 1.0 {
		t.Errorf("JaroWinkler(camión, camion) = %.4f, esperaba (0.85, 1.0)", jwAcc)
	}
	jwCJK := JaroWinkler("日本語", "日本話")
	if jwCJK <= 0.7 || jwCJK >= 1.0 {
		t.Errorf("JaroWinkler(日本語, 日本話) = %.4f, esperaba (0.7, 1.0)", jwCJK)
	}
}

func TestFuzzyGoSoundex(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"12345!!!", ""},
		{"Robert", "R163"},
		{"Rupert", "R163"},
		{"Rubin", "R150"},
		{"Ashcraft", "A261"},
		{"Ashcroft", "A261"},
		{"Tymczak", "T522"},
		{"Pfister", "P236"},
		{"Honeyman", "H555"},
		{"Smith", "S530"},
		{"Smythe", "S530"},
		{"Jackson", "J250"},
		{"Ávila", "A140"},
		{"Avila", "A140"},
		{"García", "G620"},
		{"Garcia", "G620"},
		{"Sánchez", "S522"},
		{"Sanchez", "S522"},
		{"Muñoz", "M520"},
		{"Munoz", "M520"},
		{"López", "L120"},
		{"José", "J200"},
	}

	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			if got := Soundex(tc.in); got != tc.want {
				t.Errorf("Soundex(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestFuzzyGoTopK(t *testing.T) {
	if got := FuzzyTopK("hola", nil, 3); len(got) != 0 {
		t.Fatalf("esperaba slice vacío con candidatos nil, obtuve %v", got)
	}
	if got := FuzzyTopK("hola", []string{"hola"}, 0); len(got) != 0 {
		t.Fatalf("esperaba slice vacío con k=0, obtuve %v", got)
	}

	candidates := []string{"Gómez", "López", "García", "Garza", "Martínez", "garcia"}
	top := FuzzyTopK("garcia", candidates, 3)
	if len(top) != 3 {
		t.Fatalf("len(top) = %d, want 3", len(top))
	}
	// Exacta "garcia" debe ir primero por desempate de distancia cruda.
	if top[0].Text != "garcia" || top[0].Index != 5 || top[0].Distance != 0 || !fuzzyAlmostEqual(top[0].Score, 1.0, 1e-9) {
		t.Errorf("top[0] inesperado: %+v", top[0])
	}
	// "García" debe ir segundo con distancia normalizada 0 y score 1.0.
	if top[1].Text != "García" || top[1].Index != 2 || top[1].Distance != 0 || !fuzzyAlmostEqual(top[1].Score, 1.0, 1e-9) {
		t.Errorf("top[1] inesperado: %+v", top[1])
	}
	// "Garza" debe ir tercero.
	if top[2].Text != "Garza" {
		t.Errorf("top[2].Text = %q, want %q", top[2].Text, "Garza")
	}

	// k > len(candidates) devuelve todos ordenados.
	all := FuzzyTopK("café", []string{"té", "cafe", "café", "cafetería"}, 10)
	if len(all) != 4 {
		t.Fatalf("len(all) = %d, want 4", len(all))
	}
	if all[0].Text != "café" || all[1].Text != "cafe" {
		t.Errorf("orden inesperado para 'café': %+v", all)
	}
	for i := 1; i < len(all); i++ {
		if all[i].Score > all[i-1].Score {
			t.Errorf("resultados no ordenados descendentemente: %+v", all)
		}
	}
}
