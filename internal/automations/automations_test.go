package automations

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/statefile"
)

var bogota = time.FixedZone("America/Bogota", -5*60*60)

func testStore(t *testing.T) (*Store, *time.Time) {
	t.Helper()
	// Tuesday 2026-12-15 07:00 in Bogotá.
	now := time.Date(2026, 12, 15, 7, 0, 0, 0, bogota)
	s := New(filepath.Join(t.TempDir(), "sub", "automations.json"))
	s.Now = func() time.Time { return now }
	return s, &now
}

func boolPtr(b bool) *bool { return &b }

func TestPermissionsAndNoShellMachinery(t *testing.T) {
	text := PermissionsText()
	for _, want := range []string{"lista cerrada", "nunca ejecuta shell", "texto inerte"} {
		if !strings.Contains(text, want) {
			t.Fatalf("Permissions sin %q: %s", want, text)
		}
	}
	raw, err := os.ReadFile("automations.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, banned := range []string{`"os/exec"`, "exec.Command", `"syscall"`} {
		if strings.Contains(string(raw), banned) {
			t.Fatalf("automations.go usa %q: prohibido", banned)
		}
	}
	if len(Actions()) != 7 || len(Triggers()) != 6 {
		t.Fatalf("listas cerradas mal: %v / %v", Actions(), Triggers())
	}
}

func TestClosedListsRejectEverythingElse(t *testing.T) {
	for _, bad := range []string{"shell", "comando", "borrar_archivos", "enviar_correo", ""} {
		if _, err := ParseActionKind(bad); !errors.Is(err, ErrInvalid) {
			t.Fatalf("ParseActionKind(%q): err=%v, quiero ErrInvalid", bad, err)
		}
	}
	for _, bad := range []string{"webhook", "al_arrancar", ""} {
		if _, err := ParseTriggerKind(bad); !errors.Is(err, ErrInvalid) {
			t.Fatalf("ParseTriggerKind(%q): err=%v", bad, err)
		}
	}
	// Synonyms the owner actually says.
	for in, want := range map[string]ActionKind{
		"resumen de proyecto": ActionResumenProyecto,
		"titulares":           ActionRSS,
		"dólar":               ActionTRM,
		"clima":               ActionClima,
	} {
		got, err := ParseActionKind(in)
		if err != nil || got != want {
			t.Fatalf("ParseActionKind(%q)=%q err=%v, quiero %q", in, got, err, want)
		}
	}
}

func TestValidateRuleSchemas(t *testing.T) {
	// Unknown parameter key for the action.
	if _, err := ValidateRule(RuleInput{
		Name: "X", Trigger: Trigger{Kind: TriggerManual},
		Action: ActionClima, Params: map[string]string{"comando": "rm -rf /"},
	}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("parámetro fuera del esquema: err=%v", err)
	}
	// Missing required parameter.
	if _, err := ValidateRule(RuleInput{
		Name: "X", Trigger: Trigger{Kind: TriggerManual}, Action: ActionNota,
	}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("nota sin texto: err=%v", err)
	}
	// Trigger field that its kind does not use.
	if _, err := ValidateTrigger(Trigger{Kind: TriggerManual, Time: "07:00"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("manual con hora: err=%v", err)
	}
	if _, err := ValidateTrigger(Trigger{Kind: TriggerHora, Time: "25:00"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("hora imposible: err=%v", err)
	}
	if _, err := ValidateTrigger(Trigger{Kind: TriggerIntervalo, Every: "10s"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("intervalo demasiado corto: err=%v", err)
	}
	// RSS source with credentials is refused.
	if _, err := ValidateActionParams(ActionRSS, map[string]string{
		"fuente": "https://usuario:clave@example.com/feed",
	}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("fuente con credenciales: err=%v", err)
	}
	// Defaults are filled explicitly.
	params, err := ValidateActionParams(ActionTRM, nil)
	if err != nil || params["moneda"] != "USD" {
		t.Fatalf("default TRM mal: %v err=%v", params, err)
	}
	params, err = ValidateActionParams(ActionEstado, map[string]string{"ambito": "agenda"})
	if err != nil || params["ambito"] != "agenda" {
		t.Fatalf("ambito mal: %v err=%v", params, err)
	}
	if _, err := ValidateActionParams(ActionEstado, map[string]string{"ambito": "servidor"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("ambito fuera de lista: err=%v", err)
	}
	// Normalization: 7:00 -> 07:00, mie -> miércoles, 360m -> 6h0m0s.
	trigger, err := ValidateTrigger(Trigger{Kind: TriggerDiaSemana, Weekday: "mie", Time: "7:00"})
	if err != nil || trigger.Time != "07:00" || trigger.Weekday != "miércoles" {
		t.Fatalf("trigger sin normalizar: %+v err=%v", trigger, err)
	}
	trigger, err = ValidateTrigger(Trigger{Kind: TriggerIntervalo, Every: "360m"})
	if err != nil || trigger.Every != "6h0m0s" {
		t.Fatalf("intervalo sin normalizar: %+v err=%v", trigger, err)
	}
}

func TestCreateListEnableDisable(t *testing.T) {
	s, _ := testStore(t)
	rule, created, err := s.CreateRule(RuleInput{
		Name:    "Clima de la mañana",
		Trigger: Trigger{Kind: TriggerHora, Time: "07:00"},
		Action:  ActionClima,
		Params:  map[string]string{"lugar": "Sevilla, Valle del Cauca"},
	})
	if err != nil || !created || !rule.Enabled {
		t.Fatalf("crear regla: %+v created=%v err=%v", rule, created, err)
	}
	again, created, err := s.CreateRule(RuleInput{
		Name: "clima de la manana", Trigger: Trigger{Kind: TriggerHora, Time: "7:00"},
		Action: ActionClima, Params: map[string]string{"lugar": "Sevilla, Valle del Cauca"},
	})
	if err != nil || created || again.ID != rule.ID {
		t.Fatalf("regla idéntica debió deduplicarse: %+v created=%v err=%v", again, created, err)
	}
	if _, _, err := s.CreateRule(RuleInput{
		Name: "Clima de la mañana", Trigger: Trigger{Kind: TriggerHora, Time: "08:00"},
		Action: ActionClima,
	}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("mismo nombre otra definición: err=%v", err)
	}
	disabled, err := s.DisableRule("clima")
	if err != nil || disabled.Enabled {
		t.Fatalf("desactivar mal: %+v err=%v", disabled, err)
	}
	off := false
	onlyOff, err := s.List(RuleFilter{Enabled: &off})
	if err != nil || len(onlyOff) != 1 {
		t.Fatalf("listar desactivadas mal: %+v err=%v", onlyOff, err)
	}
	if _, err := s.Execute(rule.ID); !errors.Is(err, ErrDisabled) {
		t.Fatalf("ejecutar desactivada: err=%v, quiero ErrDisabled", err)
	}
	enabled, err := s.EnableRule(rule.ID)
	if err != nil || !enabled.Enabled {
		t.Fatalf("activar mal: %+v err=%v", enabled, err)
	}
	// On disk: versioned, 0600, si/entonces in Spanish.
	info, err := os.Stat(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("permisos: %v, quiero 0600", info.Mode().Perm())
	}
	raw, _ := os.ReadFile(s.Path)
	if v, ok := statefile.PeekSchemaVersion(raw); !ok || v != SchemaVersion {
		t.Fatalf("schema_version: %d ok=%v", v, ok)
	}
	for _, want := range []string{`"reglas"`, `"si"`, `"entonces":"clima"`, `"activa":true`} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("JSON sin %s: %s", want, raw)
		}
	}
}

func TestExecuteReturnsDescriptionAndStamps(t *testing.T) {
	s, now := testStore(t)
	// Shell-looking text is inert data: stored and quoted, never run.
	rule, _, err := s.CreateRule(RuleInput{
		Name:    "Nota peligrosa de prueba",
		Trigger: Trigger{Kind: TriggerManual},
		Action:  ActionNota,
		Params:  map[string]string{"texto": "$(rm -rf /); echo pwned"},
	})
	if err != nil {
		t.Fatal(err)
	}
	exec, err := s.Execute(rule.ID)
	if err != nil {
		t.Fatal(err)
	}
	if exec.Action != ActionNota || !strings.Contains(exec.Description, "Guardar una nota") ||
		!strings.Contains(exec.Description, "«$(rm -rf /); echo pwned»") {
		t.Fatalf("descripción mal: %+v", exec)
	}
	if !exec.ExecutedAt.Equal(*now) {
		t.Fatalf("ExecutedAt mal: %v", exec.ExecutedAt)
	}
	stored, err := s.GetRule(rule.ID)
	if err != nil || stored.RunCount != 1 || stored.LastRunAt == nil {
		t.Fatalf("sello de ejecución mal: %+v err=%v", stored, err)
	}
	// Every action describes itself in Spanish.
	for _, tc := range []struct {
		rule Rule
		want string
	}{
		{Rule{Action: ActionRecordatorio, Params: map[string]string{"texto": "regar", "cuando": "mañana 6am"}}, "Crear un recordatorio: «regar» (cuando: mañana 6am)."},
		{Rule{Action: ActionResumenProyecto, Params: map[string]string{"proyecto": "café"}}, "Resumir el proyecto «café»"},
		{Rule{Action: ActionClima, Params: map[string]string{"lugar": "Sevilla"}}, "Consultar el clima de Sevilla"},
		{Rule{Action: ActionRSS, Params: map[string]string{"tema": "café"}}, "titulares RSS sobre «café»"},
		{Rule{Action: ActionTRM, Params: map[string]string{"moneda": "USD"}}, "TRM del dólar (USD/COP)"},
		{Rule{Action: ActionEstado, Params: map[string]string{"ambito": "agenda"}}, "estado agenda"},
		{Rule{Action: ActionKind("shell")}, "Acción no permitida"},
	} {
		if got := Describe(tc.rule); !strings.Contains(got, tc.want) {
			t.Fatalf("Describe(%s)=%q, quiero que contenga %q", tc.rule.Action, got, tc.want)
		}
	}
}

func TestDueAndExecuteDue(t *testing.T) {
	s, now := testStore(t) // martes 07:00
	mk := func(name string, trigger Trigger, action ActionKind, params map[string]string) Rule {
		rule, _, err := s.CreateRule(RuleInput{Name: name, Trigger: trigger, Action: action, Params: params})
		if err != nil {
			t.Fatalf("CreateRule(%s): %v", name, err)
		}
		return rule
	}
	clima := mk("Clima 7am", Trigger{Kind: TriggerHora, Time: "07:00"}, ActionClima, nil)
	mk("TRM martes", Trigger{Kind: TriggerDiaSemana, Weekday: "martes", Time: "07:00"}, ActionTRM, nil)
	mk("RSS miércoles", Trigger{Kind: TriggerDiaSemana, Weekday: "miércoles", Time: "07:00"}, ActionRSS, nil)
	mk("Manual", Trigger{Kind: TriggerManual}, ActionEstado, nil)
	mk("Palabra resumen", Trigger{Kind: TriggerPalabra, Keyword: "resumen del día"}, ActionEstado, nil)
	intervalo := mk("Cada 6 horas", Trigger{Kind: TriggerIntervalo, Every: "6h"}, ActionEstado, nil)
	fecha := *now
	mk("Una vez", Trigger{Kind: TriggerFecha, At: &fecha}, ActionNota, map[string]string{"texto": "llegó el día"})
	apagada := mk("Apagada 7am", Trigger{Kind: TriggerHora, Time: "07:00"}, ActionClima, nil)
	if _, err := s.DisableRule(apagada.ID); err != nil {
		t.Fatal(err)
	}

	due, err := s.Due(Event{Now: *now})
	if err != nil {
		t.Fatal(err)
	}
	// clima + TRM + intervalo (nunca corrió) + fecha. No manual,
	// no palabra sin frase, no miércoles, no apagada.
	if len(due) != 4 {
		t.Fatalf("debidas mal: %d %+v", len(due), due)
	}
	execs, err := s.ExecuteDue(Event{Now: *now})
	if err != nil || len(execs) != 4 {
		t.Fatalf("ExecuteDue mal: %d err=%v", len(execs), err)
	}
	// Same minute again: hora/dia_semana/fecha/intervalo all stamped,
	// nothing refires.
	execs, err = s.ExecuteDue(Event{Now: now.Add(30 * time.Second)})
	if err != nil || len(execs) != 0 {
		t.Fatalf("re-disparo en el mismo minuto: %+v err=%v", execs, err)
	}
	// Keyword phrase (accent/case-insensitive) fires the palabra rule.
	execs, err = s.ExecuteDue(Event{Now: *now, Keyword: "Chase, RESUMEN DEL DIA por favor"})
	if err != nil || len(execs) != 1 || execs[0].RuleName != "Palabra resumen" {
		t.Fatalf("palabra clave mal: %+v err=%v", execs, err)
	}
	// Interval fires again after 6h; the daily clima fires next day 07:00.
	*now = now.Add(6 * time.Hour)
	due, err = s.Due(Event{Now: *now})
	if err != nil || len(due) != 1 || due[0].ID != intervalo.ID {
		t.Fatalf("intervalo tras 6h mal: %+v err=%v", due, err)
	}
	*now = time.Date(2026, 12, 16, 7, 0, 0, 0, bogota) // miércoles
	due, err = s.Due(Event{Now: *now})
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, r := range due {
		names[r.Name] = true
	}
	if !names["Clima 7am"] || !names["RSS miércoles"] || names["TRM martes"] {
		t.Fatalf("debidas del miércoles mal: %+v", due)
	}
	_ = clima
}

func TestMatchesPure(t *testing.T) {
	now := time.Date(2026, 12, 15, 7, 0, 0, 0, bogota)
	manual := Rule{Trigger: Trigger{Kind: TriggerManual}}
	if Matches(manual, Event{Now: now, Keyword: "manual"}) {
		t.Fatal("una regla manual nunca se dispara sola")
	}
	unknown := Rule{Trigger: Trigger{Kind: TriggerKind("webhook")}}
	if Matches(unknown, Event{Now: now}) {
		t.Fatal("una condición desconocida nunca se dispara")
	}
}

func TestPoisonedFileFailsClosed(t *testing.T) {
	s, _ := testStore(t)
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		t.Fatal(err)
	}
	// Hand-edited JSON trying to smuggle a shell action in.
	poisoned := []byte(`{"schema_version":1,"reglas":[{"id":"a-1","nombre":"mala",` +
		`"si":{"tipo":"manual"},"entonces":"shell","parametros":{"comando":"rm -rf /"},` +
		`"activa":true,"creada":"2026-12-15T07:00:00-05:00","actualizada":"2026-12-15T07:00:00-05:00","seq":1}],"siguiente_seq":2}` + "\n")
	if err := os.WriteFile(s.Path, poisoned, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.List(RuleFilter{}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("archivo envenenado: err=%v, quiero ErrInvalid", err)
	}
	if _, err := s.Execute("a-1"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("ejecutar desde archivo envenenado: err=%v", err)
	}
	raw, _ := os.ReadFile(s.Path)
	if string(raw) != string(poisoned) {
		t.Fatal("el archivo envenenado fue reescrito")
	}
	// Future schema also fails closed.
	future := []byte(`{"schema_version":99,"reglas":[]}` + "\n")
	if err := os.WriteFile(s.Path, future, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.List(RuleFilter{}); !errors.Is(err, statefile.ErrSchemaTooNew) {
		t.Fatalf("schema futura: err=%v", err)
	}
}

func TestDeleteAndAmbiguity(t *testing.T) {
	s, _ := testStore(t)
	for _, name := range []string{"Clima mañana", "Clima noche"} {
		if _, _, err := s.CreateRule(RuleInput{
			Name: name, Trigger: Trigger{Kind: TriggerManual}, Action: ActionClima,
		}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.DisableRule("clima"); !errors.Is(err, ErrAmbiguous) {
		t.Fatalf("fragmento ambiguo: err=%v", err)
	}
	deleted, err := s.DeleteRule("clima noche")
	if err != nil || deleted.Name != "Clima noche" {
		t.Fatalf("borrar mal: %+v err=%v", deleted, err)
	}
	rules, err := s.List(RuleFilter{Query: "manana"})
	if err != nil || len(rules) != 1 {
		t.Fatalf("listar con búsqueda mal: %+v err=%v", rules, err)
	}
	// A rule created disabled stays disabled.
	off, _, err := s.CreateRule(RuleInput{
		Name: "Nace apagada", Trigger: Trigger{Kind: TriggerManual},
		Action: ActionEstado, Enabled: boolPtr(false),
	})
	if err != nil || off.Enabled {
		t.Fatalf("regla que nace apagada mal: %+v err=%v", off, err)
	}
}

func TestFromEnv(t *testing.T) {
	t.Setenv("CHASE_AUTOMATIONS_PATH", "/tmp/otra/automations.json")
	if got := FromEnv("/var/chase/ledger.json").Path; got != "/tmp/otra/automations.json" {
		t.Fatalf("CHASE_AUTOMATIONS_PATH mal: %s", got)
	}
	t.Setenv("CHASE_AUTOMATIONS_PATH", "")
	if got := FromEnv("/var/chase/ledger.json").Path; got != "/var/chase/automations.json" {
		t.Fatalf("ruta por defecto mal: %s", got)
	}
}
