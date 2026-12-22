package schedule

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	loc, _ := time.LoadLocation("America/Bogota")
	return &Store{Path: filepath.Join(dir, "schedule.json"),
		LogPath: filepath.Join(dir, "schedule.log.jsonl"), Loc: loc}
}

func TestParseSpecAndNext(t *testing.T) {
	s := testStore(t)
	now := time.Date(2026, 12, 15, 6, 0, 0, 0, s.Loc)
	for words, want := range map[string]string{
		"cada 2h": "every:2h0m0s", "every 30m": "every:30m0s",
		"diario 07:00": "daily:07:00", "cron 0 7 * * 1-5": "cron:0 7 * * 1-5",
	} {
		spec, err := ParseSpec(words)
		if err != nil || spec != want {
			t.Fatalf("%q -> %q %v", words, spec, err)
		}
	}
	if _, err := ParseSpec("cada 1m"); err == nil {
		t.Fatal("intervalo <5m debió rechazarse")
	}
	next, _ := s.Next("daily:07:00", now)
	if next.Hour() != 7 || next.Day() != 15 {
		t.Fatalf("daily next=%v", next)
	}
	// 2026-12-15 is Tuesday; weekdays cron at 07:00 -> same day.
	next, _ = s.Next("cron:0 7 * * 1-5", now)
	if next.Day() != 15 || next.Hour() != 7 {
		t.Fatalf("cron next=%v", next)
	}
	// Sunday-only cron from Tuesday -> 2026-12-20.
	next, _ = s.Next("cron:30 8 * * 0", now)
	if next.Day() != 20 || next.Hour() != 8 || next.Minute() != 30 {
		t.Fatalf("cron sunday=%v", next)
	}
}

func TestAllowlistAndLifecycle(t *testing.T) {
	s := testStore(t)
	now := time.Date(2026, 12, 15, 6, 0, 0, 0, s.Loc)
	if _, err := s.Add("cada 1h", "shell", "rm -rf /", now); err == nil ||
		!strings.Contains(err.Error(), "sin shell") {
		t.Fatalf("shell debió rechazarse: %v", err)
	}
	job, err := s.Add("diario 07:00", ActionWeb, "precio café pergamino", now)
	if err != nil || !strings.HasPrefix(job.ID, "CRON-") {
		t.Fatalf("job=%+v err=%v", job, err)
	}
	due, _ := s.Due(now.Add(2 * time.Hour))
	if len(due) != 1 {
		t.Fatalf("due=%v", due)
	}
	if err := s.MarkRun(job.ID, now.Add(2*time.Hour), "web", 0, 0, "ok"); err != nil {
		t.Fatal(err)
	}
	jobs, _ := s.List()
	if len(jobs) != 1 || jobs[0].NextRun.Day() != 16 {
		t.Fatalf("tras correr, próximo debió saltar al 16: %+v", jobs)
	}
	ok, _ := s.Remove(strings.ToLower(job.ID))
	if !ok {
		t.Fatal("remove falló")
	}
}

func TestConcurrentAddsDoNotLoseJobs(t *testing.T) {
	s := testStore(t)
	now := time.Date(2026, 12, 15, 6, 0, 0, 0, s.Loc)
	// Two Store values = two processes sharing one file.
	other := &Store{Path: s.Path, LogPath: s.LogPath, Loc: s.Loc}
	errs := make(chan error, 20)
	for i := 0; i < 20; i++ {
		st := s
		if i%2 == 1 {
			st = other
		}
		go func() {
			_, err := st.Add("cada 2h", ActionStatus, "", now)
			errs <- err
		}()
	}
	for i := 0; i < 20; i++ {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	jobs, err := s.List()
	if err != nil || len(jobs) != 20 {
		t.Fatalf("jobs=%d err=%v, want 20 sin pérdidas", len(jobs), err)
	}
	ids := map[string]bool{}
	for _, j := range jobs {
		if ids[j.ID] {
			t.Fatalf("ID duplicado %s", j.ID)
		}
		ids[j.ID] = true
	}
}

func TestLegacyListMigratesAndFutureSchemaFailsClosed(t *testing.T) {
	s := testStore(t)
	legacy := `[{"id":"CRON-OLD001","spec":"every:2h0m0s","action":"status","payload":"","enabled":true,"created":"2026-12-15T06:00:00-05:00","next_run":"2026-12-15T08:00:00-05:00"}]`
	if err := writeTestFile(s.Path, legacy); err != nil {
		t.Fatal(err)
	}
	jobs, err := s.List()
	if err != nil || len(jobs) != 1 {
		t.Fatalf("legacy jobs=%d err=%v", len(jobs), err)
	}
	if _, err := s.Remove("CRON-OLD001"); err != nil {
		t.Fatal(err)
	}
	data, err := readTestFile(s.Path)
	if err != nil || !strings.Contains(data, `"schema_version":1`) {
		t.Fatalf("no migró a versionado: %s %v", data, err)
	}
	if err := writeTestFile(s.Path, `{"schema_version":99,"jobs":[]}`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.List(); err == nil {
		t.Fatal("schema futuro debe fallar cerrado")
	}
}

// Aprendizaje autónomo (2026-12-22): acción allowlist con payload
// cerrado «ciclo»|«informe»; cualquier otro payload se rechaza y
// el payload vacío no entra.
func TestAccionAprendizajePayloadCerrado(t *testing.T) {
	s := testStore(t)
	now := time.Date(2026, 12, 22, 6, 0, 0, 0, s.Loc)
	for _, payload := range []string{"ciclo", "informe"} {
		if _, err := s.Add("diario 08:00", ActionAprendizaje, payload, now); err != nil {
			t.Fatalf("payload %q válido rechazado: %v", payload, err)
		}
	}
	for _, payload := range []string{"", "shell", "ciclo ahora", "../etc", "programa: diario 07:00 :: ciclo"} {
		if _, err := s.Add("diario 08:00", ActionAprendizaje, payload, now); err == nil {
			t.Errorf("payload %q debió rechazarse", payload)
		}
	}
	if err := ValidatePayload(ActionAprendizaje, "informe"); err != nil {
		t.Errorf("ValidatePayload informe: %v", err)
	}
}

// Corrección 2026-12-22: la frase cerrada de aprendizaje jamás
// viaja como mensaje/delegado programado a mano (saltaría la
// compuerta de solo-dueño al sonar).
func TestFraseAprendizajeNoSeProgramaComoMensaje(t *testing.T) {
	s := testStore(t)
	now := time.Date(2026, 12, 22, 6, 0, 0, 0, s.Loc)
	for _, frase := range []string{
		"aprendizaje ciclo", "ejecuta ciclo de aprendizaje",
		"activa aprendizaje", "pausa el aprendizaje autónomo",
		"informe de aprendizaje", "/aprendizaje ciclo",
		"aprendizaje temas: Muse; agentes", "¿aprendizaje estado?",
	} {
		if !EsFraseAprendizaje(frase) {
			t.Errorf("EsFraseAprendizaje(%q) = false", frase)
		}
		for _, accion := range []string{ActionMessage, ActionDelegate} {
			if err := ValidatePayload(accion, frase); err == nil {
				t.Errorf("ValidatePayload(%s, %q) debió rechazar", accion, frase)
			}
			if _, err := s.Add("diario 08:00", accion, frase, now); err == nil {
				t.Errorf("Add(%s, %q) debió rechazar", accion, frase)
			}
		}
	}
	if !ContieneFraseAprendizaje("cada día a las 8 aprendizaje ciclo") ||
		!ContieneFraseAprendizaje("programa: diario 08:00 :: informe de aprendizaje") {
		t.Error("ContieneFraseAprendizaje no detectó la frase dentro del texto")
	}
	if EsFraseAprendizaje("qué opinas del aprendizaje autónomo") {
		t.Error("conversación abierta marcada como frase cerrada")
	}
	// Reconciliación atómica: sin duplicados y retira viejos.
	jobs, err := s.ReplaceActionJobs(ActionAprendizaje, []DesiredJob{
		{Spec: "daily:08:00", Payload: "ciclo", Enabled: true},
		{Spec: "daily:08:00", Payload: "ciclo", Enabled: true},
		{Spec: "daily:22:00", Payload: "informe", Enabled: true},
	}, now)
	if err != nil || len(jobs) != 2 {
		t.Fatalf("ReplaceActionJobs dedup: %v %v", jobs, err)
	}
	jobs, err = s.ReplaceActionJobs(ActionAprendizaje, []DesiredJob{
		{Spec: "daily:09:00", Payload: "ciclo", Enabled: true},
	}, now)
	if err != nil || len(jobs) != 1 {
		t.Fatalf("ReplaceActionJobs cambiar horas: %v %v", jobs, err)
	}
	if todos, _ := s.List(); len(todos) != 1 || todos[0].Spec != "daily:09:00" {
		t.Errorf("quedaron jobs viejos: %v", todos)
	}
}

func writeTestFile(path, content string) error { return os.WriteFile(path, []byte(content), 0o600) }
func readTestFile(path string) (string, error) { b, err := os.ReadFile(path); return string(b), err }

// Re-revisión 2026-12-22 (bloqueo alto): «aprendizaje temas : …»
// con espacio antes de los dos puntos lo acepta el clasificador
// del chat, así que el detector debe cazarlo igual, junto con
// las variantes hermanas (espacios múltiples, mayúsculas, «¿»
// inicial, acentos) en todas las frases cerradas protegidas.
func TestFraseAprendizajeVariantesHermanas(t *testing.T) {
	s := testStore(t)
	now := time.Date(2026, 12, 22, 6, 0, 0, 0, s.Loc)
	variantes := []string{
		"aprendizaje temas : Muse; agentes",
		"aprendizaje  temas  :  Muse; agentes",
		"APRENDIZAJE TEMAS : Muse; agentes",
		"¿aprendizaje temas : Muse; agentes?",
		"¿/aprendizaje  temas   Muse; agentes?",
		"/aprendizaje temas: Muse; agentes",
		"  aprendizaje\ttemas\t:\tClaude  ",
		"ACTIVA   APRENDIZAJE",
		"¿Activa el aprendizaje autónomo?",
		"¡pausa  el   aprendizaje autonomo!",
		"activar aprendizaje",
		"¿aprendizaje   estado?",
		"estado  de  aprendizaje",
		"EJECUTA CICLO DE APRENDIZAJE",
		"informe  de  aprendizaje",
		"/APRENDIZAJE   CICLO",
	}
	for _, frase := range variantes {
		if !EsFraseAprendizaje(frase) {
			t.Errorf("EsFraseAprendizaje(%q) = false", frase)
		}
		if !ContieneFraseAprendizaje("cada día a las 8 " + frase) {
			t.Errorf("ContieneFraseAprendizaje no cazó %q dentro de texto", frase)
		}
		if !ContieneFraseAprendizaje("programa: diario 08:00 :: " + frase) {
			t.Errorf("ContieneFraseAprendizaje no cazó %q tras ::", frase)
		}
		for _, accion := range []string{ActionMessage, ActionDelegate} {
			if err := ValidatePayload(accion, frase); err == nil {
				t.Errorf("ValidatePayload(%s, %q) debió rechazar", accion, frase)
			}
			if _, err := s.Add("diario 08:00", accion, frase, now); err == nil {
				t.Errorf("Add(%s, %q) debió rechazar", accion, frase)
			}
		}
	}
	if jobs, _ := s.List(); len(jobs) != 0 {
		t.Errorf("quedaron jobs de variantes: %v", jobs)
	}
	// Conversación abierta y bordes de palabra no se secuestran.
	for _, abierta := range []string{
		"qué opinas del aprendizaje autónomo",
		"recuérdame estudiar aprendizaje automático cada día",
		"aprendizaje ciclos de riego en café",
		"desactiva aprendizaje automático del teléfono",
	} {
		if EsFraseAprendizaje(abierta) {
			t.Errorf("EsFraseAprendizaje(%q) = true y es abierta", abierta)
		}
		if ContieneFraseAprendizaje(abierta) {
			t.Errorf("ContieneFraseAprendizaje(%q) = true y es abierta", abierta)
		}
	}
}

// Zona propia por trabajo: no pisa la general ni la de otros, y
// MarkRun recalcula el próximo en la zona del trabajo.
func TestZonaPropiaPorTrabajoNoPisaLaGeneral(t *testing.T) {
	s := testStore(t) // zona general America/Bogota
	now := time.Date(2026, 12, 22, 6, 0, 0, 0, time.UTC)
	otro, err := s.Add("diario 07:00", ActionMessage, "precio del café", now)
	if err != nil {
		t.Fatal(err)
	}
	jobs, err := s.ReplaceActionJobs(ActionAprendizaje, []DesiredJob{
		{Spec: "daily:08:00", Payload: "ciclo", Enabled: true, Zona: "Europe/Madrid"},
	}, now)
	if err != nil || len(jobs) != 1 {
		t.Fatalf("ReplaceActionJobs con zona: %v %v", jobs, err)
	}
	if s.LocActual().String() != "America/Bogota" {
		t.Errorf("zona general pisada: %s", s.LocActual())
	}
	j := jobs[0]
	// Tras el JSON la ubicación vuelve como offset fijo: se
	// verifica hora y offset (Madrid en diciembre: +01:00).
	if _, off := j.NextRun.Zone(); j.Zona != "Europe/Madrid" || off != 3600 ||
		j.NextRun.Hour() != 8 {
		t.Errorf("trabajo fuera de su zona: %+v", j)
	}
	// El otro trabajo conserva la zona general.
	todos, _ := s.List()
	for _, tj := range todos {
		if _, off := tj.NextRun.Zone(); tj.ID == otro.ID && (tj.Zona != "" || off != -5*3600) {
			t.Errorf("otro trabajo tocado por la zona ajena: %+v", tj)
		}
	}
	// MarkRun: el próximo sigue en Europe/Madrid a las 08:00.
	if err := s.MarkRun(j.ID, j.NextRun, "aprendizaje", 0, 0, "ok"); err != nil {
		t.Fatal(err)
	}
	todos, _ = s.List()
	for _, tj := range todos {
		if _, off := tj.NextRun.Zone(); tj.ID == j.ID && (off != 3600 || tj.NextRun.Hour() != 8) {
			t.Errorf("MarkRun recalculó fuera de la zona propia: %+v", tj)
		}
	}
	// Cambiar la zona propia recalcula sin duplicar ni pisar.
	jobs, err = s.ReplaceActionJobs(ActionAprendizaje, []DesiredJob{
		{Spec: "daily:08:00", Payload: "ciclo", Enabled: true, Zona: "America/Bogota"},
	}, now)
	if err != nil || len(jobs) != 1 || jobs[0].ID != j.ID ||
		jobs[0].Zona != "America/Bogota" || jobs[0].NextRun.Hour() != 8 {
		t.Errorf("cambio de zona propia mal: %v %v", jobs, err)
	}
	if s.LocActual().String() != "America/Bogota" {
		t.Errorf("zona general pisada tras cambio: %s", s.LocActual())
	}
}
