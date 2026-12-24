package webui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileStoreProfilePersistenceAndAutoReset(t *testing.T) {
	store := FileStore{ProfilePath: filepath.Join(t.TempDir(), "profile_override")}
	if p, err := store.GetProfile(); err != nil || p != "auto" {
		t.Fatalf("auto inicial: %q %v", p, err)
	}
	if err := store.SetProfile("offline_only"); err != nil {
		t.Fatal(err)
	}
	if p, _ := store.GetProfile(); p != "offline_only" {
		t.Fatalf("offline_only: %q", p)
	}
	if err := store.SetProfile("inventado"); err == nil {
		t.Fatal("perfil inventado debía rechazarse")
	}
	if err := store.SetProfile("auto"); err != nil {
		t.Fatal(err)
	}
	if p, _ := store.GetProfile(); p != "auto" {
		t.Fatalf("volver a auto: %q", p)
	}
	if _, err := os.Stat(store.ProfilePath); !os.IsNotExist(err) {
		t.Fatal("auto debía borrar el override")
	}
}

func TestMakeDiffAuditComparesAndEnforcesLimit(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.md"), filepath.Join(dir, "b.md")
	_ = os.WriteFile(a, []byte("presupuesto: $100\n"), 0o600)
	_ = os.WriteFile(b, []byte("presupuesto: $250\n"), 0o600)
	raw, err := MakeDiffAudit(1024)(a, b)
	if err != nil {
		t.Fatal(err)
	}
	rep, ok := raw.(DiffResult)
	if !ok || !strings.Contains(rep.Report, "presupuesto") || !strings.Contains(rep.Report, "1 contradicción") {
		t.Fatalf("reporte inesperado: %+v", raw)
	}
	if _, err := MakeDiffAudit(4)(a, b); err == nil {
		t.Fatal("límite de tamaño debía aplicar")
	}
}

func TestPanelPerfilEndpointsYLoopback(t *testing.T) {
	active := "fast"
	srv, err := NewServer(Config{
		DoctorRun:    func(context.Context) (string, error) { return "Doctor campo ok", nil },
		UsageSummary: func(string, string) (string, error) { return "Usage ok", nil },
		DiffAudit:    MakeDiffAudit(1024),
		GetProfile:   func() (string, error) { return active, nil },
		SetProfile:   func(p string) error { active = p; return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/", nil)
	req.RemoteAddr = "127.0.0.1:40000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "offline_only") {
		t.Fatalf("panel: %d %s", rec.Code, rec.Body.String())
	}
	form := url.Values{"profile": {"long_context"}}
	post := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/profile", strings.NewReader(form.Encode()))
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	post.RemoteAddr = "127.0.0.1:40000"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, post)
	if rec.Code != http.StatusSeeOther || active != "long_context" {
		t.Fatalf("perfil: %d %q", rec.Code, active)
	}
	for _, path := range []string{"/api/doctor", "/api/usage-summary"} {
		r := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080"+path, nil)
		r.RemoteAddr = "127.0.0.1:40000"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var out any
		if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &out) != nil {
			t.Fatalf("%s: %d", path, w.Code)
		}
	}
	// Host ajeno (rebinding) rechazado.
	bad := httptest.NewRequest(http.MethodGet, "http://evil.example/", nil)
	bad.RemoteAddr = "127.0.0.1:40000"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, bad)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("host ajeno: %d", rec.Code)
	}
	if _, err := NewServer(Config{Addr: "0.0.0.0:8080"}); err == nil {
		t.Fatal("0.0.0.0 debía rechazarse: solo loopback")
	}
}

func TestVistasProfundidadReal(t *testing.T) {
	srv, err := NewServer(Config{
		Chat:        func(context.Context, string) (string, error) { return "respuesta real", nil },
		Approvals:   func() (string, error) { return "sin pendientes", nil },
		Maintenance: func(context.Context) (string, error) { return "podadas 0", nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()
	for _, path := range []string{"/chat", "/diff", "/approvals", "/maintenance", "/start"} {
		r := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080"+path, nil)
		r.RemoteAddr = "127.0.0.1:40000"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("%s: %d", path, w.Code)
		}
	}
	form := url.Values{"msg": {"hola"}}
	r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/chat", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.RemoteAddr = "127.0.0.1:40000"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if !strings.Contains(w.Body.String(), "respuesta real") {
		t.Fatalf("chat: %s", w.Body.String())
	}
}

// B2 (M-398): POST cross-site desde el navegador (Origin ajeno o
// Sec-Fetch-Site cross-site) no cambia el perfil ni entra al chat,
// y un cuerpo sobre el techo se rechaza con 413 sin cargarlo.
func TestPanelCSRFYCuerpoAcotado(t *testing.T) {
	active := "fast"
	srv, err := NewServer(Config{
		GetProfile: func() (string, error) { return active, nil },
		SetProfile: func(p string) error { active = p; return nil },
		Chat:       func(context.Context, string) (string, error) { return "respuesta", nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()
	post := func(path, body string, headers map[string]string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.RemoteAddr = "127.0.0.1:40000"
		for k, v := range headers {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := post("/profile", "profile=code", map[string]string{"Origin": "https://evil.example", "Sec-Fetch-Site": "cross-site"}); w.Code != http.StatusForbidden || active != "fast" {
		t.Fatalf("CSRF cross-site debía frenarse: %d perfil=%q", w.Code, active)
	}
	if w := post("/chat", "msg=hola", map[string]string{"Sec-Fetch-Site": "same-site"}); w.Code != http.StatusForbidden {
		t.Fatalf("chat same-site ajeno debía frenarse: %d", w.Code)
	}
	if w := post("/profile", "profile=code", map[string]string{"Origin": "http://127.0.0.1:8080", "Sec-Fetch-Site": "same-origin"}); w.Code != http.StatusSeeOther || active != "code" {
		t.Fatalf("POST legítimo del propio panel: %d perfil=%q", w.Code, active)
	}
	grande := "msg=" + strings.Repeat("a", MaxFormBytes+1)
	if w := post("/chat", grande, nil); w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("cuerpo gigante debía dar 413: %d", w.Code)
	}
}
