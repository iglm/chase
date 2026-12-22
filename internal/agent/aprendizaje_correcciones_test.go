package agent

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/aprendizaje"
	"github.com/iglm/chase/internal/schedule"
	"github.com/iglm/chase/internal/web"
)

// Correcciones 2026-12-22: salto de solo-dueño por programador,
// pausa que frena el ciclo programado, herramienta solo-dueño y
// parseo de temas con «¿» inicial.
func TestAprendizajeNoDuenoNoProgramaNiUsaHerramienta(t *testing.T) {
	t.Setenv("CHASE_X_BEARER_TOKEN", "")
	t.Setenv("CHASE_TELEGRAM_OWNER_IDS", "111")
	a := agenteAprendizajePrueba(t)
	a.confirmID = identidadDesdeID("telegram:999") // no-dueño

	// Ni por «programa:» a mano…
	rep, ok := a.scheduleAnswer("programa: diario 08:00 :: aprendizaje ciclo")
	if !ok || !strings.Contains(rep.Text, "solo el dueño") {
		t.Errorf("no-dueño programando ciclo: ok=%v %q", ok, rep.Text)
	}
	// …ni por mensaje programado directo en el store…
	if _, err := a.Schedule.Add("diario 08:00", schedule.ActionMessage,
		"ejecuta ciclo de aprendizaje", time.Now()); err == nil {
		t.Error("mensaje programado con frase de aprendizaje debió rechazarse")
	}
	// …ni por la herramienta del modelo.
	if _, errStr := a.execTool(toolCall{Tool: "programar_recordatorio",
		Args: map[string]any{"consulta": "programa: diario 08:00 :: aprendizaje ciclo"}}); !strings.Contains(errStr, "PERMISSION_DENIED") {
		t.Errorf("programar_recordatorio debió denegar: %q", errStr)
	}
	if jobs, _ := a.Schedule.List(); len(jobs) != 0 {
		t.Errorf("quedaron jobs del no-dueño: %v", jobs)
	}
	// Herramienta aprendizaje: ni estado ni informe para no-dueño.
	for _, val := range []string{"estado", "informe", ""} {
		if out, errStr := a.herramientaAprendizaje(val); out != "" ||
			!strings.Contains(errStr, "PERMISSION_DENIED") {
			t.Errorf("herramienta no-dueño %q: %q %q", val, out, errStr)
		}
	}
	// Frase cerrada directa tampoco.
	if rep, ok := a.aprendizajeAnswer("activa aprendizaje"); !ok ||
		!strings.Contains(rep.Text, "solo el dueño") {
		t.Errorf("activa no-dueño: ok=%v %q", ok, rep.Text)
	}
	// El dueño tampoco programa a mano: la vía es «activa aprendizaje».
	a.confirmID = identidadDesdeID("telegram:111")
	rep, ok = a.scheduleAnswer("programa: diario 08:00 :: aprendizaje ciclo")
	if !ok || !strings.Contains(rep.Text, "activa aprendizaje") {
		t.Errorf("dueño programando a mano: ok=%v %q", ok, rep.Text)
	}
	if jobs, _ := a.Schedule.List(); len(jobs) != 0 {
		t.Errorf("programar a mano creó jobs: %v", jobs)
	}
}

func TestAprendizajePausadoNoCorreProgramadoPeroSiManual(t *testing.T) {
	t.Setenv("CHASE_X_BEARER_TOKEN", "")
	t.Setenv("CHASE_UPDATE_CHECK", "off")
	a := agenteAprendizajePrueba(t)
	// Buscador web caído al instante (sin red real): el ciclo
	// manual completa con errores contados, sin colgarse.
	a.Web = &web.Client{SearXNGURL: "http://127.0.0.1:1", NoDefaultSearch: true,
		Timeout: 2 * time.Second, MaxResults: 5}
	ahora := time.Date(2026, 12, 22, 8, 0, 0, 0, time.UTC)

	// Pausado (defecto): el programado no corre ni quema consultas.
	rep := a.aprendizajeProgramado(context.Background(), "ciclo", ahora)
	if !strings.Contains(rep.Text, "pausado") || !strings.Contains(rep.Text, "sin buscar") {
		t.Errorf("ciclo programado pausado debió omitirse: %q", rep.Text)
	}
	if _, base, err := a.aprendizajeConfigBase(); err != nil || base.UltimoCiclo != nil {
		t.Errorf("programado pausado dejó ciclo guardado: %v %+v", err, base.UltimoCiclo)
	}
	// Manual del dueño pausado: sí corre y lo declara.
	rep, ok := a.aprendizajeAnswer("ejecuta ciclo de aprendizaje")
	if !ok || !strings.Contains(rep.Text, "Corrida manual del dueño aunque") ||
		!strings.Contains(rep.Text, "Ciclo de aprendizaje") {
		t.Errorf("ciclo manual pausado: ok=%v %q", ok, rep.Text)
	}
	// RunDue con job de aprendizaje y config pausada: omite igual.
	cfg, _, err := a.aprendizajeConfigBase()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Activo = false
	if _, err := aprendizaje.Programar(a.Schedule, cfg, ahora); err != nil {
		t.Fatal(err)
	}
	// Vencer el job de ciclo a mano.
	jobs, _ := a.Schedule.List()
	for _, j := range jobs {
		if j.Payload == "ciclo" {
			_, _ = a.Schedule.ReplaceActionJobs(schedule.ActionAprendizaje, []schedule.DesiredJob{
				{Spec: j.Spec, Payload: "ciclo", Enabled: true},
			}, ahora.Add(-48*time.Hour))
		}
	}
	out := a.RunDue(context.Background(), ahora)
	joined := strings.Join(out, "\n")
	if !strings.Contains(joined, "pausado") {
		t.Errorf("RunDue pausado debió omitir declarando: %q", joined)
	}
}

func TestAprendizajeTemasConInterrogacionInicial(t *testing.T) {
	accion, temas, ok := clasificarFraseAprendizaje("¿aprendizaje temas: Muse en café; agentes locales?")
	if !ok || accion != "temas" || len(temas) != 2 ||
		temas[0] != "Muse en café" || temas[1] != "agentes locales" {
		t.Errorf("temas con ¿ corrompidos: %q %v %v", accion, temas, ok)
	}
	accion, temas, ok = clasificarFraseAprendizaje("¿/aprendizaje temas Muse Skills; Muse en campo?")
	if !ok || accion != "temas" || len(temas) != 2 || temas[0] != "Muse Skills" {
		t.Errorf("temas slash con ¿: %q %v %v", accion, temas, ok)
	}
}

// Re-revisión 2026-12-22 (bloqueo alto): «aprendizaje temas : …»
// (espacio antes de los dos puntos) y variantes hermanas no se
// programan por ninguna de las tres vías, ni siendo no-dueño.
func TestAprendizajeTemasConEspacioNoSeProgramaPorNingunaVia(t *testing.T) {
	t.Setenv("CHASE_X_BEARER_TOKEN", "")
	t.Setenv("CHASE_TELEGRAM_OWNER_IDS", "111")
	a := agenteAprendizajePrueba(t)
	a.confirmID = identidadDesdeID("telegram:999") // no-dueño
	variantes := []string{
		"aprendizaje temas : Muse; agentes",
		"APRENDIZAJE  TEMAS  :  Muse; agentes",
		"¿aprendizaje temas : Muse; agentes?",
		"¿/aprendizaje  temas   Muse; agentes?",
		"ACTIVA   EL APRENDIZAJE AUTÓNOMO",
	}
	for _, frase := range variantes {
		// Vía 1: «programa:» a mano.
		rep, ok := a.scheduleAnswer("programa: diario 08:00 :: " + frase)
		if !ok || !strings.Contains(rep.Text, "solo el dueño") {
			t.Errorf("programa: con %q: ok=%v %q", frase, ok, rep.Text)
		}
		// Vía 2: mensaje/delegado directo en el store.
		for _, accion := range []string{schedule.ActionMessage, schedule.ActionDelegate} {
			if _, err := a.Schedule.Add("diario 08:00", accion, frase, time.Now()); err == nil {
				t.Errorf("store %s con %q debió rechazarse", accion, frase)
			}
		}
		// Vía 3: programar_recordatorio del modelo.
		if _, errStr := a.execTool(toolCall{Tool: "programar_recordatorio",
			Args: map[string]any{"consulta": "programa: diario 08:00 :: " + frase}}); !strings.Contains(errStr, "PERMISSION_DENIED") {
			t.Errorf("programar_recordatorio con %q debió denegar: %q", frase, errStr)
		}
		if _, errStr := a.execTool(toolCall{Tool: "programar_recordatorio",
			Args: map[string]any{"consulta": "cada día a las 8 " + frase}}); !strings.Contains(errStr, "PERMISSION_DENIED") {
			t.Errorf("programar_recordatorio natural con %q debió denegar: %q", frase, errStr)
		}
	}
	if jobs, _ := a.Schedule.List(); len(jobs) != 0 {
		t.Errorf("quedaron jobs del no-dueño: %v", jobs)
	}
	// El clasificador sí acepta la variante para el dueño en chat.
	accion, temas, ok := clasificarFraseAprendizaje("aprendizaje temas : Muse; agentes")
	if !ok || accion != "temas" || len(temas) != 2 {
		t.Errorf("clasificador debió aceptar «temas :»: %q %v %v", accion, temas, ok)
	}
}

// Temas de más: la respuesta dice cuántos quedaron guardados de
// verdad (tope 16) y los repetidos se deduplican.
func TestAprendizajeTemasMasDe16RespuestaConConteoReal(t *testing.T) {
	t.Setenv("CHASE_X_BEARER_TOKEN", "")
	a := agenteAprendizajePrueba(t)
	var pedidos []string
	for i := 0; i < 20; i++ {
		pedidos = append(pedidos, "tema Muse "+string(rune('a'+i)))
	}
	pedidos = append(pedidos, pedidos[0], "TEMA MUSE A") // repetidos
	rep, ok := a.aprendizajeAnswer("aprendizaje temas: " + strings.Join(pedidos, "; "))
	if !ok || !strings.Contains(rep.Text, "(16 guardados)") ||
		!strings.Contains(rep.Text, "quedaron guardados 16") {
		t.Fatalf("respuesta de temas sin conteo real: ok=%v %q", ok, rep.Text)
	}
	cfg, _, err := a.aprendizajeConfigBase()
	if err != nil || len(cfg.Temas) != 16 {
		t.Fatalf("temas guardados %d, quiero 16: %v", len(cfg.Temas), err)
	}
	// Repetidos solos: se guardan una vez.
	rep, ok = a.aprendizajeAnswer("aprendizaje temas: Muse Skills; muse skills; Muse en campo")
	if !ok || !strings.Contains(rep.Text, "(2 guardados)") {
		t.Errorf("repetidos no deduplicados en respuesta: ok=%v %q", ok, rep.Text)
	}
	if cfg, _, _ = a.aprendizajeConfigBase(); len(cfg.Temas) != 2 {
		t.Errorf("repetidos guardados: %v", cfg.Temas)
	}
}

// Carrera SetLoc: los lectores directos usan el getter con
// cerrojo (correr con -race).
func TestScheduleNowConcurrenteConSetLoc(t *testing.T) {
	a := agenteAprendizajePrueba(t)
	bogota, _ := time.LoadLocation("America/Bogota")
	madrid, _ := time.LoadLocation("Europe/Madrid")
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 200; i++ {
			if i%2 == 0 {
				a.Schedule.SetLoc(bogota)
			} else {
				a.Schedule.SetLoc(madrid)
			}
		}
	}()
	for i := 0; i < 200; i++ {
		_ = a.scheduleNow()
		_ = a.Schedule.LocActual()
	}
	<-done
}
