package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(path, content string) error { return os.WriteFile(path, []byte(content), 0o600) }

func readFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	return string(data), err
}

func TestCompactionAndReferences(t *testing.T) {
	s := New(t.TempDir() + "/sessions.json")
	for i := 0; i < 10; i++ {
		s.Record("telegram:1", "pregunta sobre café número "+string(rune('a'+i))+" https://example.com/cafe",
			"respuesta detallada sobre café y pergamino seco", "cheap")
	}
	sess := s.Get("telegram:1")
	if sess == nil || len(sess.Turns) != MaxTurnsVerbatim {
		t.Fatalf("turnos verbatim mal: %+v", sess)
	}
	if sess.Summary == "" || !strings.Contains(sess.Summary, "café") {
		t.Fatalf("resumen compactado vacío: %q", sess.Summary)
	}
	if sess.LastURL != "https://example.com/cafe" {
		t.Fatalf("último enlace mal: %s", sess.LastURL)
	}
	if len([]rune(sess.Context())) > MaxContextChars+10 {
		t.Fatal("contexto supera el tope")
	}
	if !EsReferencia("¿y eso cuánto era?") || !EsReferencia("resúmelo") || EsReferencia("explícame la fotosíntesis del café en detalle") {
		t.Fatal("detección de referencias mal")
	}
	if got := sess.Expand("¿y ese enlace?"); !strings.Contains(got, "example.com/cafe") {
		t.Fatalf("expand enlace mal: %s", got)
	}
	// Persistence + isolation + clear.
	s2 := New(s.path)
	if s2.Get("telegram:1") == nil || s2.Get("telegram:2") != nil {
		t.Fatal("persistencia/aislamiento mal")
	}
	s2.Clear("telegram:1")
	if s2.Get("telegram:1") != nil {
		t.Fatal("clear mal")
	}
}

func TestLegacyListMigratesToSchemaVersion(t *testing.T) {
	path := t.TempDir() + "/sessions.json"
	legacy := `[{"id":"telegram:1","summary":"hablamos de café","last_url":"https://example.com/cafe","updated":"2999-01-01T00:00:00Z"}]`
	if err := writeFile(path, legacy); err != nil {
		t.Fatal(err)
	}
	s := New(path)
	sess := s.Get("telegram:1")
	if sess == nil || sess.LastArtifacts.URL != "https://example.com/cafe" {
		t.Fatalf("migración no cargó/backfill mal: %+v", sess)
	}
	data, _ := readFile(path)
	if !strings.Contains(data, `"schema_version":1`) || !strings.Contains(data, `"sessions"`) {
		t.Fatalf("archivo no migrado a sobre versionado: %s", data)
	}
	// And it round-trips through a fresh store.
	if New(path).Get("telegram:1") == nil {
		t.Fatal("sobre versionado no recargó")
	}
}

func TestFutureSchemaIsNotClobbered(t *testing.T) {
	path := t.TempDir() + "/sessions.json"
	future := `{"schema_version":99,"sessions":[{"id":"telegram:1","updated":"2999-01-01T00:00:00Z","campo_futuro":true}]}`
	if err := writeFile(path, future); err != nil {
		t.Fatal(err)
	}
	s := New(path)
	s.Record("telegram:1", "pregunta larga sobre café pergamino", "respuesta", "cheap")
	data, _ := readFile(path)
	if data != future {
		t.Fatalf("schema futuro fue sobrescrito: %s", data)
	}
}

func TestLastArtifactsDetectedShownAndPersisted(t *testing.T) {
	path := t.TempDir() + "/sessions.json"
	s := New(path)
	s.Record("telegram:1", "mira https://example.com/guia y el informe /home/lucas/libro-cafe.pdf por favor",
		"Listo: tarea ENC-20261215-020500-revisar-cafe creada y cron CRON-AB12CD34 programado. Cancela con «cancela el CRON-XXXXXX».", "cheap")
	sess := s.Get("telegram:1")
	a := sess.LastArtifacts
	if a.URL != "https://example.com/guia" || sess.LastURL != a.URL {
		t.Fatalf("URL mal: %+v last_url=%s", a, sess.LastURL)
	}
	if a.PDF != "/home/lucas/libro-cafe.pdf" {
		t.Fatalf("PDF mal: %q", a.PDF)
	}
	if a.Task != "ENC-20261215-020500-revisar-cafe" {
		t.Fatalf("tarea mal: %q", a.Task)
	}
	if a.Cron != "CRON-AB12CD34" { // placeholder CRON-XXXXXX must not win
		t.Fatalf("cron mal: %q", a.Cron)
	}
	for _, want := range []string{"Último enlace: https://example.com/guia", "Último PDF: /home/lucas/libro-cafe.pdf",
		"Última tarea: ENC-20261215-020500-revisar-cafe", "Último cron: CRON-AB12CD34"} {
		if !strings.Contains(sess.Describe(), want) {
			t.Fatalf("Describe sin %q:\n%s", want, sess.Describe())
		}
	}
	ctx := sess.Context()
	for _, want := range []string{"enlace=https://example.com/guia", "pdf=/home/lucas/libro-cafe.pdf",
		"tarea=ENC-20261215-020500-revisar-cafe", "cron=CRON-AB12CD34"} {
		if !strings.Contains(ctx, want) {
			t.Fatalf("Context sin %q:\n%s", want, ctx)
		}
	}
	if got := sess.Expand("¿y ese pdf?"); !strings.Contains(got, "libro-cafe.pdf") {
		t.Fatalf("Expand pdf mal: %s", got)
	}
	if got := sess.Expand("¿y esa tarea?"); !strings.Contains(got, "ENC-20261215") {
		t.Fatalf("Expand tarea mal: %s", got)
	}
	// Persisted across stores; a PDF URL updates both URL and PDF.
	s.Record("telegram:1", "otro documento https://example.com/nuevo.PDF?dl=1 gracias", "ok", "cheap")
	sess = New(path).Get("telegram:1")
	if sess.LastArtifacts.PDF != "https://example.com/nuevo.PDF?dl=1" || sess.LastArtifacts.URL != sess.LastArtifacts.PDF {
		t.Fatalf("PDF URL no persistió: %+v", sess.LastArtifacts)
	}
	if strings.Contains(sess.Describe(), "Último enlace:") ||
		!strings.Contains(sess.Describe(), "Último PDF: https://example.com/nuevo.PDF?dl=1") {
		t.Fatalf("Describe duplica enlace=PDF:\n%s", sess.Describe())
	}
}

func TestTwoStoresSameFileMergeInsteadOfOverwrite(t *testing.T) {
	// Two Store instances stand in for two Chase processes.
	path := t.TempDir() + "/sessions.json"
	s1, s2 := New(path), New(path)
	s1.Record("telegram:1", "pregunta del primer proceso sobre café", "respuesta uno", "cheap")
	s2.Record("whatsapp:2", "pregunta del segundo proceso sobre plátano", "respuesta dos", "cheap")
	s3 := New(path)
	if s3.Get("telegram:1") == nil || s3.Get("whatsapp:2") == nil {
		t.Fatal("un proceso pisó el hilo del otro")
	}
	// Get sees the other process's thread without reopening.
	if s1.Get("whatsapp:2") == nil {
		t.Fatal("Get no releyó el estado de otro proceso")
	}
	// Clear in one process does not resurrect or delete the other's.
	s2.Clear("telegram:1")
	s4 := New(path)
	if s4.Get("telegram:1") != nil || s4.Get("whatsapp:2") == nil {
		t.Fatal("Clear entre procesos mal")
	}
}

// Audit C2: el contexto se construye desde la cola — la corrección
// más reciente y los artefactos nunca quedan amputados por el tope.
func TestContextKeepsNewestTurnAndArtifacts(t *testing.T) {
	sess := &Session{Summary: strings.Repeat("resumen viejo de café. ", 60)}
	for i := 0; i < 6; i++ {
		sess.Turns = append(sess.Turns, Turn{
			User:      strings.Repeat("pregunta larga sobre dosis ", 18) + string(rune('a'+i)),
			Assistant: strings.Repeat("respuesta larga sobre dosis ", 18),
		})
	}
	sess.Turns[5].User = "no, era 41 g, no 40"
	sess.LastArtifacts.URL = "https://example.com/guia"
	ctx := sess.Context()
	if len([]rune(ctx)) > MaxContextChars {
		t.Fatalf("contexto supera el tope: %d", len([]rune(ctx)))
	}
	if !strings.Contains(ctx, "era 41 g") {
		t.Fatalf("la corrección reciente se perdió:\n%s", ctx)
	}
	if !strings.Contains(ctx, "enlace=https://example.com/guia") {
		t.Fatalf("artefactos amputados:\n%s", ctx)
	}
}

// Hibernación 0.38: se suelta la copia en RAM; lo canónico
// (incluido el documento del hilo) vuelve de sessions.json.
func TestHibernateSueltaRAMYRecargaDeDisco(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sessions.json")
	s := New(path)
	s.Record("telegram:1", "hola chase", "hola dueño", "deterministic")
	s.SetDocument("telegram:1", "indicadores.csv", "Lucas Mateo,95 hectareas")
	if n := s.Hibernate(); n != 1 {
		t.Fatalf("hibernate soltó %d sesiones, quiero 1", n)
	}
	if len(s.sessions) != 0 {
		t.Fatal("la copia en RAM debió soltarse")
	}
	got := s.Get("telegram:1")
	if got == nil || len(got.Turns) != 1 {
		t.Fatalf("la sesión no volvió de disco: %+v", got)
	}
	if got.LastArtifacts.DocumentText != "Lucas Mateo,95 hectareas" {
		t.Fatalf("el documento canónico se perdió: %+v", got.LastArtifacts)
	}
	// Sin archivo, RAM es lo canónico: no se suelta nada.
	mem := New("")
	mem.Record("x:1", "hola", "respuesta", "deterministic")
	if n := mem.Hibernate(); n != 0 || mem.Get("x:1") == nil {
		t.Fatal("store en memoria no debe hibernar")
	}
}
