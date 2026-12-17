package desktop

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
)

// Lucas 2026-12-15 noche: desktop no puede ser una caja de chat
// pelada; interfaz verdadera con botones y paneles que hacen cosas
// reales (renombrar/borrar por API, grafo, conectores, acciones).
func TestDesktopInterfazCompleta(t *testing.T) {
	a, err := agent.New(t.TempDir(), t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	s := New(a)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, testReq("GET", "/?token="+s.Token, nil))
	body := rec.Body.String()
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	for _, want := range []string{
		`id="btnNuevo"`, `id="btnGrafo"`, `id="btnTools"`, `id="btnConn"`,
		`id="btnStatus"`, `id="btnTema"`, `id="btnAyuda"`, `id="btnMic"`,
		`id="btnFuerte"`, `id="cardGrid"`, `id="viewGrafo"`, `id="viewPanel"`,
		"/api/chats/rename", "/api/chats/delete", "/api/connectors",
		"/api/graph", "/api/health", "Acciones rápidas", "Chats paralelos",
		`id="selProveedor"`, `id="selModelo"`, "/api/modelo/probar",
		// M-346: selector visible en el header y cambio en 1 paso.
		`id="btnModelo"`, "selProveedor').onchange", "selModelo').onchange",
		"cambia de una",
		// M-244: desktop realmente funcional, no solo botones.
		`id="btnNotas"`, `id="btnPaleta"`, `id="btnExportar"`, `id="btnPanel"`,
		`id="btnAjustes"`, `id="inspector"`, `id="dash"`, `id="viewNotas"`,
		`id="btnAdjuntar"`, `id="btnPlantillas"`, `id="paleta"`, `id="ajustes"`,
		"/api/status", "/api/notes", "/api/notes/read", "/api/export",
		"Paleta de comandos", "Estado vivo", "Mis notas",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("desktop sin %q", want)
		}
	}
	// Nada de CDN ni fuentes externas: la interfaz es incrustada y
	// funciona sin internet en loopback.
	for _, banned := range []string{"cdn.", "googleapis", "unpkg", "jsdelivr", "/chase-foto.jpg", `id="hero"`} {
		if strings.Contains(body, banned) {
			t.Fatalf("desktop depende de red externa: %q", banned)
		}
	}
	if strings.Contains(body, `id="btnCambiarProveedor"`) ||
		strings.Contains(body, `id="btnCambiarModelo"`) {
		t.Fatal("desktop sigue pidiendo el segundo paso para cambiar")
	}
	if strings.Contains(body, "__TOKEN__") {
		t.Fatal("token sin sustituir en la página")
	}
}
