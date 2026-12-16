package desktop

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/ui"
)

// Lucas 2026-12-15 noche: desktop con la foto grande y colorida
// de Chase, no la carita ASCII.
func TestDesktopPhotoHero(t *testing.T) {
	a, err := agent.New(t.TempDir(), t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	s := New(a)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, `id="hero"`) ||
		!strings.Contains(body, "/chase-foto.jpg") {
		t.Fatalf("desktop sin foto hero: %d", rec.Code)
	}
	if strings.Contains(body, "o  o") {
		t.Fatal("desktop volvió a la carita ASCII")
	}
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/chase-foto.jpg", nil))
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/jpeg" ||
		rec.Body.Len() != len(ui.PhotoJPEG) {
		t.Fatalf("foto desktop: %d %s %d bytes", rec.Code,
			rec.Header().Get("Content-Type"), rec.Body.Len())
	}
}
