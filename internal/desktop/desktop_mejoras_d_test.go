package desktop

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
)

// Mejoras D1-D50 (2026-12-17): la página debe traer estado de ventana,
// tema sistema con identidad de la casa, artefacto tabla viva/gráfico,
// papelera, espacios, instrucción por chat y plantillas personales.
func TestDesktopMejorasD1D50(t *testing.T) {
	a, err := agent.New(t.TempDir(), t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	s := New(a)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, testReq("GET", "/?token="+s.Token, nil))
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"chase-estado-ventana", "chase-borradores", "inspResize",
		`id="artefacto"`, "prefers-color-scheme", "#FAF7F0", "#1E4634",
		"#B98A2F", "prefers-reduced-motion", "sin red · lo local sigue",
		"cercaFondo", "ramificar", "Tabla viva", "exportarHTML",
		"dDestino", "dDedupeAdjuntos", "chase-papelera", "chase-espacios",
		"inspMemoria", "chase-instrucciones", "tokens de contexto",
		"no sugerir esto", "chase-plantillas", "D-PURE-START",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("desktop sin mejora D: %q", want)
		}
	}
}
