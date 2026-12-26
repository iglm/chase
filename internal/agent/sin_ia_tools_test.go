package agent

import (
	"strings"
	"testing"

	"github.com/iglm/chase/internal/session"
)

func TestSinIAToolsAnswer(t *testing.T) {
	a := &Agent{Cerebro: t.TempDir()}

	if rep, ok := a.sinIAToolsAnswer("/sinia"); !ok || !strings.Contains(rep.Text, "0 tokens") {
		t.Fatalf("expected /sinia catalog, got ok=%v rep=%+v", ok, rep)
	}
	if rep, ok := a.sinIAToolsAnswer("perfil equipo"); !ok || !strings.Contains(rep.Text, "Tier:") {
		t.Fatalf("expected perfil equipo, got ok=%v rep=%+v", ok, rep)
	}
	if rep, ok := a.sinIAToolsAnswer("revisar secretos: key=sk-123456789012345678901234"); !ok ||
		strings.Contains(rep.Text, "sk-123456789012345678901234") || !strings.Contains(rep.Text, "openai_key") {
		t.Fatalf("secret redaction failed: ok=%v rep=%+v", ok, rep)
	}
	if rep, ok := a.sinIAToolsAnswer("redactar pii: mail test@example.com en /home/lucas/a.md"); !ok ||
		strings.Contains(rep.Text, "test@example.com") || strings.Contains(rep.Text, "/home/lucas") {
		t.Fatalf("PII redaction failed: ok=%v rep=%+v", ok, rep)
	}
	if rep, ok := a.sinIAToolsAnswer("limpiar url: https://example.com/?utm_source=x&fbclid=y&q=1"); !ok ||
		strings.Contains(rep.Text, "utm_source") || !strings.Contains(rep.Text, "q=1") {
		t.Fatalf("URL cleanup failed: ok=%v rep=%+v", ok, rep)
	}
	if rep, ok := a.sinIAToolsAnswer("compactar texto: hola\nhola\n  mundo  "); !ok || !strings.Contains(rep.Text, "duplicadas quitadas: 1") {
		t.Fatalf("compactar texto failed: ok=%v rep=%+v", ok, rep)
	}
	if rep, ok := a.sinIAToolsAnswer("chequear honestidad: ya quedó arreglado TODO"); !ok || !strings.Contains(rep.Text, "placeholder") {
		t.Fatalf("honestidad check failed: ok=%v rep=%+v", ok, rep)
	}
	if rep, ok := a.sinIAToolsAnswer("evaluar freno: borrar archivo.txt"); !ok || !strings.Contains(rep.Text, "CONFIRMO BORRAR archivo.txt") {
		t.Fatalf("freno check failed: ok=%v rep=%+v", ok, rep)
	}
	if _, ok := a.sinIAToolsAnswer("cuéntame un chiste de perros"); ok {
		t.Fatal("open conversation must not be hijacked")
	}
}

func TestAutomejoraUsoCommands(t *testing.T) {
	a := &Agent{Cerebro: t.TempDir()}
	sess := &session.Session{}

	rep, ok := a.automejoraAnswer("aprende: estilo = directo", sess)
	if !ok || !strings.Contains(rep.Text, "Preferencia guardada") {
		t.Fatalf("unexpected preference reply: ok=%v rep=%+v", ok, rep)
	}
	if _, ok := a.automejoraAnswer("aprende: mostrar tabla antes del resumen", sess); !ok {
		t.Fatal("expected correction #1 handled")
	}
	rep, ok = a.automejoraAnswer("aprende: mostrar tabla antes del resumen", sess)
	if !ok || !strings.Contains(rep.Text, "propuesta") {
		t.Fatalf("expected proposal generated on #2 correction: ok=%v rep=%+v", ok, rep)
	}
	rep, ok = a.automejoraAnswer("mi uso", sess)
	if !ok || !strings.Contains(rep.Text, "estilo: directo") {
		t.Fatalf("expected preference in mi uso: ok=%v rep=%+v", ok, rep)
	}
	if rep, ok := a.sinIAToolsAnswer("/idioma"); !ok || !strings.Contains(rep.Text, "CHASE_LANG") {
		t.Fatalf("expected /idioma diagnostic: ok=%v rep=%+v", ok, rep)
	}
	if rep, ok := a.connectorsAnswer("mcp presets"); !ok || !strings.Contains(rep.Text, "github-mcp") {
		t.Fatalf("expected mcp presets: ok=%v rep=%+v", ok, rep)
	}
	if rep, ok := a.sinIAToolsAnswer("rerank: cafe en ladera || fertilizacion de cafe en ladera | receta de pastel"); !ok || !strings.Contains(rep.Text, "RRF+MMR") {
		t.Fatalf("expected rerank output: ok=%v rep=%+v", ok, rep)
	}
	if rep, ok := a.sinIAToolsAnswer("decidir: servidor ligero || binario go ligero | cluster pesado"); !ok || !strings.Contains(rep.Text, "Veredicto:") {
		t.Fatalf("expected decidir output: ok=%v rep=%+v", ok, rep)
	}
	if bad := validarCitasPerplexity("Sin citas aquí.", 3); bad == "" {
		t.Fatal("expected error for missing inline citation")
	}
	if bad := validarCitasPerplexity("Afirmación inventada [9].", 3); bad == "" {
		t.Fatal("expected error for out-of-range citation")
	}
	if bad := validarCitasPerplexity("Afirmación respaldada [1] y [2].", 3); bad != "" {
		t.Fatalf("unexpected validation error: %s", bad)
	}
	if rep, ok := a.sinIAToolsAnswer("modulos help"); !ok || !strings.Contains(rep.Text, "riego-vol") {
		t.Fatalf("expected modulos help: ok=%v rep=%+v", ok, rep)
	}
	if rep, ok := a.sinIAToolsAnswer("modulo: riego-vol 10 2"); !ok || !strings.Contains(rep.Text, "200.00 m3") {
		t.Fatalf("expected modulo riego-vol output: ok=%v rep=%+v", ok, rep)
	}
}
