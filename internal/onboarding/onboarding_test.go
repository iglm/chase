package onboarding

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeLang(t *testing.T) {
	for in, want := range map[string]Lang{
		"": ES, "es": ES, "es-CO": ES, "en": EN, "EN": EN,
		"en-US": EN, "english": EN, "fr": ES, "  en  ": EN,
	} {
		if got := NormalizeLang(in); got != want {
			t.Errorf("NormalizeLang(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCopyPhrasesExactlyThree(t *testing.T) {
	es := CopyPhrases(ES, "")
	if es[0] != "mi primera carpeta es ~/Libros" {
		t.Fatalf("frase carpeta es = %q", es[0])
	}
	en := CopyPhrases(EN, "/home/lucas/Books")
	if en[0] != "my first folder is /home/lucas/Books" {
		t.Fatalf("phrase folder en = %q", en[0])
	}
	for _, p := range append(es[:], en[:]...) {
		if p == "" || strings.ContainsAny(p, "\n\r") || strings.HasPrefix(p, "/") {
			t.Fatalf("frase no copiable en una línea sin comandos: %q", p)
		}
	}
	// A folder with a newline cannot break the one-line phrase.
	if got := CopyPhrases(ES, "~/Libros\nrm -rf")[0]; strings.Contains(got, "\n") {
		t.Fatalf("salto de línea en frase: %q", got)
	}
}

func TestChecklistCoreVsOptional(t *testing.T) {
	empty := Checklist(ES, State{})
	if len(empty) != 8 || empty[0].ID != "first_folder" || empty[0].Done || empty[0].Optional {
		t.Fatalf("checklist vacío: %+v", empty[0])
	}
	if CoreReady(State{}) {
		t.Fatal("sin carpeta ni memoria no hay núcleo listo")
	}
	core := State{FirstFolder: "~/Libros", MemoryReady: true}
	if !CoreReady(core) {
		t.Fatal("carpeta + memoria = núcleo 0 tokens listo, sin API ni Telegram")
	}
	for _, it := range Checklist(ES, core) {
		if it.Done && it.Hint != "" {
			t.Fatalf("ítem listo con hint: %+v", it)
		}
		if !it.Done && it.Hint == "" {
			t.Fatalf("ítem pendiente sin siguiente paso: %+v", it)
		}
	}
	// Next step walks core first, then optionals, then done.
	if got := NextStep(ES, State{}); !strings.Contains(got, "Primera carpeta") {
		t.Fatalf("primer paso: %q", got)
	}
	if got := NextStep(ES, core); !strings.Contains(got, "Clave de API") {
		t.Fatalf("tras el núcleo sigue la API opcional: %q", got)
	}
	full := State{FirstFolder: "~/Libros", MemoryReady: true, APIKeyConfigured: true,
		ModelConfigured: true, TelegramConfigured: true, OwnerKnown: true,
		VoiceReady: true, OCRReady: true}
	if got := NextStep(EN, full); !strings.Contains(got, "All set") {
		t.Fatalf("todo listo en: %q", got)
	}
}

func TestRenderShowsChecklistPhrasesAndNoSecrets(t *testing.T) {
	out := Render(ES, State{FirstFolder: "~/Libros", MemoryReady: true, APIKeyConfigured: true})
	for _, want := range []string{"✓ Primera carpeta: ~/Libros", "○ Bot de Telegram propio (opcional)",
		"«mi primera carpeta es ~/Libros»", "«busca abonado en mi carpeta»",
		"«qué hay en mi carpeta»", "Siguiente paso"} {
		if !strings.Contains(out, want) {
			t.Fatalf("render sin %q:\n%s", want, out)
		}
	}
}

func TestDiagnosePlainAndNeverEchoesRawError(t *testing.T) {
	secret := "sk-secreto-1234567890"
	cases := []struct {
		area   Area
		status int
		raw    string
		want   string
	}{
		{AreaAPI, 401, "unauthorized key=" + secret, "clave fue rechazada"},
		{AreaTelegram, 401, "Unauthorized bot" + secret, "Telegram rechazó el token"},
		{AreaTelegram, 409, "Conflict: terminated by other getUpdates", "ya está en marcha"},
		{AreaModel, 404, "model_not_found: xyz", "modelo no existe"},
		{AreaAPI, 404, "not found https://api.example/v1", "URL base"},
		{AreaAPI, 429, "insufficient balance", "Límite o saldo"},
		{AreaAPI, 0, "dial tcp: no such host", "Sin conexión"},
		{AreaAPI, 503, "upstream exploded", "falló de su lado"},
		{AreaModel, 0, "model does not exist", "modelo no existe"},
		{AreaAPI, 0, "algo raro " + secret, "guardar igual"},
	}
	for _, tc := range cases {
		got := DiagnoseStatus(ES, tc.area, tc.status, errors.New(tc.raw))
		if !strings.Contains(got, tc.want) {
			t.Errorf("%s/%d: %q no contiene %q", tc.area, tc.status, got, tc.want)
		}
		for _, leak := range []string{secret, tc.raw, "http", "sk-"} {
			if strings.Contains(got, leak) {
				t.Errorf("%s/%d: diagnóstico filtra %q: %q", tc.area, tc.status, leak, got)
			}
		}
	}
	if got := Diagnose(ES, AreaAPI, nil); got != "" {
		t.Fatalf("sin error no hay diagnóstico: %q", got)
	}
	if got := Diagnose(EN, AreaModel, errors.New("HTTP 404 model_not_found")); !strings.Contains(got, "does not exist") {
		t.Fatalf("diagnóstico en: %q", got)
	}
	// Status parsed from message text when not given separately.
	if got := Diagnose(ES, AreaTelegram, errors.New("HTTP 409")); !strings.Contains(got, "en marcha") {
		t.Fatalf("409 desde texto: %q", got)
	}
}

func TestCleanFolder(t *testing.T) {
	if got := CleanFolder("  ~/Mis\nLibros\t "); got != "~/Mis Libros" {
		t.Fatalf("clean = %q", got)
	}
	if got := CleanFolder(strings.Repeat("á", 300)); len([]rune(got)) != 240 {
		t.Fatalf("cap por runas = %d", len([]rune(got)))
	}
}
