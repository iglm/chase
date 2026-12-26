package agent

import (
	"strings"
	"testing"
)

func TestNaturalIntentTriggers(t *testing.T) {
	a := &Agent{Cerebro: t.TempDir()}

	// Hardware natural
	if rep, ok := a.sinIAToolsAnswer("¿cuánta RAM tengo en este equipo?"); !ok || !strings.Contains(rep.Text, "Nivel:") {
		t.Fatalf("expected hardware trigger, got ok=%v rep=%+v", ok, rep)
	}
	// Limpiar URL natural
	if rep, ok := a.sinIAToolsAnswer("limpia este link https://example.com/nota?utm_source=ig&id=7"); !ok ||
		strings.Contains(rep.Text, "utm_source") || !strings.Contains(rep.Text, "id=7") {
		t.Fatalf("expected natural URL clean, got ok=%v rep=%+v", ok, rep)
	}
	// Revisar secretos natural (sin filtrar el secreto)
	if rep, ok := a.sinIAToolsAnswer("revísame si aquí hay alguna clave filtrada: sk-123456789012345678901234"); !ok ||
		strings.Contains(rep.Text, "sk-123456789012345678901234") || !strings.Contains(rep.Text, "openai_key") {
		t.Fatalf("expected natural secret redaction, got ok=%v rep=%+v", ok, rep)
	}
	// Redactar PII natural
	if rep, ok := a.sinIAToolsAnswer("ocúltame el correo y ruta: ana@ejemplo.com en /home/ana/nota.md"); !ok ||
		strings.Contains(rep.Text, "ana@ejemplo.com") || strings.Contains(rep.Text, "/home/ana") {
		t.Fatalf("expected natural PII redaction, got ok=%v rep=%+v", ok, rep)
	}
	// Cálculos de campo naturales via modulos.RunSafe
	if rep, ok := a.sinIAToolsAnswer("¿cuántas plantas por hectárea caben a 2 por 1?"); !ok || !strings.Contains(rep.Text, "5000 plantas/ha") {
		t.Fatalf("expected natural poblacion calc, got ok=%v rep=%+v", ok, rep)
	}
	if rep, ok := a.sinIAToolsAnswer("calcula el volumen de riego de 15 mm en 3 hectáreas"); !ok || !strings.Contains(rep.Text, "450.00 m3") {
		t.Fatalf("expected natural riego-vol calc, got ok=%v rep=%+v", ok, rep)
	}
	if rep, ok := a.sinIAToolsAnswer("lamina bruta 20 mm con eficiencia 0,8"); !ok || !strings.Contains(rep.Text, "25.00 mm") {
		t.Fatalf("expected natural lamina-bruta calc, got ok=%v rep=%+v", ok, rep)
	}
	// Media natural (sin modelo configurado -> aviso honesto)
	if rep, ok := a.mediaGenAnswer("hazme una imagen de un café humeante en la montaña"); !ok || !strings.Contains(rep.Text, "CHASE_MODEL_IMAGE") {
		t.Fatalf("expected natural image trigger, got ok=%v rep=%+v", ok, rep)
	}
	if rep, ok := a.mediaGenAnswer("créame un video de un amanecer sobre el bosque"); !ok || !strings.Contains(rep.Text, "CHASE_MODEL_VIDEO_GENERATION") {
		t.Fatalf("expected natural video trigger, got ok=%v rep=%+v", ok, rep)
	}
	// Conversación abierta NO debe secuestrarse
	for _, open := range []string{
		"¿qué opinas de la economía de Colombia?",
		"cuéntame una historia corta de un perro",
		"¿por qué el cielo es azul?",
	} {
		if rep, ok := a.sinIAToolsAnswer(open); ok {
			t.Fatalf("open chat %q hijacked by sinIAToolsAnswer: %+v", open, rep)
		}
		if rep, ok := a.mediaGenAnswer(open); ok {
			t.Fatalf("open chat %q hijacked by mediaGenAnswer: %+v", open, rep)
		}
	}
}
