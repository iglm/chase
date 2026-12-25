package desktop

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
)

func panelServer(t *testing.T) (*Server, string) {
	t.Helper()
	cerebro := t.TempDir()
	if err := os.MkdirAll(filepath.Join(cerebro, "cafe"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cerebro, "cafe", "broca.md"),
		[]byte("# Manejo de broca\n\nContenido demo.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cerebro, "notas.txt"),
		[]byte("Nota suelta demo.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := agent.New(cerebro, filepath.Join(t.TempDir(), "ledger.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	return New(a), cerebro
}

func get(t *testing.T, s *Server, path string, token bool) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := testReq("GET", path, nil)
	if token {
		req.Header.Set("X-Chase-Token", s.Token)
	}
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func TestStatusPanelSinSecretos(t *testing.T) {
	s, _ := panelServer(t)
	if rec := get(t, s, "/api/status", false); rec.Code != http.StatusForbidden {
		t.Fatalf("sin token: %d", rec.Code)
	}
	rec := get(t, s, "/api/status", true)
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, `"notes":32`) || !strings.Contains(body, `"skills":30`) || !strings.Contains(body, `"version"`) {
		t.Fatalf("%d %s", rec.Code, body)
	}
	for _, bad := range []string{"api_key", "APIKey", "sk-"} {
		if strings.Contains(body, bad) {
			t.Fatalf("el panel filtra %q: %s", bad, body)
		}
	}
}

func TestNotesExplorerSoloCerebro(t *testing.T) {
	s, _ := panelServer(t)
	rec := get(t, s, "/api/notes?q=broca", true)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Manejo de broca") ||
		strings.Contains(rec.Body.String(), "notas.txt") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	rec = get(t, s, "/api/notes/read?path=cafe/broca.md", true)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Contenido demo") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	// Escape attempts never leave the cerebro folder.
	for _, p := range []string{"../fuera.md", "../../etc/passwd", "cafe/../../fuera.md", "/etc/passwd.md"} {
		if rec := get(t, s, "/api/notes/read?path="+p, true); rec.Code == 200 {
			t.Fatalf("escape permitido: %s -> %s", p, rec.Body.String())
		}
	}
}

func TestExportChatMarkdown(t *testing.T) {
	s, _ := panelServer(t)
	s.sessions().Ensure(MainChatID, "Chat principal", "principal")
	rec := get(t, s, "/api/export?id="+MainChatID, true)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "# Chat principal") ||
		!strings.Contains(rec.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if rec := get(t, s, "/api/export?id=no-existe", true); rec.Code != http.StatusNotFound {
		t.Fatalf("export inexistente: %d", rec.Code)
	}
}
