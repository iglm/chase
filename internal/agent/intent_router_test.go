package agent

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/schedule"
)

func TestClassifyIntentLucasPhrases(t *testing.T) {
	cases := []struct {
		msg  string
		want IntentRoute
	}{
		{"consulta pueedes hacer cronjobs", IntentCapability},
		{"¿puedes hacer cronjobs?", IntentCapability},
		{"pueedes programar una tarea?", IntentCapability},
		{"que puedes hacer", IntentCapability},
		{"cada día a las 7 dime el precio del café", IntentSchedule},
		{"recuérdame mañana a las 7 buscar el precio del café", IntentSchedule},
		{"crea automatización diaria a las 7 clima", IntentSchedule},
		{"diagnostica mi celular", IntentDeviceAction},
		{"mi celular está lento", IntentDeviceAction},
		{"busca en mis archivos la nota del café", IntentDeviceAction},
		{"lee ese pdf que te pasé", IntentDeviceAction},
		{"eso mismo, síguele", IntentThread},
		{"lo anterior, ¿cómo quedó?", IntentThread},
		{"calcula 40 por 25", IntentLocalTool},
		{"qué hora es", IntentLocalTool},
		{"hola, ¿cómo vas hoy?", IntentConversation},
		{"qué opinas del clima de mañana en la finca", IntentConversation},
		{"busca en internet el precio del café hoy", IntentWeb},
		{"precio del café hoy", IntentWeb},
		{"clima hoy en Sevilla Valle", IntentWeb},
		{"última versión de Go", IntentWeb},
		{"busca quién es Lucas Mateo Tabares Franco", IntentWeb},
	}
	web := 0
	for _, c := range cases {
		got := ClassifyIntent(c.msg)
		if got != c.want {
			t.Errorf("ClassifyIntent(%q)=%s want %s", c.msg, got, c.want)
		}
		if got == IntentWeb {
			web++
		}
		if actual, _ := intencionActual(c.msg); actual && c.want != IntentWeb {
			t.Errorf("intencionActual(%q)=true for non-web route %s", c.msg, c.want)
		}
	}
	if web != 5 {
		t.Fatalf("web activated %d times, want exactly the 5 web cases", web)
	}
}

func TestCronCapabilityNeverWebAndCreatesRealJob(t *testing.T) {
	dir := t.TempDir()
	a := &Agent{Cerebro: dir, LedgerPath: filepath.Join(dir, "ledger.jsonl"), Schedule: schedule.FromEnv(filepath.Join(dir, "ledger.jsonl"))}
	fakeNaturalModel(t, a)
	rep, err := a.Answer("consulta pueedes hacer cronjobs", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Route == "web" || !strings.Contains(rep.Text, "Sí, puedo hacer cronjobs") || strings.Contains(rep.Text, "Resultados web") {
		t.Fatalf("capability answer wrong route/text: %+v", rep)
	}
	rep, err = a.Answer("cada día a las 7 dime el clima", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "Programado") || !strings.Contains(rep.Text, "CRON-") || !strings.Contains(rep.Text, "cancela el CRON-") {
		t.Fatalf("schedule proof missing: %s", rep.Text)
	}
	jobs, err := a.Schedule.List()
	if err != nil || len(jobs) != 1 {
		t.Fatalf("jobs=%v err=%v", jobs, err)
	}
	rep, _ = a.Answer("qué tienes programado", false)
	if !strings.Contains(rep.Text, jobs[0].ID) {
		t.Fatalf("list must show registered job: %s", rep.Text)
	}
	rep, _ = a.Answer("cancela el "+jobs[0].ID, false)
	if !strings.Contains(rep.Text, "Cancelado") {
		t.Fatalf("cancel: %s", rep.Text)
	}
}
